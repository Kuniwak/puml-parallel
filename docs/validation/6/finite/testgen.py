"""6. The test generation driver (DRIVER_ja.md#テスト生成ドライバー) and the objective functions CSDF gives
(DEFS_ja.md#目的関数), finite mode.

A step is FIRE(b) for a visible event b or ✓, or OBSERVE. Replaying steps from the τ closure of the initial
states keeps the set of states the model may be in, and records the evaluations it makes: (edge, leaves) for every
guard it evaluates, and the edges whose transitions it follows.
"""
import json
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from dataclasses import dataclass
from model import TICK, pattern_events_finite, internal, out_edges
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "3", "finite"))
from guard import evaluate  # noqa: E402

OBSERVE = "observe"


@dataclass(frozen=True)
class Fire:
    event: object  # a visible event, or TICK


@dataclass
class Replay:
    states: frozenset   # the states the model may be in
    evaluations: set    # (edge, leaves as a tuple)
    taken: set          # edges whose transitions were followed
    ended: bool         # ✓ was fired


def bound_out(m, s):
    """(edge, event) of each out-edge of s and each event its pattern stands for."""
    return [(e, b) for e in out_edges(m, s) for u in [m.pattern(e)]
            for b in ([TICK] if u == TICK else pattern_events_finite(m, u, lambda e=e: m.send(e, s)))]


def evaluate_at(m, r, s, e, b):
    """Evaluates the guard of e at s and b, records it, and gives the post-states it allows."""
    r.evaluations.add((e, tuple(m.leaves(e, s, b))))
    if not m.guard(e, s, b):
        return []
    if b == TICK:
        return [None]
    return m.trans(e, s, b)


def close(m, r, ss):
    """The τ closure of ss, recording the internal edges' evaluations and transitions."""
    out, frontier = set(ss), list(ss)
    while frontier:
        s = frontier.pop()
        for e, b in bound_out(m, s):
            if internal(b):
                posts = evaluate_at(m, r, s, e, b)
                if posts:
                    r.taken.add(e)
                for s2 in posts:
                    if s2 not in out:
                        out.add(s2)
                        frontier.append(s2)
    return frozenset(out)


def start(m):
    r = Replay(frozenset(), set(), set(), False)
    r.states = close(m, r, m.init())
    return r


def apply(m, r, step):
    """The replay r after step, a copy."""
    r = Replay(r.states, set(r.evaluations), set(r.taken), r.ended)
    if step == OBSERVE:
        for s in r.states:
            for e, b in bound_out(m, s):
                evaluate_at(m, r, s, e, b)
        return r
    posts = set()
    for s in r.states:
        for e, b in bound_out(m, s):
            if b == step.event:
                ps = evaluate_at(m, r, s, e, b)
                if ps:
                    r.taken.add(e)
                posts |= {p for p in ps if p is not None}
    if step.event == TICK:
        r.ended, r.states = True, frozenset()
    else:
        r.states = close(m, r, posts)
    return r


def replay(m, steps):
    r = start(m)
    for st in steps:
        r = apply(m, r, st)
    return r


def model_text(b):
    """The order of the visible events where no serialize is linked: the UTF-16 code units of the JSON of the model's
    own event."""
    return json.dumps(b, default=repr).encode("utf-16-be")


def candidates(m, r, key=model_text):
    """The steps the driver may take next, in the order that breaks ties: the visible events some state may take
    (guard true and a post-state), by key, then ✓, then OBSERVE. None after ✓."""
    if r.ended:
        return []
    fires = set()
    for s in r.states:
        for e, b in bound_out(m, s):
            if not internal(b) and m.guard(e, s, b) and (b == TICK or m.trans(e, s, b)):
                fires.add(b)
    visible = sorted((b for b in fires if b != TICK), key=key)
    return [Fire(b) for b in visible] + ([Fire(TICK)] if TICK in fires else []) + [OBSERVE]


def mcdc(guard_tree, r):
    """The guard MC/DC of the replay: the number of (edge, leaf) pairs some two evaluations of the edge show to decide
    its guard alone: they differ in that leaf only, and the guard's values differ (unique cause)."""
    covered = set()
    by_edge = {}
    for e, ls in r.evaluations:
        by_edge.setdefault(e, set()).add(ls)
    for e, vs in by_edge.items():
        tree = guard_tree(e)
        for v in vs:
            for w in vs:
                diff = [i for i in range(len(v)) if v[i] != w[i]]
                if len(diff) == 1 and evaluate(tree, list(v)) != evaluate(tree, list(w)):
                    covered.add((e, diff[0]))
    return len(covered)


def edge_coverage(guard_tree, r):
    """The number of edges whose transitions the replay followed."""
    return len(r.taken)


def generate(m, objective, budget, key=model_text):
    """The greedy driver, the objective taking the guard trees of m (its guard_tree) and a replay: at each position,
    the candidate step of the largest increase of the objective, ties broken by the order of candidates (key orders
    the visible events), an increase of zero or less included; it stops at the budget or after ✓."""
    steps, r = [], start(m)
    value = objective(m.guard_tree, r)
    while len(steps) < budget:
        best = None
        for c in candidates(m, r, key):
            r2 = apply(m, r, c)
            gain = objective(m.guard_tree, r2) - value
            if best is None or gain > best[0]:
                best = (gain, c, r2)
        if best is None:
            break
        _, c, r = best
        steps.append(c)
        value = objective(m.guard_tree, r)
    return steps
