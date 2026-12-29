"""The test generation driver and its objective functions, with counterexamples."""
import unittest
from functools import lru_cache, reduce, total_ordering
from itertools import count
from operator import and_
import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import testgen as t
from examples import coin_box, shop, receipts
from model import And, Implies, Leaf, Model, Not, Op, Or, TAU, TICK


# The values of other operators on booleans from those of their operands: a != b, and a if c else b.
XOR = lambda bs: bs[0] != bs[1]
IF_ELSE = lambda bs: bs[1] if bs[0] else bs[2]


def mcdc_of(tree, *leaf_values):
    return t.mcdc(lambda e: tree, t.Record(frozenset(("e", v) for v in leaf_values)))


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
# Two ends far from the start, and values to widen the search with near it.
ENDS = model(("S0", 0), {**{f"add{k}": ("S0", "S0", (f"add{k}",), TRUE, lambda n, k=k: (n + k) % 12) for k in (1, 2, 3)},
                         **{f"go{i}": (f"S{i}", f"S{i + 1}", ("go",), TRUE, SAME) for i in range(4)},
                         "left": ("S4", "L", ("left",), TRUE, SAME), "right": ("S4", "R", ("right",), TRUE, SAME)})
# One event with two edges: a run takes one of them.
CHOICE = model(("S", 0), {"a1": ("S", "A", ("a",), TRUE, SAME), "a2": ("S", "B", ("a",), TRUE, SAME), "b": ("B", "B", ("b",), TRUE, SAME)})
# n grows for ever, and never is below 0.
ENDLESS = model(("S", 0), {"inc": ("S", "S", ("inc",), TRUE, lambda n: n + 1), "bad": ("S", "T", ("bad",), lambda n: [n < 0], SAME)})
# An internal edge out of the initial state.
SILENT = model(("S", 0), {"t": ("S", "T", TAU, TRUE, SAME)})
MODELS = {"coin_box": coin_box, "shop": shop, "receipts": receipts, "branch": BRANCH, "far": FAR, "away": AWAY, "choice": CHOICE,
          "endless": ENDLESS, "silent": SILENT}
PLACES = 30


ITEMS = 100


def edges(guard_tree, certain, possible):
    """An objective of one number."""
    return t.edge_coverage(guard_tree, possible)


def mcdc(guard_tree, certain, possible):
    return t.mcdc(guard_tree, possible)


@total_ordering
class Grade:
    """A score that is no number: the driver may only compare it."""

    def __init__(self, rank):
        self.rank = rank

    def __eq__(self, other):
        return self.rank == other.rank

    def __lt__(self, other):
        return self.rank < other.rank


def graded(guard_tree, certain, possible):
    """An objective of the guard MC/DC and the edge coverage alone, by a score that is no number."""
    return Grade(t.objective(guard_tree, certain, possible)[:2])


OBJECTIVES = (edges, mcdc, t.objective, graded)


def fire(*names):
    return [t.Fire((n,)) for n in names]


def seen(*names):
    """The events fired, with an observation at every place."""
    return t.observed(fire(*names))


def fires(seqs):
    return sum(c != t.OBSERVE for s in seqs for c in s)


def replays(m, seqs):
    """The record of the replays of the sequences, by replay alone, not by what the driver explored."""
    return t.union(t.record_of(t.replay(m, s)) for s in seqs)


@lru_cache(None)
def walker(name, places=1000):
    m = MODELS[name]
    return t.Walker(m, t.explore(m, places))


def telling(name, places=1000):
    return walker(name, places).tell


def told(m, seqs):
    """(the pairs the sequences tell for certain, those they may tell), the places all explored."""
    w = walker(next(n for n, m2 in MODELS.items() if m2 is m))
    both = [w.records([c for c in s if c != t.OBSERVE]) for s in seqs]
    return tuple(t.Record(told=frozenset().union(*(b[i].told for b in both))) for i in (0, 1))


def one_step_greedy(m, objective, budget):
    """A driver that writes one sequence and looks one step ahead, going on without an increase."""
    steps, r = [], t.start(m)
    while len(steps) < budget and t.candidates(m, r):
        c = max(t.candidates(m, r), key=lambda c: objective(m.guard_tree, t.Record(), t.record_of(t.apply(m, r, c))))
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
        self.assertEqual(mcdc_of(Implies(Leaf(0), Leaf(1)), (True, False), (False, False), (True, True)), 2)
        self.assertEqual(mcdc_of(Op(IF_ELSE, (Leaf(0), Leaf(1), Leaf(2))),
                                 (True, True, False), (False, True, False), (True, False, False), (False, True, True)), 3)

    def test_counterexample_an_operator_on_booleans_taken_as_one_leaf_shows_one_leaf_for_both_operands(self):
        # The evaluations of a != b at (a, b) = (T, T), (T, F), (F, T), with a != b as one leaf.
        self.assertEqual(mcdc_of(Leaf(0), (False,), (True,), (True,)), 1)

    def test_counterexample_two_evaluations_differing_in_two_leaves_show_neither(self):
        self.assertEqual(mcdc_of(And((Leaf(0), Leaf(1))), (True, True), (False, False)), 0)

    def test_counterexample_a_leaf_masked_by_the_other_does_not_decide(self):
        self.assertEqual(mcdc_of(And((Leaf(0), Leaf(1))), (False, True), (False, False)), 0)

    def test_a_leaf_not_known_in_one_of_two_evaluations_is_not_compared(self):
        both = And((Leaf(0), Leaf(1)))
        # k in d and d[k] == 1: where k is not in d, python does not evaluate the second leaf.
        self.assertEqual(mcdc_of(both, (True, True), (False, None)), 1)
        self.assertEqual(mcdc_of(both, (True, True), (False, None), (True, False)), 2)
        self.assertEqual(mcdc_of(And((Leaf(0), Leaf(1), Leaf(2))), (True, True, True), (True, False, None), (False, None, None)), 2)

    def test_counterexample_two_evaluations_that_differ_in_two_known_leaves_show_neither_whatever_is_not_known(self):
        self.assertEqual(mcdc_of(And((Leaf(0), Leaf(1), Leaf(2))), (True, True, True), (False, False, None)), 0)

    def test_the_coin_box_reaches_every_coverable_pair(self):
        # coin's x > 0 is never false, as the inputs are 1 and 2: its leaf 0 cannot be shown to decide.
        new, _ = t.generate(coin_box, mcdc, 4, PLACES, ITEMS)
        self.assertEqual(t.mcdc(coin_box.guard_tree, replays(coin_box, new)), 3)


def score(m, objective, seqs):
    sure, maybe = told(m, seqs)
    return objective(m.guard_tree, t.union(t.certain(m, s) for s in seqs) | sure, replays(m, seqs) | maybe)


def trials(m):
    """The observation alone, and for each place and each event it may fire a shortest sequence that ends with it, all
    observed at every place; the places all explored."""
    first = t.start(m).states
    out, found, queue = [()], {first}, [(first, ())]
    for place, steps in queue:
        r = t.Replay(place, set(), set(), set(), set(), set(), False)
        for c in t.fires(m, r):
            out.append(steps + (c,))
            after = t.apply(m, r, c)
            if not after.ended and after.states not in found:
                found.add(after.states)
                queue.append((after.states, steps + (c,)))
    return [t.observed(s) for s in out]


def defects(m, objective, max_events, given, new):
    """The conditions of DRIVER_ja.md#生成する列 the new sequences break, the places all explored."""
    out = []
    value = lambda seqs: score(m, objective, list(given) + seqs)
    if not all(s and replayable(m, s) for s in new):
        return ["replayable"]
    if any(s != t.observed([c for c in s if c != t.OBSERVE]) for s in new):
        out.append("observed")
    if fires(new) > max_events:
        out.append("max events")
    if any(value(new[:i] + new[i + 1:]) >= value(new) for i in range(len(new))):
        out.append("needed")
    if any(fires(new + [s]) <= max_events and value(new + [s]) > value(new) for s in trials(m)):
        out.append("left")
    return out


FINITE = {n: m for n, m in MODELS.items() if n not in ("endless", "receipts")}


class GenerateTest(unittest.TestCase):
    def test_the_sequences_meet_the_conditions(self):
        for name, m in FINITE.items():
            for objective in OBJECTIVES:
                for n in range(7):
                    with self.subTest(model=name, objective=objective.__name__, max_events=n):
                        new, _ = t.generate(m, objective, n, 1000, ITEMS)
                        self.assertEqual(defects(m, objective, n, [], new), [])

    def test_counterexamples_each_condition_is_broken_by_a_bad_driver(self):
        self.assertIn("replayable", defects(BRANCH, edges, 9, [], [seen("l", "y")]))
        self.assertIn("max events", defects(BRANCH, edges, 1, [], [seen("l", "x")]))
        self.assertIn("needed", defects(BRANCH, edges, 9, [], [seen("l", "x"), seen("l")]))
        self.assertIn("left", defects(BRANCH, edges, 9, [], [seen("l", "x")]))
        self.assertIn("left", defects(BRANCH, edges, 9, [], []))
        self.assertIn("observed", defects(BRANCH, edges, 9, [], [fire("l", "x")]))

    def test_branches_with_no_way_back_are_covered_by_two_sequences(self):
        new, _ = t.generate(BRANCH, edges, 5, PLACES, ITEMS)
        self.assertEqual(sorted(new, key=str), [seen("l", "x"), seen("r", "y")])

    def test_counterexample_the_sequences_need_not_be_the_best_of_all_that_fit_the_limit(self):
        # Four events would cover the four edges; the driver looks but a few events ahead, and meets the conditions with less.
        new, _ = t.generate(BRANCH, edges, 4, PLACES, ITEMS)
        self.assertLess(t.edge_coverage(BRANCH.guard_tree, replays(BRANCH, new)), 4)
        self.assertEqual(defects(BRANCH, edges, 4, [], new), [])

    def test_counterexample_one_sequence_chosen_a_step_ahead_misses_a_branch_and_a_far_guard(self):
        for m, most in ((BRANCH, 4), (AWAY, 3)):
            new, _ = t.generate(m, edges, 5, PLACES, ITEMS)
            self.assertEqual(t.edge_coverage(m.guard_tree, replays(m, new)), most)
            greedy = one_step_greedy(m, edges, 5)
            self.assertLess(t.edge_coverage(m.guard_tree, replays(m, [greedy])), most)

    def test_the_driver_stops_with_steps_left_when_nothing_raises_the_score(self):
        new, _ = t.generate(BRANCH, edges, 1000, PLACES, ITEMS)
        self.assertEqual(fires(new), 4)

    def test_a_score_that_counts_the_points_goes_on_while_the_search_widens(self):
        # The edges of the endless model are covered by one step; n is new at every step.
        self.assertEqual(fires(t.generate(ENDLESS, edges, 6, PLACES, ITEMS)[0]), 1)
        self.assertEqual(fires(t.generate(ENDLESS, t.objective, 6, PLACES, ITEMS)[0]), 6)

    def test_what_is_certain_comes_before_any_number_of_what_may_be(self):
        # After coin.1 and coin.2 the box may have refunded: more may be covered, but less for certain, than by coin.2.
        coins = lambda *vs: score(coin_box, t.objective, [t.observed([t.Fire(("coin", v)) for v in vs])])
        self.assertLess(coins(2)[1], coins(1, 2)[1])
        self.assertGreater(coins(2), coins(1, 2))

    def test_an_observation_takes_nothing_of_the_limit(self):
        self.assertEqual(t.generate(SILENT, edges, 0, PLACES, ITEMS)[0], [[t.OBSERVE]])

    def test_the_same_input_gives_the_same_output(self):
        for name, m in MODELS.items():
            with self.subTest(name):
                self.assertEqual(t.generate(m, t.objective, 6, PLACES, ITEMS), t.generate(m, t.objective, 6, PLACES, ITEMS))

    def test_a_graph_of_hundreds_of_edges_is_covered(self):
        # A path of 200 states with a branch of no way back at every tenth: 20 branches, each a sequence of its own.
        n = 200
        graph = {f"e{i}": (f"S{i}", f"S{i + 1}", (f"e{i % 7}",), TRUE, SAME) for i in range(n)}
        graph |= {f"b{i}": (f"S{i}", f"B{i}", ("branch",), TRUE, SAME) for i in range(0, n, 10)}
        m = model(("S0", 0), graph)
        new, (report, _) = t.generate(m, edges, 10 ** 5, 1000, 10 ** 6)
        self.assertEqual({s for i, s in report if not isinstance(i, t.Pair)}, {"COVERED"})
        self.assertEqual((len(new), fires(new)), (21, n + sum(i + 1 for i in range(0, n, 10))))

    def test_at_most_max_places_are_explored(self):
        for n in range(5):
            self.assertEqual(len(t.explore(ENDLESS, n).steps), n)


class LibraryTest(unittest.TestCase):
    def test_a_larger_record_lowers_no_score_and_uncovers_no_item(self):
        for name, m in FINITE.items():
            seqs = trials(m)
            for i in range(len(seqs)):
                with self.subTest(model=name, i=i):
                    self.assertLessEqual(score(m, t.objective, seqs[:i]), score(m, t.objective, seqs[:i + 1]))
                    smaller, larger = (replays(m, q) | told(m, q)[1] for q in (seqs[:i], seqs[:i + 1]))
                    for item in t.items(m.edges, m.guard_tree, larger):
                        self.assertLessEqual(t.covers(m.guard_tree, smaller, item), t.covers(m.guard_tree, larger, item))


# Two places of one behaviour, as the graph alone tells them apart: x for ever.
TWINS = model(("S", 0), {"a": ("S", "A", ("a",), TRUE, SAME), "b": ("S", "B", ("b",), TRUE, SAME),
                         "xa": ("A", "A", ("x",), TRUE, SAME), "xb": ("B", "B", ("x",), TRUE, SAME)})
MODELS["twins"] = TWINS
trace = lambda *names: tuple((n,) for n in names)


def place_after(w, steps):
    place = w.x.first
    for c in steps:
        place = w.out[place][c][0]
    return place


class WalkerTest(unittest.TestCase):
    def test_what_the_fires_add_makes_the_records_of_the_whole_sequence(self):
        for name in FINITE:
            m, w, seqs = MODELS[name], walker(name), [()]
            for steps in seqs:
                place = place_after(w, steps)
                if len(steps) < 4 and place is not None:
                    seqs += [steps + (c,) for c, _, _ in w.x.steps[place]]
                sure, maybe = w.records(steps)
                with self.subTest(model=name, steps=steps):
                    self.assertEqual(sure - t.Record(told=sure.told), t.certain(m, t.observed(steps)))
                    self.assertEqual(maybe - t.Record(told=maybe.told), t.record_of(t.replay(m, t.observed(steps))))


class TellTest(unittest.TestCase):
    def test_a_wrong_place_is_told_by_what_the_sequence_goes_on_with(self):
        # After one inc the implementation goes on as after two: go comes one inc too early.
        pair = t.Pair(trace("inc"), trace("inc", "inc"))
        for steps, want in ((["inc"], False), (["inc", "inc"], True), (["inc", "inc", "inc"], True)):
            with self.subTest(steps=steps):
                self.assertEqual([pair in r.told for r in told(FAR, [seen(*steps)])], [want, want])

    def test_places_of_one_behaviour_and_places_that_refine_the_right_one_are_never_told(self):
        self.assertNotEqual(t.replay(TWINS, seen("a")).states, t.replay(TWINS, seen("b")).states)
        every = telling("twins").every()
        self.assertFalse({(trace("a"), trace("b")), (trace("b"), trace("a"))} & every)
        self.assertIn((trace("a"), ()), every)
        # After a the spec stops or goes on with b, as it chooses; an implementation that always goes on is right.
        self.assertNotIn((trace("a"), trace("a", "b")), telling("choice").every())

    def test_a_pair_told_only_if_the_implementation_chooses_so_is_not_certain(self):
        # After a, b the spec takes b; as after a, the implementation may refuse it, or may not.
        sure, maybe = told(CHOICE, [seen("a", "b")])
        pair = t.Pair(trace("a", "b"), trace("a"))
        self.assertEqual((pair in sure.told, pair in maybe.told), (False, True))

    def test_what_any_sequence_may_tell_is_what_the_places_explored_can_tell(self):
        for name in ("branch", "far", "away", "choice", "silent", "twins", "coin_box"):
            w, seqs, found = walker(name), [()], set()
            for steps in seqs:
                sure, maybe = w.records(steps)
                self.assertLessEqual(sure.told, maybe.told)
                found |= maybe.told
                place = place_after(w, steps)
                if len(steps) < 5 and place is not None:
                    seqs += [steps + (c,) for c, _, _ in w.x.steps[place]]
            with self.subTest(name):
                self.assertEqual(found, w.tell.every())

    def test_the_standard_objective_goes_on_until_every_pair_is_told(self):
        new, (report, _) = t.generate(FAR, t.objective, 20, PLACES, ITEMS)
        self.assertEqual({s for i, s in report if isinstance(i, t.Pair)}, {"COVERED"})
        # An objective of the graph alone leaves some.
        _, (report, _) = t.generate(FAR, edges, 20, PLACES, ITEMS)
        self.assertIn("LEFT", {s for i, s in report if isinstance(i, t.Pair)})


class GivenTest(unittest.TestCase):
    def test_a_far_edge_the_search_leaves_is_taken_when_the_coverage_is_planned_first(self):
        most, every = 15, len(ENDS.edges)
        alone, _ = t.generate(ENDS, t.objective, most, 1000, ITEMS)
        first, _ = t.generate(ENDS, graded, most, 1000, ITEMS)
        then, _ = t.generate(ENDS, t.objective, most - fires(first), 1000, ITEMS, first)
        covered = {name: t.edge_coverage(ENDS.guard_tree, replays(ENDS, seqs)) for name, seqs in (("alone", alone), ("both", first + then))}
        self.assertEqual(covered, {"alone": every - 1, "both": every})

    def test_the_new_sequences_raise_the_value_of_the_given_ones(self):
        given = [fire("l", "x")]
        new, _ = t.generate(BRANCH, edges, 9, PLACES, ITEMS, given=given)
        self.assertEqual(new, [seen("r", "y")])
        self.assertEqual(defects(BRANCH, edges, 9, given, new), [])

    def test_the_places_the_given_sequences_pass_do_not_count(self):
        given = [fire("inc", "inc", "inc")]
        self.assertEqual(t.generate(FAR, edges, 9, 0, ITEMS)[0], [])
        self.assertEqual(t.generate(FAR, edges, 9, 1, ITEMS, given=given)[0], [seen("inc", "inc", "inc", "go")])

    def test_every_line_no_replay_takes_is_reported_with_its_first_such_step(self):
        with self.assertRaises(t.NotReplayable) as e:
            t.generate(BRANCH, edges, 9, PLACES, ITEMS, given=[fire("l", "y", "y"), fire("r"), fire("x")])
        self.assertEqual(e.exception.args[0], [(1, 2), (3, 1)])


class ReportTest(unittest.TestCase):
    def status(self, m, objective, max_events, max_places, max_items=ITEMS, **kw):
        return dict(t.generate(m, objective, max_events, max_places, max_items, **kw)[1][0])

    def test_each_item_has_a_status(self):
        for name, m in MODELS.items():
            with self.subTest(name):
                every = t.Record(told=telling(name, PLACES).every(), met=t.explore(m, PLACES).record().met)
                self.assertEqual(list(self.status(m, t.objective, 3, PLACES, 10 ** 6)), list(t.items(m.edges, m.guard_tree, every)))

    def test_an_edge_some_matching_run_does_not_take_may_be_covered(self):
        got = self.status(CHOICE, edges, 9, PLACES)
        self.assertEqual({i: s for i, s in got.items() if not isinstance(i, t.Pair)}, {("a1", None): "MAY_BE_COVERED", ("a2", None): "COVERED", ("b", None): "COVERED"})

    def test_an_item_the_sequences_leave_out_is_left_whether_by_the_limit_or_by_the_objective(self):
        self.assertEqual(self.status(FAR, edges, 3, PLACES)[("go", None)], "LEFT")
        left_alone = lambda guard_tree, certain, possible: any(e == "l" for e, _, _ in possible.taken)
        self.assertEqual(self.status(BRANCH, left_alone, 9, PLACES)[("r", None)], "LEFT")

    def test_an_unreachable_item_is_told_from_an_unknown_one(self):
        self.assertEqual(self.status(coin_box, t.objective, 9, PLACES)[("e_coin", 0)], "UNREACHABLE")
        self.assertEqual(self.status(ENDLESS, t.objective, 9, PLACES)[("bad", None)], "UNKNOWN")
        self.assertEqual(self.status(FAR, t.objective, 9, 2)[("go", None)], "UNKNOWN")

    def test_without_a_sequence_nothing_is_covered(self):
        unmoved = lambda g, certain, possible: 0
        self.assertEqual(self.status(SILENT, unmoved, 0, PLACES), {("t", None): "LEFT"})
        self.assertEqual(self.status(SILENT, unmoved, 0, 0), {("t", None): "UNKNOWN"})

    def test_items_without_an_end_are_reported_up_to_the_limit(self):
        # The items: the values of n at which inc is fired. The driver knows nothing of them but whether they are covered.
        its = t.Items(lambda edges, guard_tree, explored: count(), lambda guard_tree, r, n: ("inc", ("S", n), ("inc",)) in r.points)
        new, (report, more) = t.generate(ENDLESS, lambda g, certain, possible: len(certain.points), 3, 5, 7, its=its)
        self.assertTrue(more)
        self.assertEqual([n for n, _ in report], list(range(7)))
        self.assertEqual([s for _, s in report][:2] + [report[4][1], report[6][1]], ["COVERED", "COVERED", "LEFT", "UNKNOWN"])

    def test_an_objective_and_items_of_another_kind_the_states_visited(self):
        # The state T has no edge out: no guard evaluated tells that a run came to it.
        state_ids = lambda r: {s[0] for s in r.visited}
        its = t.Items(lambda edges, guard_tree, explored: "STU", lambda guard_tree, r, i: i in state_ids(r))
        new, (report, _) = t.generate(FAR, lambda g, certain, possible: len(state_ids(certain)), 9, PLACES, ITEMS, its=its)
        self.assertEqual(new, [seen("inc", "inc", "inc", "go")])
        self.assertEqual(report, [("S", "COVERED"), ("T", "COVERED"), ("U", "UNREACHABLE")])

    def test_the_report_tells_whether_items_are_left_out(self):
        n = len(list(t.items(coin_box.edges, coin_box.guard_tree, t.Record(told=telling("coin_box").every()))))
        self.assertEqual([t.generate(coin_box, edges, 2, PLACES, k)[1][1] for k in (n - 1, n)], [True, False])

    def test_what_every_run_records_is_the_meet_over_the_runs(self):
        # The runs written out by a search with a bound on the internal events between two steps.
        def runs(m, steps, s, i, taus, rec):
            ahead = next((c.event for c in steps[i:] if c != t.OBSERVE), None)
            ev = lambda want: t.Record(frozenset((e, tuple(m.leaves(e, s, b))) for e, b in t.bound_out(m, s) if want(b)),
                                       frozenset((e, s, b) for e, b in t.bound_out(m, s) if want(b)), visited=frozenset([s]))
            rec |= ev(lambda b: t.internal(b) or b == ahead)
            if i == len(steps):
                yield rec
            elif steps[i] == t.OBSERVE:
                yield from runs(m, steps, s, i + 1, taus, rec | ev(lambda b: True))
            for e, b in t.bound_out(m, s):
                fires = i < len(steps) and steps[i] != t.OBSERVE and b == steps[i].event
                if m.guard(e, s, b) and (fires or t.internal(b) and taus < 3):
                    passed = rec | t.Record(taken=frozenset([(e, s, b)]))
                    if b == TICK:
                        yield passed
                    for s2 in ([] if b == TICK else m.trans(e, s, b)):
                        yield from runs(m, steps, s2, i + fires, 0 if fires else taus + 1, passed | t.Record(met=frozenset(t.meetings(m, e, s, [s2]))))

        for name, m in MODELS.items():
            for steps in t.generate(m, t.objective, 6, PLACES, ITEMS)[0]:
                with self.subTest(model=name, steps=steps):
                    got = [r for s in m.init() for r in runs(m, steps, s, 0, 0, t.Record())]
                    self.assertEqual(t.certain(m, steps), reduce(and_, got))


if __name__ == "__main__":
    unittest.main()
