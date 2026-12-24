"""What the test generation driver records and reports of a model with instances: the implementations that go on as if an
edge had left its instance elsewhere, in place of the pairs of traces, and the transitions with another instance there."""
import unittest

import testgen as t

import ir
from glue import interpret
from ir_examples import coin_box_py, receipts_py

ONE = {"arrive": [(1, 10)], "accept": [(1, 10)], "rs": [1]}
TWO = {"arrive": [(1, 10), (2, 10)], "accept": [(1, 10), (2, 10)], "rs": [1, 2]}
ARRIVE, ACCEPT = 0, 1  # the edges of receipts_py promoted; 2 removes an accepted receipt by a tau


def receipts(inputs):
    return interpret(ir.promote(receipts_py())[1], inputs)


def records(m, *events):
    """What is certain and what is possible of the sequence of the fires of the events, observed at every place."""
    return t.Walker(m, t.explore(m, 100)).records([t.Fire(b) for b in events])


class MisplacedTest(unittest.TestCase):
    def test_an_arrival_seen_tells_the_receipt_missing_and_may_tell_the_receipt_accepted(self):
        # An accepted receipt is removed by a tau, and is seen wrong only once it is.
        sure, maybe = records(receipts(ONE), ("arrive", (1, 10)))
        self.assertEqual(sure.told, {t.Misplaced(ARRIVE, 0, None)})
        self.assertEqual(maybe.told, {t.Misplaced(ARRIVE, 0, None), t.Misplaced(ARRIVE, 0, "accepted")})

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

    def test_a_model_without_instances_is_told_from_the_pairs_of_traces(self):
        m = interpret(coin_box_py(), {"coin": [1, 2]})
        every = t.Walker(m, t.explore(m, 100)).tell.every()
        self.assertEqual({type(i) for i in every}, {t.Pair})


class MeetingTest(unittest.TestCase):
    def test_an_edge_meets_the_other_instances_of_its_dictionary(self):
        m = receipts(TWO)
        self.assertEqual(records(m, ("arrive", (1, 10)))[0].met, set())
        self.assertEqual(records(m, ("arrive", (1, 10)), ("arrive", (2, 10)))[0].met, {t.Meeting(ARRIVE, 0, False)})
        self.assertEqual(records(m, ("arrive", (1, 10)), ("arrive", (2, 10)), ("accept", (1, 10)))[0].met,
                         {t.Meeting(ARRIVE, 0, False), t.Meeting(ACCEPT, 0, True)})

    def test_a_meeting_the_implementation_may_miss_is_not_certain(self):
        # The accepted receipt may be gone when the other arrives.
        sure, maybe = records(receipts(TWO), ("arrive", (1, 10)), ("accept", (1, 10)), ("arrive", (2, 10)))
        self.assertIn(t.Meeting(ARRIVE, 0, False), maybe.met - sure.met)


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
        self.assertEqual(t.item_json(name, event, t.Misplaced(1, 0, None)), {"type": "INSTANCE", "edge": "1", "move": 0, "as": None})
        self.assertEqual(t.item_json(name, event, t.Meeting(1, 0, True)), {"type": "MEETING", "edge": "1", "move": 0, "alike": True})


if __name__ == "__main__":
    unittest.main()
