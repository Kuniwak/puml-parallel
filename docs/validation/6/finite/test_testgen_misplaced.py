"""What the test generation driver records and reports of a model with dictionaries: the implementations that go on as if an
edge had left the entry it changes otherwise, in place of the pairs of traces, and the transitions with another entry there."""
import unittest
from dataclasses import replace

import testgen as t

import ir
from glue import interpret
from ir_examples import coin_box_py, receipts_py
from model import no_leaf_texts

ONE = {"arrive": [(1, 10)], "accept": [(1, 10)], "rs": [1]}
TWO = {"arrive": [(1, 10), (2, 10)], "accept": [(1, 10), (2, 10)], "rs": [1, 2]}
ARRIVE, ACCEPT = 0, 1  # the edges of receipts_py promoted; 2 removes an accepted receipt by a tau


def receipts(inputs):
    return interpret(ir.promote_all(receipts_py())[1], inputs)


def records(m, *events):
    """What is certain and what is possible of the sequence of the fires of the events, observed at every place."""
    return t.Walker(m, t.explore(m, 100)).records([t.Fire(b) for b in events])


class MisplacedTest(unittest.TestCase):
    def test_an_arrival_seen_tells_the_receipt_missing_and_may_tell_the_receipt_accepted(self):
        # An accepted receipt is removed by a tau, and is seen wrong only once it is.
        sure, maybe = records(receipts(ONE), ("arrive", (1, 10)))
        self.assertEqual(sure.told, {t.Misplaced(ARRIVE, "rs", None)})
        self.assertEqual(maybe.told, {t.Misplaced(ARRIVE, "rs", None), t.Misplaced(ARRIVE, "rs", "accepted")})

    def test_counterexample_no_event_tells_nothing_of_a_later_edge(self):
        sure, maybe = records(receipts(ONE))
        self.assertEqual((sure.told, maybe.told), (set(), set()))

    def test_an_internal_edge_the_implementation_may_not_take_is_told_for_certain_by_no_sequence(self):
        m = receipts(ONE)
        x = t.explore(m, 100)
        self.assertEqual(x.pending, [])
        sure, maybe = records(m, ("arrive", (1, 10)), ("accept", (1, 10)), ("arrive", (1, 10)))
        self.assertEqual({i for i in sure.told if i.edge not in (ARRIVE, ACCEPT)}, set())
        self.assertLessEqual(sure.told, maybe.told)

    def test_every_is_what_the_sequences_tell(self):
        m = receipts(ONE)
        x = t.explore(m, 100)
        walker = t.Walker(m, x)
        found, frontier = set(), [()]
        for _ in range(5):
            frontier = [q + (c,) for q in frontier for c in t.fires(m, t.replay(m, q))]
            for q in frontier:
                found |= walker.records(q)[1].told
        self.assertEqual(found, set(walker.tell.every()))

    def test_a_model_without_dictionaries_is_told_from_the_pairs_of_traces(self):
        m = interpret(coin_box_py(), {"coin": [1, 2]})
        every = t.Walker(m, t.explore(m, 100)).tell.every()
        self.assertEqual({type(i) for i in every}, {t.Pair})


class MeetingTest(unittest.TestCase):
    def test_an_edge_meets_the_other_entries_of_its_dictionary(self):
        m = receipts(TWO)
        self.assertEqual(records(m, ("arrive", (1, 10)))[0].met, set())
        self.assertEqual(records(m, ("arrive", (1, 10)), ("arrive", (2, 10)))[0].met, {t.Meeting(ARRIVE, "rs", False)})
        self.assertEqual(records(m, ("arrive", (1, 10)), ("arrive", (2, 10)), ("accept", (1, 10)))[0].met,
                         {t.Meeting(ARRIVE, "rs", False), t.Meeting(ACCEPT, "rs", True)})

    def test_a_meeting_the_implementation_may_miss_is_not_certain(self):
        # The accepted receipt may be gone when the other arrives.
        sure, maybe = records(receipts(TWO), ("arrive", (1, 10)), ("accept", (1, 10)), ("arrive", (2, 10)))
        self.assertIn(t.Meeting(ARRIVE, "rs", False), maybe.met - sure.met)


class ChangedTest(unittest.TestCase):
    """What a transition changes is seen by comparing the states before and after it."""

    def setUp(self):
        self.m = receipts(TWO)
        [self.s] = self.m.init()

    def test_the_entries_whose_values_differ_are_changed(self):
        [s1] = self.m.trans(ARRIVE, self.s, ("arrive", (1, 10)))
        [s2] = self.m.trans(ACCEPT, s1, ("accept", (1, 10)))
        self.assertEqual([t.changed(self.m, *p) for p in ((self.s, s1), (s1, s2), (s1, self.s))], [(("rs", 1),)] * 3)
        self.assertEqual(t.changed(self.m, s1, s1), ())

    def test_an_edge_that_leaves_the_dictionary_as_it_is_has_no_item_of_an_entry(self):
        m = interpret(ir.parallel([], ir.promote_all(receipts_py())[1], coin_box_py())[1], {**ONE, "coin": [1, 2]})
        every = t.Walker(m, t.explore(m, 100)).tell.every()
        coins = {e for _, e, _ in m.edges if any(b[0] == "coin" for s in m.init() for b in m.events(e, s) if isinstance(b, tuple))}
        self.assertTrue(coins)
        self.assertFalse([i for i in every if isinstance(i, t.Misplaced) and i.edge in coins])

    def test_an_entry_that_is_no_local_state_is_wrong_as_a_value(self):
        # The same receipts, but their entries are not told to be local states.
        m = replace(self.m, local_id=lambda v: None)
        every = t.Walker(m, t.explore(m, 100)).tell.every()
        self.assertEqual({i.state for i in every if isinstance(i, t.Misplaced)}, {None, t.NO_STATE})

    def test_a_dictionary_with_no_entry_in_any_state_explored_is_told_by_the_pairs(self):
        every = t.Walker(self.m, t.explore(self.m, 0)).tell.every()
        self.assertFalse([i for i in every if not isinstance(i, t.Pair)])


class GenerateTest(unittest.TestCase):
    def test_every_item_is_reported_and_covered_where_the_events_suffice(self):
        m = receipts(TWO)
        new, (report, more) = t.generate(m, t.objective, 30, 100, 100)
        self.assertFalse(more)
        status = dict(report)
        self.assertTrue({t.Misplaced, t.Meeting} <= {type(i) for i in status})
        self.assertFalse({t.Pair} & {type(i) for i in status})
        self.assertEqual({i.state: s for i, s in status.items() if isinstance(i, t.Misplaced) and i.edge == ARRIVE},
                         {None: "COVERED", "accepted": "MAY_BE_COVERED"})
        self.assertTrue(all(isinstance(q[0], str) for q in new))

    def test_the_json_of_the_items(self):
        name, event = str, list
        self.assertEqual(t.item_json(name, no_leaf_texts, event, t.Misplaced(1, "d", None)), {"type": "ENTRY", "edge": "1", "dict": "d", "as": {"type": "ABSENT"}})
        self.assertEqual(t.item_json(name, no_leaf_texts, event, t.Misplaced(1, "d", "q")), {"type": "ENTRY", "edge": "1", "dict": "d", "as": {"type": "STATE", "state": "q"}})
        self.assertEqual(t.item_json(name, no_leaf_texts, event, t.Misplaced(1, "d", t.NO_STATE)), {"type": "ENTRY", "edge": "1", "dict": "d", "as": {"type": "VALUE"}})
        self.assertEqual(t.item_json(name, no_leaf_texts, event, t.Meeting(1, "d", True)), {"type": "MEETING", "edge": "1", "dict": "d", "alike": True})


if __name__ == "__main__":
    unittest.main()
