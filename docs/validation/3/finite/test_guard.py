import unittest
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TAU, TICK
from examples import coin_box as m, shop
from guard import consistent, denotes_guard_tree, numbered, sound
from dataclasses import replace
from model import And, Not, Op, Leaf


class TestGuard(unittest.TestCase):
    def test_guard(self):

        for n in range(5):
            for x in (-1, 0, 1, 2, 3):
                assert consistent(m, "e_coin", ("Idle", n), ("coin", x))
            assert consistent(m, "e_vend", ("Idle", n), ("vend",))
            assert consistent(m, "e_refund", ("Idle", n), TAU)
            assert consistent(m, "e_end", ("Done", n), TICK)
        # The composition: a synchronised edge's guard is both sides' guards, its leaves both sides' leaves.
        for src, e, _ in shop.edges:
            for n in range(5):
                s = ((src[0], n), (src[1],))
                for b in ([("coin", 3), ("coin", 1)] if shop.pattern(e)[0:1] == ("coin",) else [shop.pattern(e)]):
                    assert consistent(shop, e, s, b)


    def test_a_node_gives_the_value_of_its_operator_from_those_of_its_operands(self):
        # a != (b and not c), whose leaves are numbered from left to right.
        tree = Op(lambda bs: bs[0] != bs[1], (Leaf(0), And((Leaf(1), Not(Leaf(2))))))
        self.assertTrue(numbered(tree, [True, True, False]))
        for a in (True, False):
            for b in (True, False):
                for c in (True, False):
                    self.assertEqual(denotes_guard_tree(tree, [a, b, c]), a != (b and not c))
        self.assertFalse(numbered(Op(lambda bs: bs[0] != bs[1], (Leaf(1), Leaf(0))), [True, True]))

    def test_a_leaf_not_known_leaves_the_value_as_it_is(self):
        # x > 0 and n + x <= 3, whose second leaf python does not evaluate where the first is false.
        tree = And((Leaf(0), Leaf(1)))
        self.assertTrue(sound(tree, [False, None], False))
        for name, leaves, value in (("the value depends on the leaf", [True, None], True), ("the value is another", [False, None], True),
                                    ("nothing is known", [None, None], False)):
            with self.subTest(name):
                self.assertFalse(sound(tree, leaves, value))

    def test_counterexamples_are_rejected(self):
        # A tree whose leaves are all Leaf 0 is not numbered, though evaluating it may still agree.
        self.assertFalse(numbered(And((Leaf(0), Leaf(0))), [True, True]))
        bad_tree = replace(m, guard_tree=lambda e: And((Leaf(0), Leaf(0))) if e == "e_coin" else m.guard_tree(e))
        self.assertFalse(consistent(bad_tree, "e_coin", ("Idle", 0), ("coin", 1)))
        # A guard evaluator that disagrees with its leaves is rejected.
        bad_guard = replace(m, guard=lambda e, s, b: not m.guard(e, s, b))
        self.assertFalse(consistent(bad_guard, "e_vend", ("Idle", 2), ("vend",)))


if __name__ == '__main__':
    unittest.main()
