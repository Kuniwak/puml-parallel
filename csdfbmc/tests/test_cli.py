"""csdfirbmc and csdfirbmc next as commands: the inputs they read, the glue they
read the atoms through, the environment, and what they print."""
import io
import json
import os
import shlex
import sys
import tempfile
import unittest
from contextlib import redirect_stderr

from csdfbmc.tests import fixture
from csdfbmc.tests.fixture import atom, bound, builtin, diagram, edge, eq, exists, fld, idx, lit
from csdfbmc.tests.test_explore import COUNTER, OPENING

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

# COUNTER with dec's guard not formalised yet.
UNKNOWN_GUARD = dict(COUNTER, edges=[dict(COUNTER["edges"][0], guard=[atom("$n が 正")]), COUNTER["edges"][1]])
DECLARED = 'TYPES = {}\nENVIRONMENT = {"$_0 が 正": None}\n'


def walk(test, *args, d=COUNTER, checks="TYPES = {}\n"):
    from csdfbmc.__main__ import main
    return fixture.run_main(test, main, d, *args, checks=checks)


def ask_next(test, *args, d=COUNTER):
    from csdfbmc.next import main
    return fixture.run_main(test, main, d, "--evaluator-module", "csdfbmc.python_glue", *args)


class GlueTest(unittest.TestCase):
    def test_the_checker_reads_the_atoms_through_either_form_of_the_glue(self):
        # The command finds the package through PYTHONPATH (so no -E), wherever the test runs.
        command = shlex.join(["env", f"PYTHONPATH={ROOT}", sys.executable, "-s", "-B", "-m", "csdfbmc.python_glue"])
        for flag, value in (("--evaluator", command), ("--evaluator-module", "csdfbmc.python_glue")):
            with self.subTest(flag=flag):
                # Execute
                code, out, err = walk(self, flag, value)

                # Assert
                self.assertEqual(1, code, err)
                self.assertIn("deadlock at b [] after ['dec', 'dec', 'stop']", out)

    def test_what_it_cannot_start_or_read_is_a_loading_error(self):
        tests = {
            "no glue": ((), "csdfirbmc reads every clause through one"),
            "a glue that cannot start": (("--evaluator-module", "no.such.glue"), "no.such.glue"),
            "an empty glue module": (("--evaluator-module", ""), "MODULE"),
        }
        for name, (args, said) in tests.items():
            with self.subTest(name):
                # Execute
                code, _, err = walk(self, *args)

                # Assert
                self.assertEqual(2, code)
                self.assertIn(said, err)

    def test_a_key_error_is_said_as_its_message(self):
        # Setup: dec's guard ranges an ∃ over R, an on_demand_record.
        d = dict(COUNTER, edges=[dict(COUNTER["edges"][0], guard=[exists("R", eq(bound(0), lit({"x": 0})))]), COUNTER["edges"][1]])
        checks = "from csdfbmc.values import on_demand_record\nTYPES = {'R': on_demand_record(x=[0, 1])}\n"

        # Execute
        code, _, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", d=d, checks=checks)

        # Assert
        self.assertEqual(2, code)
        self.assertIn("csdfirbmc: R is an on_demand_record", err)

    def test_a_diagram_of_another_version_is_a_loading_error(self):
        # Execute
        code, _, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", d=dict(COUNTER, version=0))

        # Assert
        self.assertEqual(2, code)
        self.assertIn("csdfirbmc reads version 3", err)

    def test_both_glues_are_refused(self):
        for name, args in {"both forms": ("--evaluator", "x", "--evaluator-module", "y")}.items():
            with self.subTest(name):
                # Execute, Assert
                with redirect_stderr(io.StringIO()), self.assertRaises(SystemExit) as raised:
                    walk(self, *args)
                self.assertEqual(2, raised.exception.code)


REDUCED_BY = "reduced by {}: the findings are those of the full walk; the counts and --all list the states of the reduced one\n"


class ReductionCommandTest(unittest.TestCase):
    def test_cone_reports_what_it_leaves_out(self):
        # Setup
        from csdfbmc.tests.test_cone import MEMO

        # Execute
        code, out, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--cone", d=MEMO, checks='TYPES = {"x": [1, 2, 3]}\n')

        # Assert
        self.assertEqual(1, code, err)
        self.assertEqual("states: 4\n" + REDUCED_BY.format("--cone") + "cone of influence leaves out: memo\n", out.split("deadlock")[0])

    def test_a_reduced_walk_finds_the_shapes_of_the_full_one_and_says_its_counts_are_its_own(self):
        # Setup
        from csdfbmc.tests.test_cone import MEMO
        args = ("--evaluator-module", "csdfbmc.python_glue", "--json")
        checks = 'TYPES = {"x": [1, 2, 3]}\n'

        # Execute
        _, full, _ = walk(self, *args, d=MEMO, checks=checks)
        _, reduced, _ = walk(self, *args, "--cone", d=MEMO, checks=checks)
        _, text, _ = walk(self, *args[:2], "--cone", "--all", d=MEMO, checks=checks)

        # Assert
        def shapes(report):
            return [{k: v for k, v in g.items() if k not in ("count", "trace", "example")} for g in report["groups"]]
        self.assertEqual(shapes(json.loads(full)), shapes(json.loads(reduced)))
        self.assertEqual([], json.loads(full)["reductions"])
        self.assertEqual(["cone"], json.loads(reduced)["reductions"])
        self.assertIn(REDUCED_BY.format("--cone"), text)

    def test_cone_reports_a_value_left_out_in_json(self):
        # Setup
        from csdfbmc.tests.test_cone import MEMO

        # Execute
        code, out, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--cone", "--json", d=MEMO, checks='TYPES = {"x": [1, 2, 3]}\n')

        # Assert
        self.assertEqual(1, code, err)
        report = json.loads(out)
        self.assertEqual(["memo"], report["left_out"])
        self.assertEqual([0, {"left_out": True}], report["deadlocks"][0]["replay"]["steps"][-2]["values"])

    def test_por_walks_fewer_states_and_reports_the_same(self):
        # Setup
        from csdfbmc.tests.test_por import ONE_WAY
        checks = 'TYPES = {"k": ["a", "b", "c"]}\n'

        # Execute
        _, full, _ = walk(self, "--evaluator-module", "csdfbmc.python_glue", d=ONE_WAY, checks=checks)
        code, reduced, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--por", d=ONE_WAY, checks=checks)

        # Assert
        self.assertEqual(1, code, err)
        self.assertEqual("states: 27", full.splitlines()[0])
        self.assertLess(int(reduced.splitlines()[0].split()[1]), 27)
        self.assertEqual(REDUCED_BY.format("--por"), reduced.splitlines(keepends=True)[1])
        self.assertEqual(full.splitlines()[1].split(" ×")[0], reduced.splitlines()[2].split(" ×")[0])


    def test_symmetry_walks_fewer_states_and_reports_the_same(self):
        # Setup
        from csdfbmc.tests.test_por import ONE_WAY
        checks = 'TYPES = {"k": ["a", "b", "c"]}\nSYMMETRIC = ["k"]\n'

        # Execute
        code, out, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--symmetry", d=ONE_WAY, checks=checks)

        # Assert
        self.assertEqual(1, code, err)
        self.assertEqual("states: 10", out.splitlines()[0])

    def test_symmetry_that_the_checks_refuse_is_a_loading_error(self):
        # Setup
        from csdfbmc.tests.test_por import ONE_WAY
        checks = 'TYPES = {"k": ["a", "b", "c"]}\nSYMMETRIC = ["k"]\nINVARIANTS = {"x": lambda m: "a" not in m}\n'

        # Execute
        code, _, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--symmetry", d=ONE_WAY, checks=checks)

        # Assert
        self.assertEqual(2, code)
        self.assertIn("the constant 'a' names one symmetric ID", err)

    def test_symmetry_refuses_an_atom_that_tells_apart_the_ids_an_exists_binds(self):
        # Setup: the ∃ binds a variable of a type named unlike any variable,
        # and only c may close; reduced, the walk would miss c closed alone.
        from csdfbmc.tests.test_por import CLOSE, OPEN, ONE_WAY
        close = dict(CLOSE, guard=CLOSE["guard"] + [exists("j", builtin("eq", bound(0), "k"), atom('${} > "bb"', bound(0)))])
        checks = 'TYPES = {"k": ["a", "b", "c"], "j": ["a", "b", "c"]}\nSYMMETRIC = ["k"]\n'

        # Execute
        code, _, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--symmetry", d=dict(ONE_WAY, edges=[OPEN, close]), checks=checks)

        # Assert
        self.assertEqual(2, code)
        self.assertIn("argument 0 is ordered", err)

    def test_symmetry_accepts_ordering_what_a_definition_counts_of_an_id(self):
        # Setup: the definition reads the ID but gives a count, which min
        # orders; it is read, and tells no IDs apart.
        from csdfbmc.tests.test_por import CLOSE, OPEN, ONE_WAY
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        defs = os.path.join(d.name, "defs.py")
        with open(defs, "w", encoding="utf-8") as f:
            f.write('def spare(m, k):\n    return 3 - sum(r["cnt"] for r in m.values() if k in m)\n')
        close = dict(CLOSE, guard=CLOSE["guard"] + [atom("min((2, spare($m, $k))) >= 0")])
        checks = 'TYPES = {"k": ["a", "b", "c"]}\nSYMMETRIC = ["k"]\n'
        glue = ("--evaluator-module", f"csdfbmc.python_glue {shlex.quote(defs)}")

        # Execute
        _, full, _ = walk(self, *glue, d=dict(ONE_WAY, edges=[OPEN, close]), checks=checks)
        code, reduced, err = walk(self, *glue, "--symmetry", d=dict(ONE_WAY, edges=[OPEN, close]), checks=checks)

        # Assert
        self.assertEqual(1, code, err)
        self.assertLess(int(reduced.splitlines()[0].split()[1]), int(full.splitlines()[0].split()[1]))
        self.assertEqual(full.splitlines()[1].split(" ×")[0], reduced.splitlines()[2].split(" ×")[0])

    def test_symmetry_reads_the_body_of_an_environment_function_over_a_whole_map(self):
        # Setup: the function reads the map, whose type lists no values to
        # try; its body counts the instances, which tells no IDs apart.
        from csdfbmc.tests.test_por import CLOSE, OPEN, ONE_WAY
        close = dict(CLOSE, guard=CLOSE["guard"] + [atom("$m が混んでいない")])
        checks = ('TYPES = {"k": ["a", "b", "c"]}\nSYMMETRIC = ["k"]\n'
                  'ENVIRONMENT = {"$_0 が混んでいない": lambda m: len(m) < 3}\n')
        glue = ("--evaluator-module", "csdfbmc.python_glue")

        # Execute
        _, full, _ = walk(self, *glue, d=dict(ONE_WAY, edges=[OPEN, close]), checks=checks)
        code, reduced, err = walk(self, *glue, "--symmetry", d=dict(ONE_WAY, edges=[OPEN, close]), checks=checks)

        # Assert
        self.assertEqual(1, code, err)
        self.assertLess(int(reduced.splitlines()[0].split()[1]), int(full.splitlines()[0].split()[1]))
        self.assertEqual(full.splitlines()[1].split(" ×")[0], reduced.splitlines()[2].split(" ×")[0])

    def test_symmetry_refuses_the_body_of_an_environment_function_ordering_an_id(self):
        # Setup
        from csdfbmc.tests.test_por import CLOSE, OPEN, ONE_WAY
        close = dict(CLOSE, guard=CLOSE["guard"] + [atom("$k が早い")])
        checks = ('TYPES = {"k": ["a", "b", "c"]}\nSYMMETRIC = ["k"]\n'
                  'ENVIRONMENT = {"$_0 が早い": lambda k: k < "c" or k > "c"}\n')

        # Execute
        code, _, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--symmetry", d=dict(ONE_WAY, edges=[OPEN, close]), checks=checks)

        # Assert
        self.assertEqual(2, code)
        self.assertIn("'$_0 が早い' given in ENVIRONMENT tells the symmetric IDs apart: k is ordered", err)

    def test_symmetry_refuses_an_environment_function_whose_lambda_shares_its_line(self):
        # Setup
        from csdfbmc.tests.test_por import CLOSE, OPEN, ONE_WAY
        close = dict(CLOSE, guard=CLOSE["guard"] + [atom("$m が混んでいない")])
        checks = ('TYPES = {"k": ["a", "b", "c"]}\nSYMMETRIC = ["k"]\n'
                  'ENVIRONMENT = {"$_0 が混んでいない": lambda m: len(m) < 3, "未使用": lambda m: True}\n')

        # Execute
        code, _, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--symmetry", d=dict(ONE_WAY, edges=[OPEN, close]), checks=checks)

        # Assert
        self.assertEqual(2, code)
        self.assertIn("2 lambdas share its line", err)

    def test_symmetry_refused_during_the_walk_reports_no_finding(self):
        # Setup: only an atom puts an ID in last, which the walk meets.
        from csdfbmc.tests.test_por import CLOSE, OPEN, ONE_WAY
        d = dict(ONE_WAY, vars=fixture.typed_vars({"r": ["m", "last"]}), init_post=ONE_WAY["init_post"] + [atom("$last' == ''")],
                 edges=[dict(OPEN, post=OPEN["post"] + [atom("$last' == $k")]), dict(CLOSE, post=CLOSE["post"] + [fixture.eq("last'", "last")])])
        checks = 'TYPES = {"k": ["a", "b", "c"]}\nSYMMETRIC = ["k"]\n'
        args = ("--evaluator-module", "csdfbmc.python_glue", "--symmetry")
        tests = {"in full": (), "within a bound past the ID": ("--max-states", "2"), "at the first finding": ("--first",)}
        for name, more in tests.items():
            with self.subTest(name):
                # Execute
                code, out, err = walk(self, *args, *more, d=d, checks=checks)

                # Assert
                self.assertEqual((2, ""), (code, out))
                self.assertIn("last holds 'a'", err)


class EnvironmentCommandTest(unittest.TestCase):
    def run_main(self, *args, checks=DECLARED):
        return walk(self, "--evaluator-module", "csdfbmc.python_glue", "--max-states", "10", *args, d=UNKNOWN_GUARD, checks=checks)

    def test_seed_is_no_option(self):
        # Execute, Assert
        with redirect_stderr(io.StringIO()), self.assertRaises(SystemExit) as raised:
            self.run_main("--seed", "7")
        self.assertEqual(2, raised.exception.code)

    def test_a_given_function_is_reported_and_decided_by(self):
        # Execute
        _, out, _ = self.run_main("--env", "$_0 が 正=true")

        # Assert
        self.assertNotIn("seed", out)
        self.assertIn("decided by the environment: $_0 が 正\n", out)

    def test_env_gives_a_declared_function_its_value_over_the_checks_module(self):
        for name, checks in {"declared and left open": DECLARED, "given by the module": 'TYPES = {}\nENVIRONMENT = {"$_0 が 正": True}\n'}.items():
            with self.subTest(name):
                # Execute
                _, out, _ = self.run_main("--env", "$_0 が 正=false", checks=checks)

                # Assert
                self.assertIn("states: 1\n", out)
                self.assertIn("environment: given $_0 が 正\n", out)

    def test_what_the_environment_cannot_decide_is_a_usage_error(self):
        cases = {
            "a malformed --env": (("--env", "$_0 が 正=maybe"), DECLARED, "--env expects NAME=true or NAME=false"),
            "a function nothing decides": ((), DECLARED, "nothing decides the environment's functions '$_0 が 正'"),
            "--env of a function not declared": (("--env", "$_0 が 零=true"), DECLARED, "ENVIRONMENT does not declare"),
            "an atom not declared, which the glue cannot read": ((), "TYPES = {}\n", "SyntaxError"),
            "a function of other arguments": ((), 'TYPES = {}\nENVIRONMENT = {"$_0 が 正": lambda: True}\n', "has 1 argument"),
            "a function giving other than a truth value": ((), 'TYPES = {}\nENVIRONMENT = {"$_0 が 正": lambda n: n}\n', "it gives True or False"),
        }
        for name, (args, checks, message) in cases.items():
            with self.subTest(name):
                # Execute
                code, _, err = self.run_main(*args, checks=checks)

                # Assert
                self.assertEqual(2, code)
                self.assertIn(message, err)

    def test_the_json_report_carries_the_environment(self):
        # Execute
        _, out, _ = self.run_main("--env", "$_0 が 正=true", "--json")

        # Assert
        self.assertEqual({"given": ["$_0 が 正"], "env": {"$_0 が 正": True}, "decided": ["$_0 が 正"]}, json.loads(out)["environment"])


class ReportTest(unittest.TestCase):
    def test_a_finding_is_reported_with_its_shortest_trace(self):
        # Setup
        d = dict(COUNTER, init_post=[atom("$n' in (0, 1)")])

        # Execute
        code, out, _ = walk(self, "--evaluator-module", "csdfbmc.python_glue", d=d)

        # Assert
        self.assertEqual(1, code)
        self.assertEqual("states: 3\ndeadlock at b [] after ['stop']\n", out)

    def test_a_step_a_conjunct_before_the_equality_binding_its_field_forbids_is_not_taken(self):
        # Setup: the equality binds x to n, 0, which $x > 0 rejects, so the
        # walk never reaches b, where it would deadlock.
        d = diagram({"a": ["n"], "b": []}, "a", init_post=[eq("n'", lit(0))], edges=[
            edge("a", "a", "idle", post=[eq("n'", "n")]),
            edge("a", "b", "c?x", guard=[atom("$x > 0"), eq("x", "n")])], channels={"c": ["any"]})

        # Execute
        code, out, _ = walk(self, "--evaluator-module", "csdfbmc.python_glue", d=d)

        # Assert
        self.assertEqual((0, "states: 1\n"), (code, out))

    def test_a_post_it_cannot_enumerate_is_a_loading_error(self):
        # Setup
        d = diagram({"a": ["q"]}, "a", edges=[edge("a", "a", "go")])

        # Execute
        code, _, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", d=d)

        # Assert
        self.assertEqual(2, code)
        self.assertIn("q', so it ranges over its type q: no type 'q' in TYPES", err)


class GlueFailureTest(unittest.TestCase):
    """What the glue raises while answering is said as the edge's it
    answered for, ahead of the glue's own message."""

    STATE = json.dumps({"state_id": "a", "state_name": "counting", "values": [{"name": "n", "value": 1}]})
    RAISING_GUARD = edge("a", "a", "dec", guard=[atom("$n + 'x' > 0")], line=7)
    RAISING_POST = edge("a", "a", "dec", guard=[atom("$n > 0")], post=[atom("$n' == $n + 'x'")], line=7)

    def test_what_the_glue_raises_starts_with_the_edge_it_answered_for(self):
        tests = {
            "a guard": (lambda: walk(self, "--evaluator-module", "csdfbmc.python_glue", d=dict(COUNTER, edges=[self.RAISING_GUARD])),
                        "csdfirbmc: a --> a : dec (line 7): the python glue answered guard of the atom "),
            "a post": (lambda: walk(self, "--evaluator-module", "csdfbmc.python_glue", d=dict(COUNTER, edges=[self.RAISING_POST])),
                       "csdfirbmc: a --> a : dec (line 7): the python glue answered post of the atom "),
            "the start edge": (lambda: walk(self, "--evaluator-module", "csdfbmc.python_glue", d=dict(COUNTER, init_post=[atom("$n' == 'x' + 1")])),
                               "csdfirbmc: the start edge: the python glue answered post of the atom "),
            "the step of one edge": (lambda: ask_next(self, "--state", self.STATE, "--edge", "0", d=dict(COUNTER, edges=[self.RAISING_POST])),
                                     "csdfirbmc next: a --> a : dec (line 7): the python glue answered post of the atom "),
        }
        for name, (run, said) in tests.items():
            with self.subTest(name):
                # Execute
                code, _, err = run()

                # Assert
                self.assertEqual(2, code, err)
                self.assertTrue(err.startswith(said), err)

    def test_what_the_glue_raises_on_a_witness_starts_with_the_edge_it_answered_for(self):
        # Setup: OPEN's guard raises on b, the value beyond the sample, which
        # only the witness of the bound reached tries.
        d = SampleReportTest.opening(SampleReportTest, atom("$k != 'b' or 1 // 0 == 0"))

        # Execute
        code, _, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", d=d, checks=SampleReportTest.SAMPLE)

        # Assert
        self.assertEqual(2, code, err)
        self.assertTrue(err.startswith("csdfirbmc: r --> r : OPEN?k (line 0): the python glue answered guard of the atom "), err)


class CheckFailureTest(unittest.TestCase):
    """What a ghost update raises is said as the edge's whose step it
    updates on; what an invariant raises, as the state's it was checked
    of, the invariant named."""

    def test_what_a_check_raises_starts_with_where_it_was_asked(self):
        tests = {
            "a ghost update": ('TYPES = {}\nGHOSTS = {"g": (0, {"dec": lambda g: g // 0})}\n',
                               "csdfirbmc: a --> a : dec (line 0): the update of ghost 'g' on dec: ZeroDivisionError: "),
            "an invariant": ('TYPES = {}\nINVARIANTS = {"inv": lambda n: n // 0 == 0}\n',
                             "csdfirbmc: the state a: the invariant 'inv': ZeroDivisionError: "),
        }
        for name, (checks, said) in tests.items():
            with self.subTest(name):
                # Execute
                code, _, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", checks=checks)

                # Assert
                self.assertEqual(2, code, err)
                self.assertTrue(err.startswith(said), err)


class SampleReportTest(unittest.TestCase):
    """Where the bound was reached is reported apart from the deadlocks, and
    is no finding for the exit status."""

    SAMPLE = 'from csdfbmc.values import sample\nTYPES = {"k": sample(["a"], beyond=["b"])}\n'

    def opening(self, *guard):
        """OPENING without STOP, OPEN guarded by guard too and opening an
        instance with a count of 0 or 1: two states where every ID is used
        up, after CLOSE."""
        e = OPENING["edges"][0]
        post = e["post"][:-1] + [atom("${} in [0, 1]", fld(idx("m'", "k"), "cnt"))]
        return dict(OPENING, edges=[dict(e, guard=e["guard"] + list(guard), post=post)] + OPENING["edges"][1:2])

    def test_the_bound_reached_is_reported_and_is_no_finding(self):
        why = " (OPEN(k=b) is enabled by a value beyond a sample)"
        closed = "r [{'a': {'at': 'closed', 'fields': {'cnt': %d}}}] after ['OPEN(k=a)', 'CLOSE(k=a)']" + why
        tests = {
            "grouped": ((), (), 0, "states: 5\nbound reached ×2 at r after CLOSE; first after ['OPEN(k=a)', 'CLOSE(k=a)']" + why + "\n"),
            "every one": (("--all",), (), 0, f"states: 5\nbound reached at {closed % 0}\nbound reached at {closed % 1}\n"),
            "a deadlock when no value beyond enables a step": ((), (atom("$k != 'b'"),), 1, "states: 5\ndeadlock ×2 at r after CLOSE; first after ['OPEN(k=a)', 'CLOSE(k=a)']\n"
                "  stuck: r --> r : OPEN?k (line 0): no value of ?k satisfies @notin(k, m) (tried 1)\n"
                "  stuck: r --> r : CLOSE?k (line 0): no value of ?k satisfies @at(m[k], open) (tried 1)\n"),
        }
        for name, (args, guard, want_code, want) in tests.items():
            with self.subTest(name):
                # Execute
                code, out, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", *args, d=self.opening(*guard), checks=self.SAMPLE)

                # Assert
                self.assertEqual((want_code, want), (code, out), err)

    def test_the_bound_reached_is_reported_in_json_with_its_witness(self):
        # Execute
        code, out, err = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--json", d=self.opening(), checks=self.SAMPLE)

        # Assert
        self.assertEqual(0, code, err)
        report = json.loads(out)
        self.assertEqual({"deadlocks": [], "bound_reached": [[["OPEN(k=a)", "CLOSE(k=a)"], "OPEN(k=b)"]] * 2,
                          "groups": [["bound_reached", "r", "CLOSE", 2]]},
                         {"deadlocks": report["deadlocks"],
                          "bound_reached": [[r["trace"], r["witness"]] for r in report["bound_reached"]],
                          "groups": [[g["kind"], g["at"], g["after"], g["count"]] for g in report["groups"]]})


class NextCommandTest(unittest.TestCase):
    def test_initial_prints_the_initial_values(self):
        # Execute
        code, out, _ = ask_next(self, "--initial")

        # Assert
        self.assertEqual((0, {"candidates": [{"params": {}, "values": [2]}]}), (code, json.loads(out)))

    def test_edge_prints_the_values_after_the_edge_from_a_runtime_state(self):
        # Setup
        state = json.dumps({"state_id": "a", "state_name": "counting", "values": [{"name": "n", "value": 1}]})

        for edge_index, want in (("0", [{"params": {}, "values": [0]}]), ("1", [])):
            with self.subTest(edge=edge_index):
                # Execute
                code, out, _ = ask_next(self, "--state", state, "--edge", edge_index)

                # Assert
                self.assertEqual((0, {"candidates": want}), (code, json.loads(out)))

    def test_edge_reads_an_instance_back_as_it_printed_it(self):
        # Setup
        from contextlib import redirect_stdout
        from csdfbmc.next import main
        d = os.path.join(ROOT, "examples", "csdfirbmc", "attempts")
        state = json.dumps({"state_id": "running", "values": [{"name": "m", "value": {"t1": {"at": "attSent", "fields": {"優先度": 1}}}}]})
        out = io.StringIO()

        # Execute
        with redirect_stdout(out), redirect_stderr(io.StringIO()):
            code = main([os.path.join(d, "attempts.json"), os.path.join(d, "checks.py"), "--evaluator-module", "csdfbmc.python_glue", "--state", state, "--edge", "0"])

        # Assert
        self.assertEqual(0, code)
        self.assertNotEqual([], json.loads(out.getvalue())["candidates"])


if __name__ == "__main__":
    unittest.main()


class ChecksDataTest(unittest.TestCase):
    """csdfirbmc reads the checks data, a JSON file, where it reads the
    checks module, its functions given by the DEFS of the glue
    (docs/GLUE_COMMANDS.md, Checks data and checks code)."""

    # The name of the file of the checks data: the content tells it from a
    # checks module, not the name.
    data_name = "checks.data"

    def walk(self, data, defs="", *args, d=COUNTER):
        from csdfbmc.__main__ import main
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        paths = [os.path.join(tmp.name, n) for n in ("d.json", self.data_name, "defs.py")]
        for path, text in zip(paths, (json.dumps(d), json.dumps(data), defs)):
            with open(path, "w", encoding="utf-8") as f:
                f.write(text)
        out, err = io.StringIO(), io.StringIO()
        from contextlib import redirect_stdout
        with redirect_stdout(out), redirect_stderr(err):
            code = main([paths[0], paths[1], "--evaluator-module", f"csdfbmc.python_glue {paths[2]}", *args])
        return code, out.getvalue(), err.getvalue()

    def test_data_naming_no_function_walks_as_the_module_of_the_same_tables(self):
        # Setup
        data = {"csdf-checks": 1, "types": {}, "environment": {"$_0 が 正": True}}

        # Execute
        code, out, err = self.walk(data, "", "--max-states", "10", d=UNKNOWN_GUARD)

        # Assert
        _, want, _ = walk(self, "--evaluator-module", "csdfbmc.python_glue", "--max-states", "10", d=UNKNOWN_GUARD,
                          checks='TYPES = {}\nENVIRONMENT = {"$_0 が 正": True}\n')
        self.assertEqual(want, out, err)

    def test_an_invariant_named_by_the_data_is_checked_with_the_defs(self):
        # Setup
        data = {"csdf-checks": 1, "types": {}, "invariants": [{"name": "n is small", "holds": "small"}]}

        # Execute
        code, out, err = self.walk(data, "def small(n):\n    return n < 2\n")

        # Assert
        self.assertEqual(1, code, err)
        _, want, _ = walk(self, "--evaluator-module", "csdfbmc.python_glue",
                          checks='TYPES = {}\nINVARIANTS = {"n is small": lambda n: n < 2}\n')
        self.assertEqual(want, out)

    def test_a_ghost_updated_by_the_defs_is_followed(self):
        # Setup
        data = {"csdf-checks": 1, "types": {}, "ghosts": [{"name": "steps", "initial": 0, "updates": {"dec": "count"}}],
                "invariants": [{"name": "few steps", "holds": "few"}]}

        # Execute
        code, out, err = self.walk(data, "def count(steps):\n    return steps + 1\n\ndef few(steps):\n    return steps < 2\n")

        # Assert
        _, want, _ = walk(self, "--evaluator-module", "csdfbmc.python_glue",
                          checks='TYPES = {}\nGHOSTS = {"steps": (0, {"dec": lambda steps: steps + 1})}\n'
                                 'INVARIANTS = {"few steps": lambda steps: steps < 2}\n')
        self.assertEqual((1, want), (code, out), err)

    def test_a_function_of_the_environment_is_decided_by_the_defs(self):
        # Setup
        data = {"csdf-checks": 1, "types": {}, "environment": {"$_0 が 正": {"decide": "positive"}}}

        # Execute
        code, out, err = self.walk(data, "def positive(n):\n    return n > 0\n", d=UNKNOWN_GUARD)

        # Assert
        _, want, _ = walk(self, "--evaluator-module", "csdfbmc.python_glue", d=UNKNOWN_GUARD,
                          checks='TYPES = {}\nENVIRONMENT = {"$_0 が 正": lambda n: n > 0}\n')
        self.assertEqual((1, want), (code, out), err)

    def test_a_function_the_defs_do_not_define_is_a_loading_error(self):
        # Setup
        data = {"csdf-checks": 1, "types": {}, "invariants": [{"name": "i", "holds": "missing"}]}

        # Execute
        code, _, err = self.walk(data)

        # Assert
        self.assertEqual(2, code)
        self.assertIn("'missing'", err)

    def test_data_of_another_version_is_a_loading_error(self):
        # Execute
        code, _, err = self.walk({"csdf-checks": 2, "types": {}})

        # Assert
        self.assertEqual(2, code)
        self.assertIn("csdf-checks 2", err)

    def test_symmetry_of_data_naming_no_function_walks_fewer_states(self):
        # Setup
        from csdfbmc.tests.test_por import ONE_WAY
        data = {"csdf-checks": 1, "types": {"k": {"values": ["a", "b", "c"]}}, "symmetric": ["k"]}

        # Execute
        code, out, err = self.walk(data, "", "--symmetry", d=ONE_WAY)

        # Assert
        self.assertEqual(1, code, err)
        self.assertEqual("states: 10", out.splitlines()[0])

    def test_symmetry_that_the_defs_of_the_data_refuse_is_a_loading_error(self):
        # Setup
        from csdfbmc.tests.test_por import ONE_WAY
        data = {"csdf-checks": 1, "types": {"k": {"values": ["a", "b", "c"]}}, "symmetric": ["k"],
                "invariants": [{"name": "x", "holds": "no_a"}]}

        # Execute
        code, _, err = self.walk(data, 'def no_a(m):\n    return "a" not in m\n', "--symmetry", d=ONE_WAY)

        # Assert
        self.assertEqual(2, code)
        self.assertIn("the constant 'a' names one symmetric ID", err)

    def test_a_glue_run_as_a_command_is_asked_the_code(self):
        # Setup
        from csdfbmc.__main__ import main
        from contextlib import redirect_stdout
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        paths = [os.path.join(tmp.name, n) for n in ("d.json", "checks.json", "defs.py")]
        data = {"csdf-checks": 1, "types": {}, "ghosts": [{"name": "seen", "initial": {"set": []}, "updates": {"dec": "see"}}],
                "invariants": [{"name": "few", "holds": "few"}]}
        for path, text in zip(paths, (json.dumps(COUNTER), json.dumps(data),
                                      "def see(seen, n):\n    return seen | {n}\n\ndef few(seen):\n    return len(seen) < 2\n")):
            with open(path, "w", encoding="utf-8") as f:
                f.write(text)
        command = shlex.join(["env", f"PYTHONPATH={ROOT}", sys.executable, "-s", "-B", "-m", "csdfbmc.python_glue", paths[2]])
        out, err = io.StringIO(), io.StringIO()

        # Execute
        with redirect_stdout(out), redirect_stderr(err):
            code = main([paths[0], paths[1], "--evaluator", command])

        # Assert
        self.assertEqual(1, code, err.getvalue())
        self.assertIn("invariant 'few' broken at a [0] {'seen': {1, 2}}", out.getvalue())

    def test_a_glue_run_as_a_command_is_given_the_types_of_data_naming_no_function(self):
        # Setup
        from csdfbmc.__main__ import main
        from contextlib import redirect_stdout
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        paths = [os.path.join(tmp.name, n) for n in ("d.json", "checks.json")]
        d = dict(COUNTER, init_post=[atom("$n' == len(type_values('N'))")])
        data = {"csdf-checks": 1, "types": {"N": {"values": [5, 6]}}}
        for path, doc in zip(paths, (d, data)):
            with open(path, "w", encoding="utf-8") as f:
                json.dump(doc, f)
        command = shlex.join(["env", f"PYTHONPATH={ROOT}", sys.executable, "-s", "-B", "-m", "csdfbmc.python_glue"])
        out, err = io.StringIO(), io.StringIO()

        # Execute
        with redirect_stdout(out), redirect_stderr(err):
            code = main([paths[0], paths[1], "--evaluator", command])

        # Assert
        self.assertEqual(1, code, err.getvalue())
        self.assertIn("deadlock at b [] after ['dec', 'dec', 'stop']", out.getvalue())

    def test_a_checks_module_is_told_by_its_content_whatever_its_name(self):
        # Setup
        from csdfbmc.__main__ import main
        from contextlib import redirect_stdout
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        paths = [os.path.join(tmp.name, n) for n in ("d.json", "checks.json")]
        for path, text in zip(paths, (json.dumps(COUNTER), 'TYPES = {}\nINVARIANTS = {"small": lambda n: n < 2}\n')):
            with open(path, "w", encoding="utf-8") as f:
                f.write(text)
        out, err = io.StringIO(), io.StringIO()

        # Execute
        with redirect_stdout(out), redirect_stderr(err):
            code = main([paths[0], paths[1], "--evaluator-module", "csdfbmc.python_glue"])

        # Assert
        self.assertEqual(1, code, err.getvalue())
        self.assertIn("invariant 'small' broken", out.getvalue())
