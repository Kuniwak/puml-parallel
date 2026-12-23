"""The test generation driver and its objective functions, with counterexamples."""
import unittest
import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import testgen as t
from examples import coin_box, shop, receipts
from model import And, Leaf, Model, Not, Op, Or, TAU, TICK


# The values of other operators on booleans from those of their operands: a != b, implies a b, and a if c else b.
XOR = lambda bs: bs[0] != bs[1]
IMPLIES = lambda bs: not bs[0] or bs[1]
IF_ELSE = lambda bs: bs[1] if bs[0] else bs[2]


def mcdc_of(tree, *leaf_values):
    return t.mcdc(lambda e: tree, t.Replay(frozenset(), {("e", v) for v in leaf_values}, set(), False))


def model(init, edges, name=str):
    """A model of one state variable n: edge -> (source, destination, event, the leaves of its guard at n, the next n)."""
    return Model(init=lambda: [(init[0], init[1])], state_id=lambda s: s[0],
                 edges=[(v[0], e, v[1]) for e, v in edges.items()], name=name, pattern=lambda e: edges[e][2], inputs={},
                 guard=lambda e, s, b: all(edges[e][3](s[1])), leaves=lambda e, s, b: edges[e][3](s[1]),
                 guard_tree=lambda e: And(tuple(Leaf(i) for i in range(len(edges[e][3](init[1]))))),
                 trans=lambda e, s, b: [] if edges[e][1] is None else [(edges[e][1], edges[e][4](s[1]))])


TRUE, SAME = (lambda n: []), (lambda n: n)
# Two branches with no way back: no one sequence takes both.
BRANCH = model(("S", 0), {"l": ("S", "L", ("l",), TRUE, SAME), "r": ("S", "R", ("r",), TRUE, SAME),
                          "l2": ("L", "L", ("x",), TRUE, SAME), "r2": ("R", "R", ("y",), TRUE, SAME)})
# A guard that holds first after three steps, none of which covers anything new but the first.
FAR = model(("S", 0), {"inc": ("S", "S", ("inc",), TRUE, lambda n: min(n + 1, 3)), "go": ("S", "T", ("go",), lambda n: [n >= 3], SAME)})
# The same with a step that leads nowhere, which comes first among the steps of no increase.
AWAY = model(("S", 0), {"away": ("S", "S", ("away",), TRUE, SAME), "inc": ("S", "S", ("inc",), TRUE, lambda n: min(n + 1, 3)),
                        "go": ("S", "T", ("go",), lambda n: [n >= 3], SAME)})
# One event with two edges: a run takes one of them.
CHOICE = model(("S", 0), {"a1": ("S", "A", ("a",), TRUE, SAME), "a2": ("S", "B", ("a",), TRUE, SAME), "b": ("B", "B", ("b",), TRUE, SAME)})
# n grows for ever, and never is below 0.
ENDLESS = model(("S", 0), {"inc": ("S", "S", ("inc",), TRUE, lambda n: n + 1), "bad": ("S", "T", ("bad",), lambda n: [n < 0], SAME)})
# An internal edge out of the initial state.
SILENT = model(("S", 0), {"t": ("S", "T", TAU, TRUE, SAME)})
MODELS = {"coin_box": coin_box, "shop": shop, "receipts": receipts, "branch": BRANCH, "far": FAR, "away": AWAY, "choice": CHOICE,
          "endless": ENDLESS, "silent": SILENT}
PLACES = 30


def both(guard_tree, r):
    return t.mcdc(guard_tree, r) + t.edge_coverage(guard_tree, r)


OBJECTIVES = (t.mcdc, t.edge_coverage, both)


def fire(*names):
    return [t.Fire((n,)) for n in names]


def replays(m, seqs):
    """The record of the replays of the sequences, by replay alone, not by what the driver explored."""
    return t.union(t.record_of(t.replay(m, s)) for s in seqs)


def one_step_greedy(m, objective, budget):
    """A driver that writes one sequence and looks one step ahead, going on without an increase."""
    steps, r = [], t.start(m)
    while len(steps) < budget and t.candidates(m, r):
        c = max(t.candidates(m, r), key=lambda c: objective(m.guard_tree, t.apply(m, r, c)))
        steps.append(c)
        r = t.apply(m, r, c)
    return steps


def replayable(m, steps):
    r = t.start(m)
    for c in steps:
        if c not in t.candidates(m, r):
            return False
        r = t.apply(m, r, c)
    return True


class McdcTest(unittest.TestCase):
    def test_each_leaf_of_a_conjunction_shown_to_decide_alone(self):
        self.assertEqual(mcdc_of(And((Leaf(0), Leaf(1))), (True, True), (True, False), (False, True)), 2)

    def test_a_disjunction_and_a_negation(self):
        self.assertEqual(mcdc_of(Or((Leaf(0), Leaf(1))), (False, False), (True, False)), 1)
        self.assertEqual(mcdc_of(Not(Leaf(0)), (True,), (False,)), 1)

    def test_every_operator_on_booleans_splits_the_guard(self):
        self.assertEqual(mcdc_of(Op(XOR, (Leaf(0), Leaf(1))), (True, True), (True, False), (False, True)), 2)
        self.assertEqual(mcdc_of(Op(IMPLIES, (Leaf(0), Leaf(1))), (True, False), (False, False), (True, True)), 2)
        self.assertEqual(mcdc_of(Op(IF_ELSE, (Leaf(0), Leaf(1), Leaf(2))),
                                 (True, True, False), (False, True, False), (True, False, False), (False, True, True)), 3)

    def test_counterexample_an_operator_on_booleans_taken_as_one_leaf_shows_one_leaf_for_both_operands(self):
        # The evaluations of a != b at (a, b) = (T, T), (T, F), (F, T), with a != b as one leaf.
        self.assertEqual(mcdc_of(Leaf(0), (False,), (True,), (True,)), 1)

    def test_counterexample_two_evaluations_differing_in_two_leaves_show_neither(self):
        self.assertEqual(mcdc_of(And((Leaf(0), Leaf(1))), (True, True), (False, False)), 0)

    def test_counterexample_a_leaf_masked_by_the_other_does_not_decide(self):
        self.assertEqual(mcdc_of(And((Leaf(0), Leaf(1))), (False, True), (False, False)), 0)

    def test_the_coin_box_reaches_every_coverable_pair(self):
        # coin's x > 0 is never false, as the inputs are 1 and 2: its leaf 0 cannot be shown to decide.
        new, _ = t.generate(coin_box, t.mcdc, 4, PLACES)
        self.assertEqual(t.mcdc(coin_box.guard_tree, replays(coin_box, new)), 3)


def defects(m, objective, max_steps, given, new):
    """The conditions of DRIVER_ja.md#生成する列 the new sequences break, the places all explored."""
    out = []
    value = lambda seqs: objective(m.guard_tree, replays(m, list(given) + seqs))
    if not all(s and replayable(m, s) for s in new):
        out.append("replayable")
    if sum(map(len, new)) > max_steps:
        out.append("max steps")
    if any(value(new[:i] + new[i + 1:]) >= value(new) for i in range(len(new))):
        out.append("needed")
    x = t.explore(m, 1000)
    for item in t.items(m):
        add = t.shortest_addition(m, x, replays(m, list(given) + new), item)
        if add and value(new + add) > value(new) and sum(map(len, new + add)) <= max_steps:
            out.append(("left", item))
    return out


FINITE = {n: m for n, m in MODELS.items() if n != "endless"}


class GenerateTest(unittest.TestCase):
    def test_the_sequences_meet_the_conditions(self):
        for name, m in FINITE.items():
            for objective in OBJECTIVES:
                for n in range(8):
                    with self.subTest(model=name, objective=objective.__name__, max_steps=n):
                        new, _ = t.generate(m, objective, n, 1000)
                        self.assertEqual(defects(m, objective, n, [], new), [])

    def test_counterexamples_each_condition_is_broken_by_a_bad_driver(self):
        self.assertIn("replayable", defects(BRANCH, t.edge_coverage, 9, [], [fire("l", "y")]))
        self.assertIn("max steps", defects(BRANCH, t.edge_coverage, 1, [], [fire("l", "x")]))
        self.assertIn("needed", defects(BRANCH, t.edge_coverage, 9, [], [fire("l", "x"), fire("l")]))
        self.assertIn(("left", ("r", None)), defects(BRANCH, t.edge_coverage, 9, [], [fire("l", "x")]))
        self.assertIn(("left", ("l", None)), defects(BRANCH, t.edge_coverage, 9, [], []))

    def test_branches_with_no_way_back_are_covered_by_two_sequences(self):
        new, _ = t.generate(BRANCH, t.edge_coverage, 4, PLACES)
        self.assertEqual(sorted(new, key=str), [fire("l", "x"), fire("r", "y")])

    def test_counterexample_one_sequence_chosen_a_step_ahead_misses_a_branch_and_a_far_guard(self):
        for m, most in ((BRANCH, 4), (AWAY, 3)):
            new, _ = t.generate(m, t.edge_coverage, 5, PLACES)
            self.assertEqual(t.edge_coverage(m.guard_tree, replays(m, new)), most)
            greedy = one_step_greedy(m, t.edge_coverage, 5)
            self.assertLess(t.edge_coverage(m.guard_tree, replays(m, [greedy])), most)

    def test_the_driver_stops_with_steps_left_when_nothing_raises_the_value(self):
        new, _ = t.generate(BRANCH, t.edge_coverage, 1000, PLACES)
        self.assertEqual(sum(map(len, new)), 4)

    def test_the_same_input_gives_the_same_output(self):
        for name, m in MODELS.items():
            with self.subTest(name):
                self.assertEqual(t.generate(m, both, 8, PLACES), t.generate(m, both, 8, PLACES))

    def test_at_most_max_places_are_explored(self):
        for n in range(5):
            self.assertEqual(len(t.explore(ENDLESS, n).steps), n)


class GivenTest(unittest.TestCase):
    def test_the_new_sequences_raise_the_value_of_the_given_ones(self):
        given = [fire("l", "x")]
        new, _ = t.generate(BRANCH, t.edge_coverage, 9, PLACES, given=given)
        self.assertEqual(new, [fire("r", "y")])
        self.assertEqual(defects(BRANCH, t.edge_coverage, 9, given, new), [])

    def test_the_places_the_given_sequences_pass_do_not_count(self):
        given = [fire("inc", "inc", "inc")]
        self.assertEqual(t.generate(FAR, t.edge_coverage, 9, 0)[0], [])
        self.assertEqual(t.generate(FAR, t.edge_coverage, 9, 1, given=given)[0], [fire("inc", "inc", "inc", "go")])

    def test_every_line_no_replay_takes_is_reported_with_its_first_such_step(self):
        with self.assertRaises(t.NotReplayable) as e:
            t.generate(BRANCH, t.edge_coverage, 9, PLACES, given=[fire("l", "y", "y"), fire("r"), fire("x")])
        self.assertEqual(e.exception.args[0], [(1, 2), (3, 1)])


class ReportTest(unittest.TestCase):
    def status(self, m, objective, max_steps, max_places, **kw):
        return dict(t.generate(m, objective, max_steps, max_places, **kw)[1])

    def test_each_item_has_a_status(self):
        for name, m in MODELS.items():
            with self.subTest(name):
                self.assertEqual(list(self.status(m, both, 5, PLACES)), t.items(m))

    def test_an_edge_some_matching_run_does_not_take_may_be_covered(self):
        got = self.status(CHOICE, t.edge_coverage, 9, PLACES)
        self.assertEqual(got, {("a1", None): "MAY_BE_COVERED", ("a2", None): "COVERED", ("b", None): "COVERED"})

    def test_steps_that_run_out_leave_an_item_by_the_limit(self):
        self.assertEqual(self.status(FAR, t.edge_coverage, 3, PLACES)[("go", None)], "LEFT_BY_MAX_STEPS")

    def test_an_item_the_objective_does_not_count_is_left_by_it(self):
        self.assertEqual(self.status(FAR, t.edge_coverage, 9, PLACES)[("go", 0)], "LEFT_BY_OBJECTIVE")

    def test_an_unreachable_item_is_told_from_an_unknown_one(self):
        self.assertEqual(self.status(coin_box, both, 9, PLACES)[("e_coin", 0)], "UNREACHABLE")
        self.assertEqual(self.status(ENDLESS, both, 9, PLACES)[("bad", None)], "UNKNOWN")
        self.assertEqual(self.status(FAR, both, 9, 2)[("go", None)], "UNKNOWN")

    def test_without_a_sequence_nothing_is_covered(self):
        self.assertEqual(self.status(SILENT, t.edge_coverage, 0, PLACES), {("t", None): "LEFT_BY_MAX_STEPS"})
        self.assertEqual(self.status(SILENT, t.edge_coverage, 0, 0), {("t", None): "UNKNOWN"})
        self.assertEqual(len(t.generate(SILENT, t.edge_coverage, 1, PLACES)[0]), 1)

    def test_what_every_run_records_is_the_meet_over_the_runs(self):
        # The runs written out by a search with a bound on the internal events between two steps.
        def runs(m, steps, s, i, taus, rec):
            ahead = next((c.event for c in steps[i:] if c != t.OBSERVE), None)
            ev = lambda want: t.Record(frozenset((e, tuple(m.leaves(e, s, b))) for e, b in t.bound_out(m, s) if want(b)))
            rec |= ev(lambda b: t.internal(b) or b == ahead)
            if i == len(steps):
                yield rec
            elif steps[i] == t.OBSERVE:
                yield from runs(m, steps, s, i + 1, taus, rec | ev(lambda b: True))
            for e, b in t.bound_out(m, s):
                fires = i < len(steps) and steps[i] != t.OBSERVE and b == steps[i].event
                if m.guard(e, s, b) and (fires or t.internal(b) and taus < 3):
                    passed = rec | t.Record(taken=frozenset([e]))
                    if b == TICK:
                        yield passed
                    for s2 in ([] if b == TICK else m.trans(e, s, b)):
                        yield from runs(m, steps, s2, i + fires, 0 if fires else taus + 1, passed)

        for name, m in MODELS.items():
            for steps in t.generate(m, both, 6, PLACES)[0]:
                with self.subTest(model=name, steps=steps):
                    got = [r for s in m.init() for r in runs(m, steps, s, 0, 0, t.Record())]
                    self.assertEqual(t.certain(m, steps), t.Record(frozenset.intersection(*(r.evaluations for r in got)),
                                                                   frozenset.intersection(*(r.taken for r in got))))


if __name__ == "__main__":
    unittest.main()
