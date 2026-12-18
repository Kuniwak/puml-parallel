"""The implementation driver of DRIVER_ja.md (実装ドライバー): each step picks one of the transitions the state can make,
internal ones, those of the -output events and that of the event of the next input line, by a seeded pseudo-random
choice. The coin box holding 3 may refund, an internal transition, or vend when vend is offered: with the seed, both
happen over the seeds, and one seed always picks the same. A driver that picks the internal transitions first never
vends there, so its traces leave out what one side of the internal choice does."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from typed import Defs
from typed_examples import COIN_BOX, DEFS

LINES = ['{"channel": "coin", "value": 1}', '{"channel": "coin", "value": 2}', '{"event": "vend"}']
VENDED = (0, [*LINES, json.dumps({"end": True})])


class ImplTest(unittest.TestCase):
    def runs(self, **kw):
        return {repr(drivers.impl(COIN_BOX, Defs(DEFS), LINES, seed=seed, **kw)) for seed in range(40)}

    def test_over_the_seeds_the_driver_both_vends_and_refunds_at_3(self):
        runs = self.runs()
        self.assertIn(repr(VENDED), runs)
        self.assertTrue(any(r.startswith("(1,") for r in runs))

    def test_one_seed_picks_the_same_transitions(self):
        self.assertEqual(drivers.impl(COIN_BOX, Defs(DEFS), LINES, seed=7), drivers.impl(COIN_BOX, Defs(DEFS), LINES, seed=7))

    def test_counterexample_a_driver_that_picks_internal_transitions_first_never_vends_at_3(self):
        self.assertNotIn(repr(VENDED), self.runs(internal_first=True))


if __name__ == "__main__":
    unittest.main()
