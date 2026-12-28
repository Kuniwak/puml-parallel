"""The drivers that use the hints (DRIVER_ja.md) stop with status 4 at a transition that changes a state variable its
edge's hints do not have among the writes, and do not tell a wrong reads."""
import unittest
from dataclasses import replace

import load  # noqa: F401  (the import path)
import drivers
from typed import Defs, Missing
from typed_examples import COIN_BOX, LINKED, NEVER_LINKED


def coin_box(reads=("n",), writes=("n",)):
    return replace(COIN_BOX, model=replace(COIN_BOX.model, hints=lambda e: (list(reads), list(writes))))


def bmc(t, **options):
    """The bounded model checker of t built with the reductions that use the hints."""
    return drivers.bmc(t, Defs(NEVER_LINKED), use_hints=True, **options)


class HintCheckTest(unittest.TestCase):
    def test_right_hints_change_nothing(self):
        self.assertEqual(bmc(coin_box()), (0, []))
        self.assertEqual(drivers.testgen_driver(coin_box(), Defs(LINKED), 6, 100, 100), drivers.testgen_driver(COIN_BOX, Defs(LINKED), 6, 100, 100))

    def test_a_write_left_out_is_an_error(self):
        self.assertEqual(bmc(coin_box(writes=())), (4, []))
        status, out, [err] = drivers.testgen_driver(coin_box(writes=()), Defs(LINKED), 6, 100, 100)
        self.assertEqual((status, out), (4, []))
        self.assertIn("n", err)

    def test_a_checker_built_without_those_reductions_leaves_the_hints_unused_and_unchecked(self):
        self.assertEqual(drivers.bmc(coin_box(writes=()), Defs(NEVER_LINKED)), (0, []))

    def test_a_checker_built_with_them_needs_the_declaration_of_what_the_monitor_reads(self):
        with self.assertRaises(Missing):
            drivers.bmc(coin_box(), Defs({k: v for k, v in NEVER_LINKED.items() if k != "csdf_monitor_reads"}), use_hints=True)

    def test_counterexample_a_wrong_reads_is_not_told(self):
        self.assertEqual(bmc(coin_box(reads=())), (0, []))


if __name__ == "__main__":
    unittest.main()
