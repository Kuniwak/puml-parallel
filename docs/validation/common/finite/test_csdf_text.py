"""The writer of IR_COMMANDS_ja.md (csdfirwrite) against the reader that builds an IR from the diagram it writes
(csdfir): what the reader gives back is the IR written, but for the edge names, the edge IDs and the raw text; the
writer refuses an IR the diagram syntax cannot express; and a diagram declares CSDF-LANG only for two or more
representations, so the reader takes the language of a diagram that declares none from -lang."""
import copy
import json
import os
import unittest
from unittest import mock

import load  # noqa: F401  (the import path)
import csdf_text
from csdf_text import read, write, WriteError, ReadError
from ir_examples import VALIDATION

EDGE_LISTS = ("edges", "end_edges")


def example(d, key):
    with open(os.path.join(VALIDATION, d, key + ".json"), encoding="utf-8") as f:
        return json.load(f)


def bodies(b):
    """The diagram b and the local diagrams of its promotes, nested ones included."""
    return [b] + [x for p in b["promotes"].values() if p["model"] is not None for x in bodies(p["model"])]


def edges_of(b):
    """The edges of the diagram b, its start edges and its end edges included."""
    return ([b["start_edge"]] if "start_edge" in b else b["start_edges"]) + b["edges"] + b["end_edges"]


def without_names(m):
    """m without what a diagram does not write: the edge names, the edge IDs and the raw text."""
    m = copy.deepcopy(m)
    m["raw"] = ""
    for e in [e for b in bodies(m) for e in edges_of(b)]:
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


def twofold(m, lang):
    """m with a second representation, of the language lang, whose texts are those of the first."""
    m = copy.deepcopy(m)
    m["langs"] = m["langs"] + [lang]
    for b in bodies(m):
        for s in b["states"].values():
            s["vars"] = {v: t * 2 for v, t in s["vars"].items()}
        for c in b["channels"].values():
            c["param_type"]["name"] = c["param_type"]["name"] * 2
        for e in edges_of(b):
            for k in ("guard", "post"):
                if k in e:
                    e[k] = e[k] * 2
            for k in ("literal", "free_ident", "expr"):
                if k in e.get("event", {}):
                    e["event"][k] = e["event"][k] * 2
    return m


def writable():
    j = example("parallel", "input")
    return [j["operands"][0], j["operands"][1], example("parallel", "output"), grouped(j["operands"][0])]


def lang_of(m):
    """The -lang that reads back the diagram of m: the language of its one representation, or None."""
    return m["langs"][0] if len(m["langs"]) == 1 else None


class RoundTripTest(unittest.TestCase):
    def test_reading_the_diagram_written_gives_back_the_ir_but_for_the_names_and_the_raw_text(self):
        for m in writable() + [twofold(m, "python") for m in writable()]:
            with self.subTest(states=list(m["states"]), langs=m["langs"]):
                self.assertEqual(without_names(read(write(m), lang_of(m))), without_names(m))

    def test_the_edges_read_are_named_as_drawn(self):
        r = read(write(example("parallel", "output")), "isabelle")
        self.assertTrue(all(e["name"]["type"] == "DRAWN" for e in [r["start_edge"]] + r["edges"] + r["end_edges"]))

    def test_counterexample_a_writer_leaving_out_the_hints_loses_them(self):
        with mock.patch.object(csdf_text, "hint_lines", lambda e: []):
            m = writable()[-1]
            self.assertNotEqual(without_names(read(write(m), lang_of(m))), without_names(m))


class LanguageTest(unittest.TestCase):
    def test_a_diagram_of_one_representation_declares_no_csdf_lang_and_prefixes_no_label(self):
        text = write(example("parallel", "output"))
        self.assertNotIn("CSDF-LANG", text)
        self.assertNotIn("isabelle:", text)

    def test_a_diagram_of_two_representations_declares_them_and_prefixes_each_label(self):
        text = write(twofold(example("parallel", "output"), "python"))
        self.assertIn("' CSDF-LANG isabelle python\n", text)
        self.assertIn(" : python: ", text)

    def test_the_reader_reads_a_diagram_that_declares_no_csdf_lang_in_the_language_of_lang(self):
        self.assertEqual(read(write(example("parallel", "output")), "isabelle")["langs"], ["isabelle"])

    def test_the_reader_refuses_a_diagram_that_declares_no_csdf_lang_without_lang(self):
        with self.assertRaises(ReadError):
            read(write(example("parallel", "output")))

    def test_the_reader_refuses_lang_for_a_diagram_that_declares_csdf_lang(self):
        with self.assertRaises(ReadError):
            read(write(twofold(example("parallel", "output"), "python")), "isabelle")

    def test_the_reader_refuses_csdf_lang_in_the_body_of_a_diagram(self):
        for m in (example("parallel", "output"), twofold(example("parallel", "output"), "python")):
            text = write(m).replace("@enduml", "' CSDF-LANG isabelle python\n@enduml")
            with self.subTest(langs=m["langs"]), self.assertRaises(ReadError):
                read(text, lang_of(m))

    def test_counterexample_a_reader_that_implies_en_breaks_the_round_trip(self):
        m = example("parallel", "output")
        implied = read(write(m), "en")
        self.assertNotEqual(without_names(implied), without_names(m))


class RefusalTest(unittest.TestCase):
    def test_the_writer_refuses_a_hidden_edge_an_instance_event_and_a_promote(self):
        for name, m in [("hide", example("hide", "output")), ("promoted", example("promotion-single", "output")),
                        ("promote", example("promotion-single", "input")["operand"])]:
            with self.subTest(example=name), self.assertRaises(WriteError):
                write(m)

    def test_counterexample_a_hidden_edge_written_as_tau_reads_back_without_its_original_event(self):
        m = example("hide", "output")
        with mock.patch.object(csdf_text, "refusal", lambda m: None):
            self.assertNotEqual(without_names(read(write(m), lang_of(m))), without_names(m))


if __name__ == "__main__":
    unittest.main()
