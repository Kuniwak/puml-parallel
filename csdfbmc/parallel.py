"""The states of csdfirbmc's walk expanded in worker processes (--jobs).

Expanding a state (csdfbmc.explore.Explorer.expand) reads nothing of the
states the walk met, so the states of the queue are expanded apart, each
worker by a walk of its own that it builds of the same arguments, glue
included. The walk itself stays in one process: it takes the expansions in
the order of its queue and decides alone which states it met, which it
stores, the ample sets and where it stops, so that it walks the states it
walks without workers, in the same order, and reports the same.
"""
from __future__ import annotations

import argparse
import collections
import contextlib
import faulthandler
import multiprocessing
import multiprocessing.pool
import os
import signal
import threading
import time
from collections.abc import Callable, Iterable, Iterator

from csdfbmc import cli, protocol
from csdfbmc.explore import Expansion, State
from csdfbmc.model import Diagram
from csdfbmc.randomwalk import Outcome

# The walk of this worker, which its pool built (_start), or what building
# it raised; the index of each edge of its diagram, by identity; and what
# closes its glue.
_explorer = None
_failed: Exception | None = None
_index: dict[int, int] = {}
_stack = contextlib.ExitStack()

# The states a task expands, and the tasks given out ahead of the walk per
# worker: small enough that the walk soon has the first of them, enough to
# keep every worker busy.
CHUNK = 8
AHEAD = 4

def _ended(signum, _frame):
    """Ends the worker wherever the signal lands, its glue commands killed
    first, running no more of its code. An exception raised here could
    land in the worker's own exit, whose cleanup swallows it, and leave
    the pool waiting for the worker forever."""
    protocol.kill_commands()
    os._exit(128 + signum)


def _said_ended(signum, frame):
    """_ended, writing to the standard error as it gets the signal and as
    it has killed the glue commands."""
    _said("worker", "SIGTERM")
    protocol.kill_commands()
    _said("worker", "glue killed")
    _ended(signum, frame)


def _said(who: str, what: str) -> None:
    """Writes what who, the walk or a worker, does to the standard error."""
    os.write(2, f"{time.time():.3f} csdfirbmc {who} {os.getpid()}: {what}\n".encode())


def _leaving(workers: list) -> str:
    """What the walk says of its pool's workers as it leaves the pool."""
    return "leaving the pool: " + ", ".join(f"worker {w.pid} exit code {w.exitcode}" for w in workers)


def _past(by: float) -> None:
    """Says this worker's pid and writes every thread's traceback, at by.
    Should a thread keep the interpreter from the one that says them, the
    tracebacks come two seconds later all the same, without the pid."""
    left = max(by - time.time(), 0.001)
    faulthandler.dump_traceback_later(left + 2)

    def dump():
        faulthandler.cancel_dump_traceback_later()
        _said("worker", "past its deadline")
        faulthandler.dump_traceback(all_threads=True)
    timer = threading.Timer(left, dump)
    timer.daemon = True
    timer.start()


def deadline() -> float | None:
    """The time.time() by which a watched worker writes where it waits
    (_watch): CSDFBMC_WORKER_DEADLINE, as the tests set it, or None."""
    value = os.environ.get("CSDFBMC_WORKER_DEADLINE")
    return None if value is None else float(value)


def _watch(by: float | None) -> None:
    """Has the pool's SIGTERM end this worker (_ended), taken by a thread
    of its own that waits for it (_waited) and blocked in every other. A
    handler would run in the main thread only between its bytecodes: a
    SIGTERM landing just before the thread blocks in SemLock.acquire, past
    sem_trywait, would leave it asleep in sem_wait, and the pool waiting
    for it, forever. A worker starts its glue before (_start), so that
    the glue does not start with SIGTERM blocked.

    With a deadline by, a time.time(), a worker still running then says
    its pid and writes every thread's traceback to its standard error
    (_past), and it writes how it ends (_said_ended)."""
    signal.pthread_sigmask(signal.SIG_BLOCK, {signal.SIGTERM})
    threading.Thread(target=_waited, args=(_ended if by is None else _said_ended,), daemon=True).start()
    if by is not None:
        _past(by)


def _waited(end: Callable[[int, object], None]) -> None:
    """Waits for SIGTERM, then ends the worker by end."""
    end(signal.sigwait({signal.SIGTERM}), None)


def _start(a: argparse.Namespace, by: float | None) -> None:
    """Builds the walk of this worker, watched until by (_watch). What it raises is kept for the walk
    to raise: a pool restarts a worker whose start fails, forever."""
    global _explorer, _failed, _index
    # A session of its own, first: a ^C, or timeout's SIGTERM, goes to the
    # whole process group, and a pool whose worker it killed hangs on
    # leaving, waiting for a lock the worker held. The walk alone stops on
    # it (csdfbmc.stopping), and leaving it stops the workers. One killed
    # before this holds no lock: it takes one only for its first task.
    os.setsid()
    try:
        _explorer = cli.explorer(a, *_stack.enter_context(cli.opened(a)))
        _index = {id(e): i for i, e in enumerate(_explorer.d.edges)}
    except Exception as e:  # noqa: BLE001 - passed on to the walk
        _failed = e
    # The pool stops a worker with SIGTERM: it ends at once (_watch). Its
    # glue started first, with SIGTERM as without workers; one stopped
    # before ends by SIGTERM's default, its glue with its input.
    _watch(by)


def _in_worker(work: Callable, arg):
    """What work gives for arg with its edges sent by their index in the
    diagram (_sent), or what building the walk or working raised: the walk
    raises it only if it gets to the result."""
    if _failed is not None:
        return _failed
    try:
        return _sent(work(arg))
    except Exception as e:  # noqa: BLE001 - passed on to the walk
        return e


def _sent(x: Expansion | Outcome) -> Expansion | Outcome:
    """x with its edges by their index in the diagram, to send to the walk."""
    if isinstance(x, Expansion):
        x.transitions = [(name, label, t, _index[id(edge)], params) for name, label, t, edge, params in x.transitions]
    elif isinstance(x, Outcome):
        x.steps = [(label, _index[id(edge)], s) for label, edge, s in x.steps]
    else:
        raise TypeError(f"no edges of a {type(x).__name__} to send")
    return x


def _received(x: Expansion | Outcome | Exception, edges: list) -> Expansion | Outcome:
    """x as _in_worker sent it, its edges back from their indices; what
    the worker raised is raised."""
    if isinstance(x, Exception):
        raise x
    if isinstance(x, Expansion):
        x.transitions = [(name, label, t, edges[i], params) for name, label, t, i, params in x.transitions]
    elif isinstance(x, Outcome):
        x.steps = [(label, edges[i], s) for label, i, s in x.steps]
    else:
        raise TypeError(f"no edges of a {type(x).__name__} to take back")
    return x


def _expand_chunk(states: list[State]) -> list:
    return [_in_worker(_explorer.expand, s) for s in states]


# The random walks of this worker, which its pool built (_start_walks).
_walks = None


def _start_walks(a: argparse.Namespace, by: float | None, stepped: Callable[[], None]) -> None:
    """Builds the random walks of this worker, as _start its walk, telling
    stepped each step they take."""
    global _walks
    _start(a, by)
    if _failed is None:
        _walks = cli.random_walks(a, _explorer, stepped)


def _walk_chunk(indices: range) -> list:
    return [_in_worker(_walks.walk, i) for i in indices]


def _in_order(pool: multiprocessing.pool.Pool, task: Callable, next_chunk: Callable, jobs: int) -> Iterator:
    """What task gives for each chunk next_chunk gives (None while it has
    none), the chunks given out AHEAD per worker ahead and the results
    taken back in order. A signal ends the wait for a worker where it is
    (csdfbmc.stopping.interrupted)."""
    pending: collections.deque = collections.deque()
    while True:
        while len(pending) < jobs * AHEAD and (chunk := next_chunk()) is not None:
            pending.append(pool.apply_async(task, (chunk,)))
        if not pending:
            return
        yield from pending.popleft().get()


@contextlib.contextmanager
def _said_leaving(workers: Callable[[], list]):
    """Says each of the workers and its exit code as the walk leaves their
    pool (_leaving)."""
    try:
        yield
    finally:
        _said("walk", _leaving(workers()))


def _leaving_watched(pool: multiprocessing.pool.Pool, by: float | None) -> contextlib.AbstractContextManager:
    """What says the workers of pool as the walk leaves it (_said_leaving)
    if they are watched until by (_watch), else what says nothing. A Pool
    gives its workers only as its private _pool."""
    return contextlib.nullcontext() if by is None else _said_leaving(lambda: pool._pool)


@contextlib.contextmanager
def walking(a: argparse.Namespace, diagram: Diagram, jobs: int, stepped: Callable[[], None]):
    """What takes the random walks in jobs workers (RandomWalks.run's take),
    in order, each worker building its walks of the arguments a and telling
    stepped, which it is given as it starts, each step; None, the walks' own, for one job. The workers
    stop on leaving."""
    if jobs == 1:
        yield None
        return
    by = deadline()
    with multiprocessing.get_context("spawn").Pool(jobs, initializer=_start_walks, initargs=(a, by, stepped)) as pool, _leaving_watched(pool, by):
        def take(indices: range):
            chunks = iter(indices[i:i + CHUNK] for i in range(0, len(indices), CHUNK))
            for out in _in_order(pool, _walk_chunk, lambda: next(chunks, None), jobs):
                yield _received(out, diagram.edges)
        yield take


@contextlib.contextmanager
def expanding(a: argparse.Namespace, diagram: Diagram, jobs: int) -> Iterator[Callable[[list[State], int], Iterable[Expansion]] | None]:
    """What expands the walk's states in jobs workers (Explorer.run's
    expand_all), each building its walk of the arguments a; None, the walk's
    own expansion, for one job. The workers stop on leaving.

    The states are given out in chunks of CHUNK, AHEAD per worker ahead of
    the walk, as the walk adds them, and taken back in order: a level of
    the walk follows the one before without waiting for the workers to
    start on it."""
    if jobs == 1:
        yield None
        return
    by = deadline()
    with multiprocessing.get_context("spawn").Pool(jobs, initializer=_start, initargs=(a, by)) as pool, _leaving_watched(pool, by):
        def expand_all(queue: list[State], start: int) -> Iterator[Expansion]:
            given = start

            def added():
                # The walk adds to the queue as it takes the expansions in.
                nonlocal given
                if given >= len(queue):
                    return None
                chunk, given = queue[given:given + CHUNK], min(given + CHUNK, len(queue))
                return chunk

            for x in _in_order(pool, _expand_chunk, added, jobs):
                yield _received(x, diagram.edges)
        yield expand_all
