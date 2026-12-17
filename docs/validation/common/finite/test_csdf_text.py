"""The writer of IR_COMMANDS_ja.md (csdfirwrite) against the reader that builds an IR from the diagram it writes
(csdfir): what the reader gives back is the IR written, but for the edge names, the edge IDs and the raw text; and the
writer refuses an IR the diagram syntax cannot express."""
import copy
import json
import os
import unittest
from unittest import mock

import load  # noqa: F401  (the import path)
import csdf_text
from csdf_text import read, write, WriteError
from ir_examples import VALIDATION

EDGE_LISTS = ("edges", "end_edges")


def example(d, key):
    with open(os.path.join(VALIDATION, d, key + ".json"), encoding="utf-8") as f:
        return json.load(f)


def without_names(m):
    """m without what a diagram does not write: the edge names, the edge IDs and the raw text."""
    m = copy.deepcopy(m)
    m["raw"] = ""
    for e in [m["start_edge"]] + m["edges"] + m["end_edges"]:
        del e["name"], e["id"]
    return m


def grouped(m):
    """m with its first state drawn in an ordinary composite state and a hint on its first edge."""
    m = copy.deepcopy(m)
    first = next(iter(m["states"]))
    m["states"] = {"grp": {"name": "Group", "parent": None, "vars": {}}, **m["states"]}
    m["states"][first]["parent"] = "grp"
    m["edges"][0]["hints"] = {"reads": ["n"], "writes": []}
    return m


def writable():
    j = example("parallel", "input")
    return [j["operands"][0], j["operands"][1], example("parallel", "output"), grouped(j["operands"][0])]


class RoundTripTest(unittest.TestCase):
    def test_reading_the_diagram_written_gives_back_the_ir_but_for_the_names_and_the_raw_text(self):
        for m in writable():
            with self.subTest(states=list(m["states"])):
                self.assertEqual(without_names(read(write(m))), without_names(m))

    def test_the_edges_read_are_named_as_drawn(self):
        r = read(write(example("parallel", "output")))
        self.assertTrue(all(e["name"]["type"] == "DRAWN" for e in [r["start_edge"]] + r["edges"] + r["end_edges"]))

    def test_counterexample_a_writer_leaving_out_the_hints_loses_them(self):
        with mock.patch.object(csdf_text, "hint_lines", lambda e: []):
            m = writable()[-1]
            self.assertNotEqual(without_names(read(write(m))), without_names(m))


class RefusalTest(unittest.TestCase):
    def test_the_writer_refuses_a_hidden_edge_an_instance_event_and_a_promote(self):
        for name, m in [("hide", example("hide", "output")), ("promoted", example("promotion-single", "output")),
                        ("promote", example("promotion-single", "input")["operand"])]:
            with self.subTest(example=name), self.assertRaises(WriteError):
                write(m)

    def test_counterexample_a_hidden_edge_written_as_tau_reads_back_without_its_original_event(self):
        m = example("hide", "output")
        with mock.patch.object(csdf_text, "refusal", lambda m: None):
            self.assertNotEqual(without_names(read(write(m))), without_names(m))


if __name__ == "__main__":
    unittest.main()
