"""What one driver writes goes to another (DRIVER_ja.md): the counterexample of bounded model checking, its events
turned into steps for a driver of step sequences, and the sequences of the test generation driver, on the coin box. The test driver drives each sequence from
the reset implementation."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
import testgen
from test_swap_model_defs import load_defs
from typed import Defs
from typed_examples import ALPHABET, COIN_BOX, LAX_COIN_BOX, LINKED

DEFS = Defs(LINKED)
C2 = {"type": "CHANNEL", "name": "coin", "value": 2}


def steps(lines):
    """The StepSequences of the Traces of the lines, as the filter of DRIVER_JSON_ja.md writes them."""
    return [json.dumps({"version": j["version"], "steps": [drivers.perform(e) for e in j["events"]]}) for j in map(json.loads, lines)]


def drive(impl, lines):
    return drivers.test_driver(COIN_BOX, DEFS, drivers.ModelAdapter(impl, ALPHABET), lines, ALPHABET)


class PipeTest(unittest.TestCase):
    def test_the_counterexample_of_bounded_model_checking_goes_to_every_driver_that_reads_traces(self):
        status, out = drivers.bmc(COIN_BOX, Defs(load_defs("never_vends")))
        self.assertEqual((status, len(out)), (6, 1))
        self.assertEqual(drivers.trace_validation_lines(COIN_BOX, DEFS, out)[0], 0)
        self.assertEqual(drivers.guard_coverage_lines(COIN_BOX, DEFS, steps(out))[0], 0)
        self.assertEqual(drive(COIN_BOX, steps(out)), (0, []))

    def test_the_sequences_of_the_test_generation_driver_goes_to_the_guard_judge_and_the_test_driver(self):
        status, out, _ = drivers.testgen_driver(COIN_BOX, DEFS, 6, 100, 100)
        self.assertEqual(status, 0)
        self.assertTrue(out)
        self.assertEqual(drivers.guard_coverage_lines(COIN_BOX, DEFS, out)[0], 0)
        self.assertEqual(drive(COIN_BOX, out), (0, []))

    def test_the_generated_sequences_find_the_box_that_takes_too_many_coins(self):
        for max_steps in range(3, 9):
            with self.subTest(max_steps=max_steps):
                status, records = drive(LAX_COIN_BOX, drivers.testgen_driver(COIN_BOX, DEFS, max_steps, 100, 100)[1])
                self.assertEqual(status, 6)
                self.assertTrue(records)

    def test_counterexample_an_objective_of_what_some_run_records_misses_the_box_that_takes_too_many_coins(self):
        # After coin.1 and coin.2 the box holds 3, or 0 after a refund: at 0 it takes a coin rightly.
        some = Defs({**LINKED, "csdf_objective": lambda guard_tree, certain, possible: testgen.mcdc(guard_tree, possible)})
        out = drivers.testgen_driver(COIN_BOX, some, 6, 100, 100)[1]
        self.assertEqual(drive(LAX_COIN_BOX, out), (0, []))

    def test_the_test_driver_asks_once_more_after_the_last_step(self):
        # The lax coin box takes a coin over 3 in all: only the answer after coin.2 shows it.
        self.assertEqual(drive(LAX_COIN_BOX, [json.dumps({"version": 1, "steps": []})]), (0, []))
        self.assertEqual(drive(LAX_COIN_BOX, [json.dumps({"version": 1, "steps": [drivers.perform(C2)]})])[0], 6)

    def test_each_sequence_starts_from_the_reset_implementation(self):
        line = json.dumps({"version": 1, "steps": [drivers.perform(C2), drivers.OBSERVED]})
        status, once = drive(LAX_COIN_BOX, [line])
        self.assertEqual(drive(LAX_COIN_BOX, [line, line]), (status, once * 2))


if __name__ == "__main__":
    unittest.main()
