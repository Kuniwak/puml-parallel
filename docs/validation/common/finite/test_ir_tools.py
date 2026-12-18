"""csdfirsort and csdfirevents (IR_COMMANDS_ja.md), with counterexamples."""
import copy
import unittest
from unittest import mock

import load  # noqa: F401  (the import path)
import ir_tools
from csdf_text import write
from ir_tools import events, sort
from test_csdf_text import example


def coin_box():
    return copy.deepcopy(example("parallel", "input")["operands"][0])


def shuffled(m):
    """m with its states, channels and edges in reverse order."""
    m = copy.deepcopy(m)
    m["states"] = dict(reversed(list(m["states"].items())))
    m["channels"] = dict(reversed(list(m["channels"].items())))
    m["edges"].reverse()
    return m


def with_two_vars(m):
    """m whose state idle declares n and then a."""
    m = copy.deepcopy(m)
    v = m["states"]["idle"]["vars"]
    v.append({"name": "a", "type": copy.deepcopy(v[0]["type"])})
    return m


class SortTest(unittest.TestCase):
    def test_two_irs_that_differ_in_order_alone_are_written_alike_once_sorted(self):
        for m in (coin_box(), example("parallel", "output"), example("promotion-nested", "input")["operand"]):
            with self.subTest(states=list(m["states"])):
                self.assertEqual(sort(shuffled(m)), sort(m))
                self.assertEqual(write(sort(shuffled(m))), write(sort(m)))

    def test_a_promoted_ir_is_sorted_too(self):
        m = example("promotion-nested", "output")
        self.assertEqual(sort(shuffled(m)), sort(m))

    def test_sorting_twice_is_sorting_once(self):
        m = example("parallel", "output")
        self.assertEqual(sort(sort(m)), sort(m))

    def test_the_vars_of_a_state_keep_their_order(self):
        m = with_two_vars(coin_box())
        self.assertEqual([v["name"] for v in sort(m)["states"]["idle"]["vars"]], ["n", "a"])

    def test_counterexample_unsorted_irs_that_differ_in_order_alone_are_written_otherwise(self):
        m = coin_box()
        self.assertNotEqual(write(shuffled(m)), write(m))


class EventsTest(unittest.TestCase):
    def test_the_names_of_every_ir_or_of_all(self):
        irs = [coin_box(), example("hide", "output")]
        self.assertEqual(events(irs), ["coin", "vend"])
        self.assertEqual(events(irs, only_common=True), ["coin"])

    def test_the_name_of_an_instance_event_is_that_of_its_local_event(self):
        self.assertEqual(events([example("promotion-single", "output")]), ["accept", "arrive", "remove"])

    def test_counterexample_a_lister_that_reads_the_original_of_a_tau_lists_a_hidden_event(self):
        def deep(ev):
            return deep(ev["original"]) if ev["type"] == "TAU" and ev["original"] else ev.get("name")
        with mock.patch.object(ir_tools, "pattern_name", deep):
            self.assertIn("vend", events([example("hide", "output")]))

    def test_names_are_in_the_order_of_utf16_code_units(self):
        m = coin_box()
        m["edges"][0]["pattern"]["name"], m["edges"][1]["pattern"]["name"] = "\U0001F600", "｡"
        self.assertEqual(events([m]), ["\U0001F600", "｡"])

    def test_counterexample_the_order_of_code_points_puts_them_the_other_way(self):
        self.assertEqual(sorted(["\U0001F600", "｡"]), ["｡", "\U0001F600"])


if __name__ == "__main__":
    unittest.main()
