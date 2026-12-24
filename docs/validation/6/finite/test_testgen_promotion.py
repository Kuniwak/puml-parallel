"""Planning for a promoted diagram by its local diagrams and the ways their instances meet."""
import unittest

import testgen_promotion as p

# A receipt is received, logged and shelved; a cycle logs any number of receipts and is reported. Both take log together,
# and shelve waits for the cycle not to be fixed.
RECEIPT = {None: {"receive": 0}, 0: {"log": 1}, 1: {"shelve": None}}
CYCLE = {None: {"log": 0}, 0: {"log": 0, "fix": 1}, 1: {"report": None}}


def receipts(keys=2):
    return system([RECEIPT, CYCLE], {"log": (0, 1)}, {"shelve": (1, {None, 0})}, keys)


def system(locals_, syncs, constrains, keys, tied=()):
    """An event is named as its local events are; syncs gives the dictionaries that take one together."""
    events = {c: ((d, c),) for d, g in enumerate(locals_) for out in g.values() for c in out}
    events.update((c, tuple((d, c) for d in ds)) for c, ds in syncs.items())
    return p.System(locals_, events, {c: [list(range(len(events[c])))] for c in tied}, constrains, keys)


def run(planner, most=1000):
    while planner.events < most and planner.extend():
        pass
    return planner


class SystemTest(unittest.TestCase):
    def test_a_sync_moves_an_instance_of_each_dictionary(self):
        s = receipts()
        g = s.fire(s.initial, ("receive", (1,)))
        self.assertEqual(g, (None, 0, None, None))
        self.assertEqual(s.fire(g, ("log", (1, 0))), (None, 1, 0, None))

    def test_an_event_waits_for_every_part_and_the_constrain(self):
        s = receipts()
        self.assertFalse(s.can(s.initial, ("log", (0, 0))))
        g = s.fire(s.fire(s.initial, ("receive", (0,))), ("log", (0, 0)))
        self.assertTrue(s.can(g, ("shelve", (0,))))
        self.assertFalse(s.can(s.fire(g, ("fix", (0,))), ("shelve", (0,))))


class PlannerTest(unittest.TestCase):
    def test_every_sequence_can_be_taken(self):
        s = receipts()
        for sequence in run(p.Planner(s)).sequences:
            g = s.initial
            for event in sequence:
                self.assertTrue(s.can(g, event), (sequence, event))
                g = s.fire(g, event)

    def test_all_that_can_be_covered_is(self):
        self.assertEqual(run(p.Planner(receipts())).left, set())

    def test_a_sync_takes_instances_of_different_keys(self):
        # The edge from 1 needs a partner in its second round, while its own instance is in its first.
        locals_ = [{None: {"a": 0}, 0: {"s": 1}, 1: {"s": None}}, {None: {"b": 0}, 0: {"s": 1}, 1: {}}]
        self.assertNotIn(("edge", 0, 1, "s"), run(p.Planner(system(locals_, {"s": (0, 1)}, {}, 2))).left)
        self.assertIn(("edge", 0, 1, "s"), run(p.Planner(system(locals_, {"s": (0, 1)}, {}, 1))).left)

    def test_an_item_out_of_reach_is_given_up_and_told(self):
        s = system([{None: {"a": 0}, 0: {"b": None}, 1: {"c": 0}}], {}, {}, 1)
        planner = run(p.Planner(s))
        self.assertIn(("edge", 0, 1, "c"), planner.left)
        self.assertNotIn(("edge", 0, 0, "b"), planner.left)

    def test_a_tied_sync_takes_one_key(self):
        s = system([RECEIPT, CYCLE], {"log": (0, 1)}, {}, 2, tied=["log"])
        g = s.fire(s.initial, ("receive", (1,)))
        self.assertFalse(s.can(g, ("log", (1, 0))))
        self.assertTrue(s.can(g, ("log", (1, 1))))
        planner = run(p.Planner(s))
        self.assertIn(("apart", "log"), planner.items - planner.left)
        for sequence in planner.sequences:
            for c, keys in sequence:
                self.assertEqual(len(set(keys)), 1)

    def test_a_sync_moves_two_instances_of_one_dictionary(self):
        # A move takes one instance from where the other arrives.
        s = p.System([{None: {"new": 0}, 0: {"depart": 1, "arrive": 0}, 1: {"end": None}}],
                     {"new": ((0, "new"),), "end": ((0, "end"),), "move": ((0, "depart"), (0, "arrive"))}, {}, {}, 2)
        g = s.fire(s.initial, ("new", (0,)))
        self.assertEqual(list(s.choices(g, "move")), [])
        self.assertEqual(list(s.choices(s.fire(g, ("new", (1,))), "move")), [(0, 1), (1, 0)])
        self.assertNotIn(("edge", 0, 0, "arrive"), run(p.Planner(s)).left)

    def test_another_way_is_found_when_the_shortest_is_blocked(self):
        # s is the short way to 2 and has no partner; a and b lead there as well.
        locals_ = [{None: {"n": 0}, 0: {"s": 2, "a": 1}, 1: {"b": 2}, 2: {"e": None}}, {None: {}, 0: {"s": 0}}]
        planner = run(p.Planner(system(locals_, {"s": (0, 1)}, {}, 2)))
        self.assertNotIn(("edge", 0, 2, "e"), planner.left)
        self.assertEqual(planner.edges_left(), {"cut off": 1, "sync": 1, "constrain": 0, "other": 0})

    def test_one_instance_has_no_neighbour(self):
        kinds = {item[0] for item in p.Planner(receipts(keys=1)).items}
        self.assertEqual(kinds, {"edge", "pair", "half", "held"})

    def test_a_wrong_state_is_told_by_what_can_be_done_after_it(self):
        # b leads to 1; an implementation that stays in 0 can do b once more.
        s = system([{None: {"a": 0}, 0: {"b": 1}, 1: {"c": None}}], {}, {}, 1)
        planner = run(p.Planner(s))
        self.assertIn(("pair", 0, 0, "b", 0), planner.items)
        self.assertEqual(planner.left, set())

    def test_states_that_nothing_tells_apart_are_no_item(self):
        s = system([{None: {"a": 0}, 0: {"b": 1}, 1: {"b": 0}}], {}, {}, 1)
        self.assertNotIn(("pair", 0, 0, "b", 0), p.Planner(s).items)


if __name__ == "__main__":
    unittest.main()
