"""The test generation driver and its objective functions, with counterexamples."""
import unittest
import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import testgen as t
from examples import coin_box, shop, receipts
from model import Model, And, Or, Not, Op, Leaf, TICK


# The values of other operators on booleans from those of their operands: a != b, implies a b, and a if c else b.
XOR = lambda bs: bs[0] != bs[1]
IMPLIES = lambda bs: not bs[0] or bs[1]
IF_ELSE = lambda bs: bs[1] if bs[0] else bs[2]


def tree_model(tree):
    """A model whose one edge e has the guard tree tree; mcdc reads only guard_tree."""
    return Model(init=lambda: [], state_id=lambda s: s, edges=[], name=None, pattern=None, inputs={}, guard=None, leaves=None,
                 guard_tree=lambda e: tree, trans=None)


def mcdc_of(tree, *leaf_values):
    return t.mcdc(tree_model(tree), t.Replay(frozenset(), {("e", v) for v in leaf_values}, set(), False))


def first_candidate(m, budget):
    """A selector that ignores the objective: it takes the first candidate each time."""
    steps, r = [], t.start(m)
    while len(steps) < budget and t.candidates(m, r):
        c = t.candidates(m, r)[0]
        steps.append(c)
        r = t.apply(m, r, c)
    return steps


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
        r = t.replay(coin_box, t.generate(coin_box, t.mcdc, 4))
        self.assertEqual(t.mcdc(coin_box, r), 3)


class GenerateTest(unittest.TestCase):
    def test_the_budget_is_respected(self):
        for m in (coin_box, shop, receipts):
            for n in range(6):
                with self.subTest(budget=n):
                    self.assertLessEqual(len(t.generate(m, t.mcdc, n)), n)

    def test_no_step_follows_tick(self):
        steps = t.generate(coin_box, t.edge_coverage, 8)
        self.assertEqual(steps[-1], t.Fire(TICK))
        self.assertEqual(steps.count(t.Fire(TICK)), 1)

    def test_each_fired_event_is_one_the_model_may_take_there(self):
        for m in (coin_box, shop, receipts):
            steps, r = t.generate(m, t.mcdc, 6), t.start(m)
            for st in steps:
                self.assertIn(st, t.candidates(m, r))
                r = t.apply(m, r, st)

    def test_edge_coverage_covers_every_edge_of_the_coin_box(self):
        r = t.replay(coin_box, t.generate(coin_box, t.edge_coverage, 4))
        self.assertEqual(t.edge_coverage(coin_box, r), 4)

    def test_counterexample_a_selector_that_ignores_the_objective_covers_less(self):
        for objective, greedy, ignoring in ((t.mcdc, 3, 2), (t.edge_coverage, 4, 2)):
            with self.subTest(objective=objective.__name__):
                self.assertEqual(objective(coin_box, t.replay(coin_box, t.generate(coin_box, objective, 4))), greedy)
                self.assertEqual(objective(coin_box, t.replay(coin_box, first_candidate(coin_box, 4))), ignoring)

    def test_counterexample_a_driver_that_stops_without_an_increase_stops_at_the_first_step(self):
        # No single first step shows a leaf to decide: MC/DC needs two evaluations of one edge.
        r = t.start(coin_box)
        gains = [t.mcdc(coin_box, t.apply(coin_box, r, c)) for c in t.candidates(coin_box, r)]
        self.assertEqual(max(gains), 0)


if __name__ == "__main__":
    unittest.main()
