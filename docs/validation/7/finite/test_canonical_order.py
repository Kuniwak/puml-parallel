"""The order of the trace sampling driver (DRIVER_ja.md) compares the RFC 8785 canonical JSON text of the
events, so that the order is one whatever text a serializer writes.

The coin box's DEFS here writes a coin v as {"z": v, "a": 3 - v}: its members are not in the canonical order, so
the canonical text puts coin.2 ({"a":1,"z":2}) before coin.1 ({"a":2,"z":1}), while the text with the members as
serialize wrote them puts coin.1 first.

Counterexample: a sampler that compares the text as written orders the coins the other way."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from typed import Defs
from typed_examples import COIN_BOX, LINKED

SWAPPED = {**LINKED, "to_json_Coin": lambda v: {"z": v, "a": 3 - v}, "from_json_Coin": lambda j: j["z"]}
COIN1 = {"type": "CHANNEL", "name": "coin", "value": {"z": 1, "a": 2}}
COIN2 = {"type": "CHANNEL", "name": "coin", "value": {"z": 2, "a": 1}}


class CanonicalOrderTest(unittest.TestCase):
    def test_the_samples_of_one_length_are_in_the_order_of_their_canonical_text(self):
        samples = drivers.tracesamp(COIN_BOX, Defs(SWAPPED), 1)
        self.assertLess(samples.index([COIN2]), samples.index([COIN1]))

    def test_counterexample_the_text_as_written_puts_coin_1_first(self):
        written = sorted([[COIN1], [COIN2]], key=json.dumps)
        self.assertEqual(written, [[COIN1], [COIN2]])


if __name__ == "__main__":
    unittest.main()
