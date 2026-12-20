"""The orders of the trace sampling driver and of the test generation driver's candidates (DRIVER_ja.md) compare the
RFC 8785 canonical JSON text of the events, so that the order is one whatever text a serializer writes.

The coin box's DEFS here writes a coin v as {"z": v, "a": 3 - v}: its members are not in the canonical order, so
the canonical text puts coin.2 ({"a":1,"z":2}) before coin.1 ({"a":2,"z":1}), while the text with the members as
serialize wrote them puts coin.1 first.

Counterexamples: a sampler and a generator that compare the text as written order the coins the other way."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
import testgen
from builtin_json import utf16
from typed import Defs, event_json
from typed_examples import COIN_BOX, LINKED

SWAPPED = {**LINKED, "to_json_Coin": lambda v: {"z": v, "a": 3 - v}, "from_json_Coin": lambda j: j["z"]}
COIN1 = {"type": "CHANNEL", "name": "coin", "value": {"z": 1, "a": 2}}
COIN2 = {"type": "CHANNEL", "name": "coin", "value": {"z": 2, "a": 1}}


# An objective whose every increase is 0, so that the earliest candidate wins every position.
FLAT = {**SWAPPED, "csdf_objective": lambda m, r: 0}


class CanonicalOrderTest(unittest.TestCase):
    def test_the_samples_of_one_length_are_in_the_order_of_their_canonical_text(self):
        samples = drivers.tracesamp(COIN_BOX, Defs(SWAPPED), 1)
        self.assertLess(samples.index([COIN2]), samples.index([COIN1]))

    def test_counterexample_the_text_as_written_puts_coin_1_first(self):
        written = sorted([[COIN1], [COIN2]], key=lambda tr: utf16(json.dumps(tr)))
        self.assertEqual(written, [[COIN1], [COIN2]])

    def test_the_earliest_candidate_by_its_canonical_text_breaks_a_tie(self):
        steps = drivers.testgen_driver(COIN_BOX, Defs(FLAT), 1)
        self.assertEqual(json.loads(steps[0])["steps"], [drivers.perform(COIN2)])

    def test_counterexample_a_generator_that_orders_by_the_text_as_written_takes_coin_1(self):
        written = lambda b: utf16(json.dumps(event_json(COIN_BOX, Defs(SWAPPED), b)))
        steps = testgen.generate(COIN_BOX.model, lambda m, r: 0, 1, key=written)
        self.assertEqual(event_json(COIN_BOX, Defs(SWAPPED), steps[0].event), COIN1)


if __name__ == "__main__":
    unittest.main()
