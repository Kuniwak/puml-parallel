"""The guard coverage driver (DRIVER_ja.md#ガード網羅判定ドライバー) on the coin box: it returns each edge's guard tree
with the leaves' values the edge sequences matching a trace evaluate, from which MC/DC is judged as the objective
function does (DEFS_ja.md#目的関数).

Counterexamples: a driver that keeps only the values of the edges a sequence takes judges no leaf covered, whatever
the traces; and a driver that returns the leaves' values without those of the guard leaves MC/DC undecided.

An observation evaluates the guards of the events that did not occur; without it, the fires of a generated test judge
lower than the replay of the test.

The executable reads a StepSequence per line and writes a Judgement per line (GUARD_JUDGE_JSON_ja.md): per edge, its name,
the lists of the leaves' values, each with the value of the guard; it ends with 0, with 6 when a trace has no
matching sequence, with 4 when a trace is unreadable. A judgement that kept the values each leaf took, not the lists, would leave MC/DC
undecided: two sets of lists with the same values per leaf decide different leaves."""
import json
import unittest
from dataclasses import replace
from types import SimpleNamespace

import load  # noqa: F401  (the import path)
import drivers
import testgen
from model import And, Or, Op, Leaf, Model, TAU, internal
from step import step
from typed import Defs, Typed, event_json, event_of
from typed_examples import COIN_BOX, LINKED
from traces import traces

OBSERVED = {"method": "OBSERVE"}
C1, C2 = {"type": "CHANNEL", "name": "coin", "value": 1}, {"type": "CHANNEL", "name": "coin", "value": 2}


def coverage(result):
    """The (edge, leaf) pairs the result shows to decide their guard alone, by the objective's MC/DC."""
    r = SimpleNamespace(evaluations={(e, ls) for e, (_, lss) in result.items() for ls in lss})
    return testgen.mcdc(lambda e: result[e][0], r)


def taken_only(t, trace):
    """The counterexample: the values of the leaves of the edges the sequences take, and of no other edge."""
    m, out = t.model, {}
    tr = [event_of(t, Defs(LINKED), j["event"]) for j in trace["steps"]]

    def go(s, i, taus):
        for e, b, s2 in step(m, s):
            if (internal(b) and taus < 4) or (i < len(tr) and b == tr[i]):
                out.setdefault(e, (m.guard_tree(e), set()))[1].add(tuple(m.leaves(e, s, b)))
                go(s2, i if internal(b) else i + 1, taus + 1 if internal(b) else 0)

    for s in m.init():
        go(s, 0, 0)
    return {e: (tree, sorted(v, key=repr)) for e, (tree, v) in out.items()}


# P0 --a--> P1 --tau--> P2, and P2 --tau ; false--> P3: only a sequence that goes on with τ after the trace's last
# event reaches P2 and evaluates its guard.
_AFTER = {"t_a": ("P0 --> P1 : a", ("a",)), "t_1": ("P1 --> P2 : tau", TAU), "t_2": ("P2 --> P3 : tau ; false", TAU)}
AFTER_LAST = Typed(
    model=Model(init=lambda: [("P0",)], state_id=lambda s: s[0],
                edges=[("P0", "t_a", "P1"), ("P1", "t_1", "P2"), ("P2", "t_2", "P3")], var_of=lambda s: {}, name=lambda e: _AFTER[e][0], pattern=lambda e: _AFTER[e][1],
                inputs={}, guard=lambda e, s, b: e != "t_2", leaves=lambda e, s, b: [False] if e == "t_2" else [],
                leaf_texts=lambda e: ["false"] if e == "t_2" else [], guard_tree=lambda e: Leaf(0) if e == "t_2" else And(()),
                trans=lambda e, s, b: [({"t_a": "P1", "t_1": "P2", "t_2": "P3"}[e],)]),
    channel_types={}, var_types={"P0": {}, "P1": {}, "P2": {}, "P3": {}}, make_state=lambda sid, vs: (sid,))


def sequence(*steps):
    """The StepSequence of the steps, each OBSERVED or the event fired."""
    return {"version": 1, "steps": [x if x == OBSERVED else drivers.perform(x) for x in steps]}


class GuardCoverageTest(unittest.TestCase):
    def run_driver(self, tr, mode="all"):
        return drivers.guard_coverage(COIN_BOX, Defs(LINKED), tr, mode)

    def test_the_driver_returns_each_edge_s_guard_tree_with_its_leaves_values(self):
        got = self.run_driver(sequence(C2, C1, C2))
        self.assertEqual(got["e_coin"], (And((Leaf(0), Leaf(1))), [(True, False), (True, True)]))
        self.assertEqual(got["e_refund"], (Leaf(0), [(False,), (True,)]))

    def test_a_trace_covers_a_leaf_by_a_guard_its_sequence_evaluates_false(self):
        # Idle(3) refuses coin.2 (3 + 2 > 3) before the refund takes it back to Idle(0).
        self.assertEqual(coverage(self.run_driver(sequence(C2, C1, C2))), 2)

    def test_a_trace_no_sequence_matches_has_no_tree(self):
        self.assertEqual(self.run_driver(sequence(C2, C2)), {"no_match": True})

    def test_a_sequence_that_goes_on_with_internal_events_after_the_last_event_matches_the_sequence(self):
        a = sequence({"type": "EVENT", "name": "a"})
        self.assertEqual(drivers.guard_coverage(AFTER_LAST, Defs(LINKED), a, "some")["t_2"], (Leaf(0), [(False,)]))
        self.assertEqual(drivers.guard_coverage(AFTER_LAST, Defs(LINKED), a, "all")["t_2"], (Leaf(0), []))

    def test_counterexample_a_driver_that_ends_every_sequence_at_the_last_event_misses_a_value(self):
        a = sequence({"type": "EVENT", "name": "a"})
        self.assertEqual(drivers.guard_coverage(AFTER_LAST, Defs(LINKED), a, "some", after_last=False)["t_2"], (Leaf(0), []))

    def test_counterexample_keeping_only_the_edges_taken_covers_no_leaf_on_any_sequence(self):
        for tr in traces(COIN_BOX.model, 4):
            if "tick" in tr:
                continue
            j = sequence(*(event_json(COIN_BOX, Defs(LINKED), b) for b in tr))
            with self.subTest(json.dumps(j["steps"])):
                self.assertEqual(coverage(taken_only(COIN_BOX, j)), 0)
        self.assertGreater(coverage(self.run_driver(sequence(C2, C1, C2))), 0)

    def test_counterexample_the_same_leaves_values_decide_different_leaves_under_different_trees(self):
        values = [(True, True), (True, False)]
        under_and = {"e": (And((Leaf(0), Leaf(1))), values)}
        under_or = {"e": (Or((Leaf(0), Leaf(1))), values)}
        self.assertNotEqual(coverage(under_and), coverage(under_or))


def lines(*traces_):
    return [json.dumps(tr) for tr in traces_]


def mcdc_of_lines(out):
    """MC/DC of the union of the judgements' evaluations, counted from the lines alone: the (edge, leaf) pairs some two
    evaluations of the edge that differ in that leaf only, and in the guard, show to decide."""
    by_edge = {}
    for line in out:
        for ej in json.loads(line)["edges"]:
            by_edge.setdefault(ej["edge"], set()).update((tuple(v["leaves"]), v["guard"]) for v in ej["evaluations"])
    covered = set()
    for e, vs in by_edge.items():
        for v, g in vs:
            for w, h in vs:
                diff = [i for i in range(len(v)) if None not in (v[i], w[i]) and v[i] != w[i]]
                if len(diff) == 1 and g != h:
                    covered.add((e, diff[0]))
    return len(covered)


class GuardCoverageLinesTest(unittest.TestCase):
    def run_lines(self, *traces_, match="all"):
        return drivers.guard_coverage_lines(COIN_BOX, Defs(LINKED), lines(*traces_), match)

    def test_a_judgement_names_each_edge_with_the_values_of_its_leaves_and_of_its_guard(self):
        status, out = self.run_lines(sequence(C2, C1, C2))
        self.assertEqual(status, 0)
        got = {ej["edge"]: ej for ej in json.loads(out[0])["edges"]}
        coin = COIN_BOX.model.name("e_coin")
        self.assertEqual(got[coin], {"edge": coin, "leaf_texts": ["x > 0", "n + x <= 3"], "evaluations": [{"leaves": [True, False], "guard": False},
                                                                   {"leaves": [True, True], "guard": True}]})

    def test_a_judgement_has_every_edge_with_no_evaluation_where_none_was_made(self):
        _, out = self.run_lines(sequence())
        got = {ej["edge"]: ej["evaluations"] for ej in json.loads(out[0])["edges"]}
        self.assertEqual(set(got), {COIN_BOX.model.name(e) for _, e, _ in COIN_BOX.model.edges})
        self.assertEqual(got[COIN_BOX.model.name("e_end")], [])

    def test_a_leaf_not_evaluated_is_null(self):
        # x > 0 is false of coin.0, and python evaluates n + x <= 3 no more.
        box = replace(COIN_BOX, model=replace(COIN_BOX.model, inputs={"coin": [0, 1]}))
        _, out = drivers.guard_coverage_lines(box, Defs(LINKED), lines(sequence(OBSERVED)))
        got = {ej["edge"]: ej["evaluations"] for ej in json.loads(out[0])["edges"]}
        self.assertIn({"leaves": [False, None], "guard": False}, got[COIN_BOX.model.name("e_coin")])

    def test_a_guard_of_any_operator_on_booleans_is_judged_by_its_value(self):
        # The guard of the refund is now a != a: no list of the operators JSON would name holds every operator.
        xor = Op(lambda bs: bs[0] != bs[1], (Leaf(0), Leaf(0)))
        box = replace(COIN_BOX, model=replace(COIN_BOX.model, guard_tree=lambda e: xor if e == "e_refund"
                                              else COIN_BOX.model.guard_tree(e)))
        _, out = drivers.guard_coverage_lines(box, Defs(LINKED), lines(sequence(C2, C1, C2)))
        got = {ej["edge"]: ej["evaluations"] for ej in json.loads(out[0])["edges"]}
        self.assertEqual({v["guard"] for v in got[COIN_BOX.model.name("e_refund")]}, {False})

    def test_the_mcdc_of_a_trace_set_is_that_of_the_union_of_the_judgements(self):
        status, out = self.run_lines(sequence(C2), sequence(C2, C1, C2))
        self.assertEqual(status, 0)
        self.assertEqual(mcdc_of_lines(out), coverage(self.run_driver_union(sequence(C2), sequence(C2, C1, C2))))

    def run_driver_union(self, *traces_):
        union = {}
        for tr in traces_:
            for e, (tree, vs) in drivers.guard_coverage(COIN_BOX, Defs(LINKED), tr).items():
                union.setdefault(e, (tree, set()))[1].update(vs)
        return {e: (tree, sorted(vs, key=repr)) for e, (tree, vs) in union.items()}

    def steps_json(self, budget):
        """The steps the test generation driver writes for the guard MC/DC, and the value of their replay."""
        m = COIN_BOX.model
        [steps], _ = testgen.generate(m, lambda g, certain, possible: testgen.mcdc(g, possible), budget, 100, 0)
        js = [OBSERVED if st == testgen.OBSERVE else event_json(COIN_BOX, Defs(LINKED), st.event) for st in steps]
        return js, testgen.mcdc(m.guard_tree, testgen.replay(m, steps))

    def test_the_generated_steps_judged_with_their_observations_reach_the_value_of_their_replay(self):
        js, value = self.steps_json(4)
        self.assertEqual(js[0], OBSERVED)
        status, out = self.run_lines(sequence(*js), match="some")
        self.assertEqual((status, mcdc_of_lines(out)), (0, value))

    def test_the_replay_counts_a_run_that_cannot_finish_and_the_judgement_does_not(self):
        # After coin.1 and coin.2 the box may have refunded: vend's guard is then false, and that run cannot vend.
        m, vend = COIN_BOX.model, testgen.Fire(("vend",))
        steps = [testgen.Fire(("coin", 1)), testgen.Fire(("coin", 2)), vend]
        self.assertIn(("e_vend", (False,)), testgen.replay(m, steps).evaluations)
        js = [event_json(COIN_BOX, Defs(LINKED), st.event) for st in steps]
        got = drivers.guard_coverage(COIN_BOX, Defs(LINKED), sequence(*js), "some")
        self.assertNotIn((False,), got["e_vend"][1])

    def test_the_leaves_the_test_generation_driver_reports_covered_are_those_the_judgements_of_all_cover(self):
        for budget in range(1, 7):
            with self.subTest(max_steps=budget):
                _, out, [report] = drivers.testgen_driver(COIN_BOX, Defs(LINKED), budget, 100, 100)
                covered = [x for x in json.loads(report)["items"] if x["item"]["type"] == "LEAF" and x["status"] == "COVERED"]
                self.assertEqual(len(covered), mcdc_of_lines(self.run_lines(*map(json.loads, out), match="all")[1]))

    def test_counterexample_the_fires_alone_judge_lower_than_the_replay(self):
        js, value = self.steps_json(4)
        _, out = self.run_lines(sequence(*(j for j in js if j != OBSERVED)), match="some")
        self.assertLess(mcdc_of_lines(out), value)

    def test_an_observation_evaluates_the_guard_of_an_event_that_did_not_occur(self):
        # vend needs 2 coins: only the observation at Idle(0) evaluates its guard false.
        vend = COIN_BOX.model.name("e_vend")
        edges = lambda *js: {ej["edge"]: ej["evaluations"] for ej in json.loads(self.run_lines(sequence(*js))[1][0])["edges"]}
        self.assertEqual(edges()[vend], [])
        self.assertEqual(edges(OBSERVED)[vend], [{"leaves": [False], "guard": False}])

    def test_a_trace_no_sequence_matches_has_null_edges_and_ends_with_6(self):
        status, out = self.run_lines(sequence(C2), sequence(C2, C2))
        self.assertEqual((status, json.loads(out[1])), (6, {"version": 1, "edges": None}))

    def test_an_unreadable_trace_ends_with_4(self):
        status, out = self.run_lines(sequence(C2, C2), {"version": 1, "steps": [], "extra": 0})
        self.assertEqual(status, 4)
        self.assertIn("error", json.loads(out[1]))

    def test_counterexample_the_values_each_leaf_took_leave_mcdc_undecided(self):
        per_leaf = lambda vs: [sorted({v[i] for v in vs}) for i in range(2)]
        pairs, singles = [(True, True), (False, False)], [(True, True), (False, True), (True, False)]
        self.assertEqual(per_leaf(pairs), per_leaf(singles))
        tree = And((Leaf(0), Leaf(1)))
        self.assertNotEqual(coverage({"e": (tree, pairs)}), coverage({"e": (tree, singles)}))


if __name__ == "__main__":
    unittest.main()
