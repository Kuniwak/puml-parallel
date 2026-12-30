"""What the test generation driver tells of the rest of a model with dictionaries: the implementations that leave every
dictionary right and go on from another state of the spec, by the edge taken and the state ID they go on from."""
import unittest

import testgen as t

import ir
from glue import interpret
from ir_examples import coin_box_py, receipts_py
from model import no_leaf_texts

INPUTS = {"arrive": [(1, 10)], "accept": [(1, 10)], "rs": [1], "coin": [1, 2]}


def beside():
    """The receipts, promoted, beside the coin box: they share no event."""
    return interpret(ir.parallel([], ir.promote_all(receipts_py())[1], coin_box_py())[1], INPUTS)


class MisledTest(unittest.TestCase):
    def setUp(self):
        self.m = beside()

    def edges(self, items):
        return {i for i in items if isinstance(i, t.Misled)}

    def records(self, *events):
        return t.Walker(self.m, t.explore(self.m, 100)).records([t.Fire(b) for b in events])

    def test_an_edge_that_changes_no_entry_tells_the_coin_box_left_in_another_state(self):
        # After two coins the box vends; one that went on from another count or from Done would not, or would do more.
        _, maybe = self.records(("coin", 2))
        self.assertTrue(self.edges(maybe.told))

    def test_only_states_with_the_same_dictionaries_are_taken_for_the_wrong_ones(self):
        walker = t.Walker(self.m, t.explore(self.m, 100))
        for place in walker.tell.x.steps:
            for q, ss in walker.tell._elsewhere(place):
                here = {walker.tell.held(s) for s in place}
                self.assertTrue(any(walker.tell.held(s) in here for s in ss))
                self.assertIn(q, {self.m.state_id(s) for s in ss})

    def test_counterexample_no_event_tells_nothing(self):
        sure, maybe = self.records()
        self.assertEqual((self.edges(sure.told), self.edges(maybe.told)), (set(), set()))

    def test_a_diagram_with_nothing_but_a_dictionary_has_no_such_item(self):
        m = interpret(ir.promote_all(receipts_py())[1], INPUTS)
        self.assertEqual(self.edges(t.Walker(m, t.explore(m, 100)).tell.every()), set())

    def test_there_is_at_most_one_item_for_an_edge_and_a_state(self):
        x = t.explore(self.m, 100)
        every = self.edges(t.Walker(self.m, x).tell.every())
        ids = {self.m.state_id(s) for p in x.steps for s in p}
        self.assertTrue(0 < len(every) <= len(self.m.edges) * len(ids), len(every))

    def test_the_json_of_the_item(self):
        self.assertEqual(t.item_json(str, no_leaf_texts, list, t.Misled(1, "Idle")), {"type": "STATE", "edge": "1", "as": "Idle"})


if __name__ == "__main__":
    unittest.main()
