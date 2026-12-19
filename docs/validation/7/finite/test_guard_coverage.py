"""The guard coverage driver (DRIVER_ja.md#ガード網羅判定ドライバー) on the coin box: it returns each edge's guard tree
with the leaves' values the edge sequences matching a trace evaluate, from which MC/DC is judged as the objective
function does (DEFS_ja.md#目的関数).

Counterexamples: a driver that keeps only the values of the edges a sequence takes judges no leaf covered, whatever
the traces; and a driver that returns the leaves' values without the tree leaves MC/DC undecided.

The executable reads a Trace per line and writes a Judgement per line (GUARD_JUDGE_JSON_ja.md): per edge, its name,
its guard tree and the lists of the leaves' values; it ends with 0, with 1 when a trace has no matching sequence,
with 2 when a trace is unreadable. A judgement that kept the values each leaf took, not the lists, would leave MC/DC
undecided: two sets of lists with the same values per leaf decide different leaves."""
import json
import unittest
from types import SimpleNamespace

import load  # noqa: F401  (the import path)
import drivers
import testgen
from model import And, Or, Not, Leaf, Model, TAU, internal
from step import step
from typed import Defs, Typed, event_json, event_of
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


# P0 --a--> P1 --tau--> P2, and P2 --tau ; false--> P3: only a sequence that goes on with τ after the trace's last
# event reaches P2 and evaluates its guard.
_AFTER = {"t_a": ("P0 --> P1 : a", ("a",)), "t_1": ("P1 --> P2 : tau", TAU), "t_2": ("P2 --> P3 : tau ; false", TAU)}
AFTER_LAST = Typed(
    model=Model(init=lambda: [("P0",)], state_id=lambda s: s[0],
                edges=[("P0", "t_a", "P1"), ("P1", "t_1", "P2"), ("P2", "t_2", "P3")], label=lambda e: _AFTER[e],
                inputs={}, guard=lambda e, s, b: e != "t_2", leaves=lambda e, s, b: [False] if e == "t_2" else [],
                guard_tree=lambda e: Leaf(0) if e == "t_2" else And(()),
                trans=lambda e, s, b: [({"t_a": "P1", "t_1": "P2", "t_2": "P3"}[e],)]),
    channel_types={}, var_types={"P0": {}, "P1": {}, "P2": {}, "P3": {}}, vars_of=lambda s: {},
    make_state=lambda sid, vs: (sid,))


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

    def test_a_sequence_that_goes_on_with_internal_events_after_the_last_event_matches_the_trace(self):
        a = trace({"event": "a"})
        self.assertEqual(drivers.guard_coverage(AFTER_LAST, Defs(DEFS), a, "some")["t_2"], (Leaf(0), [(False,)]))
        self.assertNotIn("t_2", drivers.guard_coverage(AFTER_LAST, Defs(DEFS), a, "all"))

    def test_counterexample_a_driver_that_ends_every_sequence_at_the_last_event_misses_a_value(self):
        a = trace({"event": "a"})
        self.assertNotIn("t_2", drivers.guard_coverage(AFTER_LAST, Defs(DEFS), a, "some", after_last=False))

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


def lines(*traces_):
    return [json.dumps(tr) for tr in traces_]


def mcdc_of_lines(out):
    """MC/DC of the union of the judgements' evaluations, by the objective's MC/DC."""
    trees, evaluations = {}, set()
    for line in out:
        for ej in json.loads(line)["edges"]:
            trees[ej["edge"]] = tree_of(ej["tree"])
            evaluations |= {(ej["edge"], tuple(v)) for v in ej["evaluations"]}
    return testgen.mcdc(SimpleNamespace(guard_tree=lambda e: trees[e]), SimpleNamespace(evaluations=evaluations))


def tree_of(j):
    if "leaf" in j:
        return Leaf(j["leaf"])
    if "not" in j:
        return Not(tree_of(j["not"]))
    return (And if "and" in j else Or)(tuple(tree_of(x) for x in j.get("and", j.get("or"))))


class GuardCoverageLinesTest(unittest.TestCase):
    def run_lines(self, *traces_, match="all"):
        return drivers.guard_coverage_lines(COIN_BOX, Defs(DEFS), lines(*traces_), match)

    def test_a_judgement_names_each_edge_with_its_tree_and_the_lists_of_its_leaves_values(self):
        status, out = self.run_lines(trace(C2, C1, C2))
        self.assertEqual(status, 0)
        got = {ej["edge"]: ej for ej in json.loads(out[0])["edges"]}
        coin = COIN_BOX.model.label("e_coin")[0]
        self.assertEqual(got[coin]["tree"], {"and": [{"leaf": 0}, {"leaf": 1}]})
        self.assertEqual(sorted(got[coin]["evaluations"]), [[True, False], [True, True]])

    def test_the_mcdc_of_a_trace_set_is_that_of_the_union_of_the_judgements(self):
        status, out = self.run_lines(trace(C2), trace(C2, C1, C2))
        self.assertEqual(status, 0)
        self.assertEqual(mcdc_of_lines(out), coverage(self.run_driver_union(trace(C2), trace(C2, C1, C2))))

    def run_driver_union(self, *traces_):
        union = {}
        for tr in traces_:
            for e, (tree, vs) in drivers.guard_coverage(COIN_BOX, Defs(DEFS), tr).items():
                union.setdefault(e, (tree, set()))[1].update(vs)
        return {e: (tree, sorted(vs)) for e, (tree, vs) in union.items()}

    def test_a_trace_no_sequence_matches_is_unmatched_and_ends_with_1(self):
        status, out = self.run_lines(trace(C2), trace(C2, C2))
        self.assertEqual((status, json.loads(out[1])), (1, {"version": 1, "unmatched": True}))

    def test_an_unreadable_trace_ends_with_2(self):
        status, out = self.run_lines(trace(C2, C2), {"version": 1, "events": [], "extra": 0})
        self.assertEqual(status, 2)
        self.assertIn("unreadable", json.loads(out[1]))

    def test_counterexample_the_values_each_leaf_took_leave_mcdc_undecided(self):
        per_leaf = lambda vs: [sorted({v[i] for v in vs}) for i in range(2)]
        pairs, singles = [(True, True), (False, False)], [(True, True), (False, True), (True, False)]
        self.assertEqual(per_leaf(pairs), per_leaf(singles))
        tree = And((Leaf(0), Leaf(1)))
        self.assertNotEqual(coverage({"e": (tree, pairs)}), coverage({"e": (tree, singles)}))


if __name__ == "__main__":
    unittest.main()
