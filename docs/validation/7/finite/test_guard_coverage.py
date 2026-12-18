"""The guard coverage driver (DRIVER_ja.md#ガード網羅判定ドライバー) on the coin box: it returns each edge's guard tree
with the leaves' values the edge sequences matching a trace evaluate, from which MC/DC is judged as the objective
function does (DEFS_ja.md#目的関数).

Counterexamples: a driver that keeps only the values of the edges a sequence takes judges no leaf covered, whatever
the traces; and a driver that returns the leaves' values without the tree leaves MC/DC undecided."""
import json
import unittest
from types import SimpleNamespace

import load  # noqa: F401  (the import path)
import drivers
import testgen
from model import And, Or, Leaf, internal
from step import step
from typed import Defs, event_json, event_of
from typed_examples import COIN_BOX, DEFS
from traces import traces

C1, C2 = {"channel": "coin", "value": 1}, {"channel": "coin", "value": 2}


def coverage(result):
    """The (edge, leaf) pairs the result shows to decide their guard alone, by the objective's MC/DC."""
    m = SimpleNamespace(guard_tree=lambda e: result[e][0])
    r = SimpleNamespace(evaluations={(e, ls) for e, (_, lss) in result.items() for ls in lss})
    return testgen.mcdc(m, r)


def taken_only(t, trace):
    """The counterexample: the values of the leaves of the edges the sequences take, and of no other edge."""
    m, out = t.model, {}
    tr = [event_of(t, Defs(DEFS), j) for j in trace["events"]]

    def go(s, i, taus):
        for e, b, s2 in step(m, s):
            if (internal(b) and taus < 4) or (i < len(tr) and b == tr[i]):
                out.setdefault(e, (m.guard_tree(e), set()))[1].add(tuple(m.leaves(e, s, b)))
                go(s2, i if internal(b) else i + 1, taus + 1 if internal(b) else 0)

    for s in m.init():
        go(s, 0, 0)
    return {e: (tree, sorted(v)) for e, (tree, v) in out.items()}


def trace(*events):
    return {"version": 1, "events": list(events)}


class GuardCoverageTest(unittest.TestCase):
    def run_driver(self, tr, mode="all"):
        return drivers.guard_coverage(COIN_BOX, Defs(DEFS), tr, mode)

    def test_the_driver_returns_each_edge_s_guard_tree_with_its_leaves_values(self):
        got = self.run_driver(trace(C2, C1, C2))
        self.assertEqual(got["e_coin"], (And((Leaf(0), Leaf(1))), [(True, False), (True, True)]))
        self.assertEqual(got["e_refund"], (Leaf(0), [(False,), (True,)]))

    def test_a_trace_covers_a_leaf_by_a_guard_its_sequence_evaluates_false(self):
        # Idle(3) refuses coin.2 (3 + 2 > 3) before the refund takes it back to Idle(0).
        self.assertEqual(coverage(self.run_driver(trace(C2, C1, C2))), 2)

    def test_a_trace_no_sequence_matches_has_no_tree(self):
        self.assertEqual(self.run_driver(trace(C2, C2)), {"no_match": True})

    def test_counterexample_keeping_only_the_edges_taken_covers_no_leaf_on_any_trace(self):
        for tr in traces(COIN_BOX.model, 4):
            if "tick" in tr:
                continue
            j = trace(*(event_json(COIN_BOX, Defs(DEFS), b) for b in tr))
            with self.subTest(json.dumps(j["events"])):
                self.assertEqual(coverage(taken_only(COIN_BOX, j)), 0)
        self.assertGreater(coverage(self.run_driver(trace(C2, C1, C2))), 0)

    def test_counterexample_the_same_leaves_values_decide_different_leaves_under_different_trees(self):
        values = [(True, True), (True, False)]
        under_and = {"e": (And((Leaf(0), Leaf(1))), values)}
        under_or = {"e": (Or((Leaf(0), Leaf(1))), values)}
        self.assertNotEqual(coverage(under_and), coverage(under_or))


if __name__ == "__main__":
    unittest.main()
