"""The implementation driver of DRIVER_ja.md (実装ドライバー): each step picks one of the transitions the state can make,
internal ones, those of the -output-events names and that of the event of the next input line, by a seeded pseudo-random
choice. The coin box holding 3 may refund, an internal transition, or vend when vend is offered: with the seed, both
happen over the seeds, and one seed always picks the same. A driver that picks the internal transitions first never
vends there, so its traces leave out what one side of the internal choice does.

An -output-events name is a name csdfirevents writes: the name of an event without a field, or of a channel, whose every
event the driver then makes unoffered. A driver that reads a name as one whole event (c.v) never sends a coin by the
name coin."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from typed import Defs
from typed_examples import COIN_BOX, LINKED

LINES = ['{"type": "CHANNEL", "name": "coin", "value": 1}', '{"type": "CHANNEL", "name": "coin", "value": 2}', '{"type": "EVENT", "name": "vend"}']
VENDED = (0, [*LINES, json.dumps({"type": "TICK"})])


class ImplTest(unittest.TestCase):
    def runs(self, **kw):
        return {repr(drivers.impl(COIN_BOX, Defs(LINKED), LINES, seed=seed, **kw)) for seed in range(40)}

    def test_over_the_seeds_the_driver_both_vends_and_refunds_at_3(self):
        runs = self.runs()
        self.assertIn(repr(VENDED), runs)
        self.assertTrue(any(r.startswith("(7,") for r in runs))

    def test_one_seed_picks_the_same_transitions(self):
        self.assertEqual(drivers.impl(COIN_BOX, Defs(LINKED), LINES, seed=7), drivers.impl(COIN_BOX, Defs(LINKED), LINES, seed=7))

    def test_counterexample_a_driver_that_picks_internal_transitions_first_never_vends_at_3(self):
        self.assertNotIn(repr(VENDED), self.runs(internal_first=True))

    def test_the_output_name_of_a_channel_lets_the_driver_send_its_events_unoffered(self):
        status, out = drivers.impl(COIN_BOX, Defs(LINKED), [], outputs={"coin", "vend"}, seed=0)
        self.assertEqual(status, 0)
        self.assertTrue(any(json.loads(x)["name"] == "coin" for x in out))

    def test_counterexample_names_read_as_whole_events_send_no_coin(self):
        whole = lambda b: b[0] if len(b) == 1 else b[0] + "." + json.dumps(b[1])
        status, out = drivers.impl(COIN_BOX, Defs(LINKED), [], outputs={"coin", "vend"}, seed=0, name_of=whole)
        self.assertEqual((status, out), (8, []))


if __name__ == "__main__":
    unittest.main()
