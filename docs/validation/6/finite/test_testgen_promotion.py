"""Planning for a promoted diagram by its local diagrams and the ways their instances meet."""
import unittest

import testgen_promotion as p

# A receipt is received, logged and shelved; a cycle logs any number of receipts and is reported. Both take log together,
# and shelve waits for the cycle not to be fixed.
RECEIPT = {None: {"receive": 0}, 0: {"log": 1}, 1: {"shelve": None}}
CYCLE = {None: {"log": 0}, 0: {"log": 0, "fix": 1}, 1: {"report": None}}


def receipts(keys=2):
    return p.System([RECEIPT, CYCLE], {"log": (0, 1)}, {"shelve": (1, {None, 0})}, keys)


def run(planner, most=1000):
    while planner.events < most and planner.extend():
        pass
    return planner


class SystemTest(unittest.TestCase):
    def test_a_sync_moves_an_instance_of_each_dictionary(self):
        s = receipts()
        g = s.fire(s.initial, ("receive", 1))
        self.assertEqual(g, (None, 0, None, None))
        self.assertEqual(s.fire(g, ("log", 1)), (None, 1, None, 0))

    def test_an_event_waits_for_every_part_and_the_constrain(self):
        s = receipts()
        self.assertFalse(s.can(s.initial, ("log", 0)))
        g = s.fire(s.fire(s.initial, ("receive", 0)), ("log", 0))
        self.assertTrue(s.can(g, ("shelve", 0)))
        self.assertFalse(s.can(s.fire(g, ("fix", 0)), ("shelve", 0)))


class PlannerTest(unittest.TestCase):
    def test_every_sequence_can_be_taken(self):
        s = receipts()
        for sequence in run(p.Planner(s)).sequences:
            g = s.initial
            for event in sequence:
                self.assertTrue(s.can(g, event), (sequence, event))
                g = s.fire(g, event)

    def test_all_is_covered_but_what_needs_an_order_the_search_does_not_think_of(self):
        # A fixed cycle beside a receipt that can be logged: the first receipt has to be shelved before the cycle is
        # fixed, and the search brings one instance after another.
        planner = run(p.Planner(receipts()))
        self.assertEqual(planner.left, {("half", "log", 1)})

    def test_an_item_out_of_reach_is_given_up_and_told(self):
        s = p.System([{None: {"a": 0}, 0: {"b": None}, 1: {"c": 0}}], {}, {}, 1)
        planner = run(p.Planner(s))
        self.assertIn(("edge", 0, 1, "c"), planner.left)
        self.assertNotIn(("edge", 0, 0, "b"), planner.left)

    def test_one_instance_has_no_neighbour(self):
        kinds = {item[0] for item in p.Planner(receipts(keys=1)).items}
        self.assertEqual(kinds, {"edge", "pair", "half", "held"})

    def test_a_wrong_state_is_told_by_what_can_be_done_after_it(self):
        # b leads to 1; an implementation that stays in 0 can do b once more.
        s = p.System([{None: {"a": 0}, 0: {"b": 1}, 1: {"c": None}}], {}, {}, 1)
        planner = run(p.Planner(s))
        self.assertIn(("pair", 0, 0, "b", 0), planner.items)
        self.assertEqual(planner.left, set())

    def test_states_that_nothing_tells_apart_are_no_item(self):
        s = p.System([{None: {"a": 0}, 0: {"b": 1}, 1: {"b": 0}}], {}, {}, 1)
        self.assertNotIn(("pair", 0, 0, "b", 0), p.Planner(s).items)


if __name__ == "__main__":
    unittest.main()
