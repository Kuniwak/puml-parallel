"""csdfirbmc --jobs: the walk with its states expanded in worker processes."""
import io
import json
import os
import unittest
from contextlib import redirect_stderr, redirect_stdout

from csdfbmc.tests import fixture
from csdfbmc.tests.fixture import atom, diagram, edge

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
ROOT = os.path.join(REPO, "examples", "csdfirbmc")


def walk(name, *args):
    from csdfbmc.__main__ import main
    path, checks = (os.path.join(ROOT, p) for p in fixture.EXAMPLES[name])
    out, err = io.StringIO(), io.StringIO()
    with redirect_stdout(out), redirect_stderr(err):
        code = main([path, checks, "--evaluator-module", f"csdfbmc.python_glue {checks}", "--json", *args])
    return code, out.getvalue(), err.getvalue()


class SameWalkTest(unittest.TestCase):
    def test_the_examples_walk_the_same_with_workers(self):
        tests = {
            "printer": (),
            "attempts": ("--avoid", "DONE"),
            "attempts within the states named": ("--avoid", "DONE", "--within", "running"),
            "attempts reduced": ("--symmetry", "--por", "--cone"),
            "attempts at the first finding": ("--first",),
            "attempts truncated": ("--max-states", "50"),
        }
        for name, args in tests.items():
            with self.subTest(name):
                example = name.split()[0]

                # Execute
                alone = walk(example, *args)
                workers = walk(example, "--jobs", "2", *args)

                # Assert
                self.assertEqual(alone[2], "")
                self.assertEqual(alone[0], workers[0], workers[2])
                self.assertEqual(json.loads(alone[1]), json.loads(workers[1]))

    def test_what_a_worker_cannot_expand_is_reported_as_without_workers(self):
        # Setup: a step to b leaves q to range over a type TYPES lacks.
        from csdfbmc.__main__ import main
        d = diagram({"a": ["n"], "b": ["q"]}, "a", init_post=[atom("$n' == 0")], edges=[edge("a", "b", "go")])

        # Execute
        alone = fixture.run_main(self, main, d, "--evaluator-module", "csdfbmc.python_glue")
        workers = fixture.run_main(self, main, d, "--evaluator-module", "csdfbmc.python_glue", "--jobs", "2")

        # Assert
        self.assertEqual(2, alone[0])
        self.assertIn("no type 'q' in TYPES", alone[2])
        self.assertEqual(alone, workers)

    def test_fewer_than_one_job_is_a_usage_error(self):
        from csdfbmc.__main__ import main
        err = io.StringIO()

        # Execute
        with self.assertRaises(SystemExit) as raised, redirect_stderr(err):
            main(["d.json", "t.py", "--jobs", "0"])

        # Assert
        self.assertEqual(2, raised.exception.code)
        self.assertIn("--jobs expects a positive number", err.getvalue())


class StreamTest(unittest.TestCase):
    def test_the_walk_asks_once_for_its_queue_as_it_grows(self):
        # Setup
        walk_ = fixture.example("attempts")
        expected = fixture.example("attempts").run().to_json()
        calls = []

        def expand_all(queue, start):
            calls.append(start)
            j = start
            while j < len(queue):
                yield walk_.expand(queue[j])
                j += 1

        # Execute
        actual = walk_.run(expand_all).to_json()

        # Assert
        self.assertEqual(expected, actual)
        self.assertEqual([0], calls)


# A worker that the pool's SIGTERM finds in its own exit: atexit cleanup
# swallows what a handler raises there, and the pool would wait for it.
_TERMINATED_IN_EXIT = """
import atexit, os, signal, time
from csdfbmc import parallel
signal.signal(signal.SIGTERM, parallel._ended)
atexit.register(lambda: (os.kill(os.getpid(), signal.SIGTERM), time.sleep(5)))
"""


class EndedTest(unittest.TestCase):
    def test_a_worker_ends_on_sigterm_even_in_its_own_exit(self):
        # Setup
        import subprocess
        import sys
        repo = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

        # Execute
        done = subprocess.run([sys.executable, "-E", "-s", "-B", "-c", _TERMINATED_IN_EXIT], cwd=repo,
                              capture_output=True, text=True, timeout=30)

        # Assert
        self.assertEqual(128 + 15, done.returncode, done.stderr)
        self.assertNotIn("Exception ignored", done.stderr)


def run_script(script, *argv):
    """What python3 gives for the code script run with argv, from the repository."""
    import subprocess
    import sys
    return subprocess.run([sys.executable, "-E", "-s", "-B", "-c", script, *argv], cwd=REPO,
                          capture_output=True, text=True, timeout=30)


# A worker watched until the deadline in argv[1], "" for none, stopped by the pool's SIGTERM while
# it waits for a lock its pool keeps, as _terminate_pool keeps it.
_WATCHED = """
import multiprocessing, os, signal, sys, threading, time
from csdfbmc import parallel
lock = multiprocessing.get_context("fork").Lock()  # unlinked at once: no resource tracker
lock.acquire()
parallel._watch(float(sys.argv[1]) if sys.argv[1] else None)
time.sleep(1)
threading.Timer(0.5, os.kill, (os.getpid(), signal.SIGTERM)).start()
lock.acquire()
"""


class WatchTest(unittest.TestCase):
    def test_a_worker_ends_on_sigterm_writing_where_it_waits_and_how_it_ends_if_watched(self):
        tests = {
            "watched past its deadline": ("0", r"^[\d.]+ csdfirbmc worker (\d+): past its deadline\n"
                                               r"(.|\n)*most recent call first(.|\n)*"
                                               r"[\d.]+ csdfirbmc worker \1: SIGTERM\n[\d.]+ csdfirbmc worker \1: glue killed\n$", True),
            "not watched": ("", r"^$", False),
        }
        for name, (by, expected, dumped) in tests.items():
            with self.subTest(name):
                # Execute
                done = run_script(_WATCHED, by)

                # Assert
                self.assertEqual(128 + 15, done.returncode, done.stderr)
                self.assertRegex(done.stderr, expected)
                self.assertEqual(int(dumped), done.stderr.count("in <module>"), "the main thread's traceback, once")


# Whether the main thread of a worker watched until the deadline in argv[1],
# "" for none, blocks SIGTERM.
_MAIN_BLOCKS = """
import signal, sys
from csdfbmc import parallel
parallel._watch(float(sys.argv[1]) if sys.argv[1] else None)
print(signal.SIGTERM in signal.pthread_sigmask(signal.SIG_BLOCK, []))
"""

# A glue command that adds to the file argv[1] whether it blocks SIGTERM,
# then runs the reference glue of the repository argv[2] with the rest of argv.
_GLUE_SAYS_ITS_MASK = (
    "import runpy, signal, sys; "
    "open(sys.argv.pop(1), 'a').write(f'{signal.SIGTERM in signal.pthread_sigmask(signal.SIG_BLOCK, [])}\\n'); "
    "sys.path.insert(0, sys.argv.pop(1)); "
    "runpy.run_module('csdfbmc.python_glue', run_name='__main__', alter_sys=True)"
)


class SigwaitTest(unittest.TestCase):
    def test_the_main_thread_of_a_worker_never_gets_sigterm(self):
        for name, by in {"watched": "0", "not watched": ""}.items():
            with self.subTest(name):
                # Execute
                done = run_script(_MAIN_BLOCKS, by)

                # Assert
                self.assertEqual("True\n", done.stdout, done.stderr)

    def test_the_glue_of_a_worker_starts_with_sigterm_as_without_workers(self):
        # Setup
        import shlex
        import sys
        import tempfile
        from csdfbmc.__main__ import main
        path, checks = (os.path.join(ROOT, p) for p in fixture.EXAMPLES["printer"])
        said = os.path.join(tempfile.mkdtemp(), "said")
        glue = shlex.join([sys.executable, "-E", "-s", "-B", "-c", _GLUE_SAYS_ITS_MASK, said, REPO, checks])

        # Execute
        with redirect_stdout(io.StringIO()), redirect_stderr(io.StringIO()):
            main([path, checks, "--evaluator", "python=" + glue, "--jobs", "2"])

        # Assert
        # The main process's glue and a worker's start; a pool ending before
        # its other worker is spawned ends it before it starts its glue.
        with open(said, encoding="utf-8") as f:
            masks = f.read().splitlines()
        self.assertIn(len(masks), (2, 3), masks)
        self.assertEqual(["False"] * len(masks), masks)


# A pool of workers 11 and 12 left, watched until the deadline in argv[1],
# "" for none.
_LEFT = """
import sys
from types import SimpleNamespace
from csdfbmc import parallel
pool = SimpleNamespace(_pool=[SimpleNamespace(pid=11, exitcode=0), SimpleNamespace(pid=12, exitcode=None)])
with parallel._leaving_watched(pool, float(sys.argv[1]) if sys.argv[1] else None):
    pass
"""


class LeavingTest(unittest.TestCase):
    def test_a_pool_left_watched_says_each_worker_and_its_exit_code(self):
        tests = {
            "watched": ("0", r"^[\d.]+ csdfirbmc walk \d+: leaving the pool: worker 11 exit code 0, worker 12 exit code None\n$"),
            "not watched": ("", r"^$"),
        }
        for name, (by, expected) in tests.items():
            with self.subTest(name):
                # Execute
                done = run_script(_LEFT, by)

                # Assert
                self.assertEqual(0, done.returncode, done.stderr)
                self.assertRegex(done.stderr, expected)
