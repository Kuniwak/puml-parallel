"""The writer of csdfir -out-format csdf (IR_COMMANDS_ja.md) against the reader that builds an IR from the diagram it
writes (csdfir): what the reader gives back is the IR written, but for the edge names, the edge IDs and the raw text, also for
an IR with promotes, whose local diagrams the writer writes inline, and with syncs and constrains; the writer refuses
an IR the diagram syntax cannot express; and a diagram declares its representations by CSDF-LANG, the reader taking the
languages from it alone, and prefixes its labels by the names of their representations only when it has two or more."""
import copy
import json
import os
import unittest
from dataclasses import replace
from unittest import mock

import load  # noqa: F401  (the import path)
import csdf_text

kept = csdf_text.event_text
kept_event_of = csdf_text.event_of
import ir
from csdf_text import read, write, WriteError, ReadError
from glue import ir_json, parse as ex
from invariants import violations
from ir import C, State
from ir_examples import (VALIDATION, TRUE, constrained, dn, edge, enclosed, nat, model, promoting, start, receipts, shelves,
                         synced, two_blocks)

EDGE_LISTS = ("edges", "end_edges")


def example(d, key):
    with open(os.path.join(VALIDATION, d, key + ".json"), encoding="utf-8") as f:
        return json.load(f)


def bodies(b):
    """The diagram b and the local diagrams of its promotes, nested ones included."""
    return [b] + [x for p in b["promotes"].values() if p["ir"] is not None for x in bodies(p["ir"])]


def edges_of(b):
    """The edges of the diagram b, its start edges and its end edges included."""
    return ([b["start_edge"]] if "start_edge" in b else b["start_edges"]) + b["edges"] + b["end_edges"]


def without_names(m):
    """m without what a diagram does not write: the edge names, the edge IDs, the hints and the raw text."""
    m = copy.deepcopy(m)
    m["raw"] = ""
    for e in [e for b in bodies(m) for e in edges_of(b)]:
        del e["name"], e["id"]
        e.pop("hints", None)
    return m


def hinted(m):
    """m with a hint on its first edge."""
    m = copy.deepcopy(m)
    m["edges"][0]["declared_hints"] = {"reads": ["n"], "writes": []}
    return m


def grouped_text():
    """The diagram of the first operand of ../../parallel with its state idle declared in the body of a state grp."""
    text = write(example("parallel", "input")["operands"][0])
    return text.replace('state "Idle" as idle\n', 'state "Group" as grp {\nstate "Idle" as idle\n}\n')


def twice(t):
    """The IR type t with each type name written twice, once per representation."""
    if t["type"] == "NAME":
        return {"type": "NAME", "name": t["name"] * 2}
    return {k: twice(v) if isinstance(v, dict) else v for k, v in t.items()}


def twofold(m, lang):
    """m with a second representation, of the language lang, whose texts are those of the first."""
    m = copy.deepcopy(m)
    m["langs"] = m["langs"] + [lang]
    for b in bodies(m):
        for s in b["states"].values():
            s["vars"] = [{"name": v["name"], "type": twice(v["type"])} for v in s["vars"]]
        for c in b["channels"].values():
            c["field_type"] = twice(c["field_type"])
        for e in edges_of(b):
            for k in ("guard", "post"):
                if k in e:
                    e[k] = e[k] * 2
            for k in ("literal", "free_ident", "expr"):
                if k in e.get("pattern", {}):
                    e["pattern"][k] = e["pattern"][k] * 2
        for p in b["promotes"].values():
            p["id_param"] = p["id_param"] * 2
            for k in ("id_type", "item_type"):
                p[k] = twice(p[k])
            for c in p["constrains"]:
                for k in ("arg", "guard"):
                    if k in c:
                        c[k] = c[k] * 2
    return m


def writable():
    j = example("parallel", "input")
    return ([j["operands"][0], j["operands"][1], example("parallel", "output"), hinted(j["operands"][0])] +
            [ir_json(m) for m in promoting()] + [tupled(), built_in_typed()])


def built_in_typed():
    """The coin box whose state variable n is a dict from nat to a tuple of nat and nat list."""
    m = copy.deepcopy(example("parallel", "input")["operands"][0])
    m["states"]["idle"]["vars"][0]["type"] = {"type": "DICT", "key": {"type": "NAME", "name": ["nat"]},
                                              "value": {"type": "TUPLE", "fst": {"type": "NAME", "name": ["nat"]},
                                                        "snd": {"type": "NAME", "name": ["nat list"]}}}
    return m


def twin_receives():
    """The parallel composition, synced on c, of L, which receives c as c?x and as c?y, each with a guard on what it
    receives, and R, which sends 1 on c: its two edges, one per receive of L, are written alike."""
    left = model([("p", State("P", None, []))], [("c", nat())], start("p", TRUE),
                 [edge([], "p", "p", "c?" + x, C("Recv", "c", x), ex(x + " > 0", prm=[x]), TRUE) for x in ("x", "y")], [])
    right = model([("r", State("R", None, []))], [("c", nat())], start("r", TRUE),
                  [edge([], "r", "r", "c!1", C("Send", "c", ex("1")), TRUE, TRUE)], [])
    return ir_json(ir.parallel(["c"], left, right)[1])


class RoundTripTest(unittest.TestCase):
    def test_reading_the_diagram_written_gives_back_the_ir_but_for_the_names_and_the_raw_text(self):
        for m in writable() + [twofold(m, "python") for m in writable()]:
            with self.subTest(states=list(m["states"]), langs=m["langs"]):
                self.assertEqual(without_names(read(write(m))), without_names(m))

    def test_a_start_edge_whose_posts_are_all_empty_is_written_without_a_label_and_read_back(self):
        for m in writable() + [twofold(m, "python") for m in writable()]:
            m = copy.deepcopy(m)
            m["start_edge"]["post"] = [""] * len(m["langs"])
            with self.subTest(states=list(m["states"]), langs=m["langs"]):
                text = write(m)
                self.assertIn("[*] --> " + m["start_edge"]["dst"] + "\n", text)
                self.assertEqual(without_names(read(text)), without_names(m))
                self.assertEqual(read(text)["start_edge"]["name"]["labels"], [])

    def test_an_empty_guard_and_post_that_nothing_follows_are_omitted_and_read_back_empty(self):
        for guard, post, written in [("", "", "{e} : isabelle: {v}\n"), ("g", "", "{e} : isabelle: {v} ; g\n"), ("", "p", "{e} : isabelle: {v} ;  ; p\n")]:
            m = copy.deepcopy(writable()[0])
            e = next(e for e in m["edges"] if e["pattern"]["type"] == "EVENT")
            e["guard"], e["post"] = [guard], [post]
            with self.subTest(guard=guard, post=post):
                text = write(m)
                self.assertIn(written.format(e=e["src"] + " --> " + e["dst"], v=e["pattern"]["name"]), text)
                self.assertEqual(without_names(read(text)), without_names(m))

    def with_regions(self, text):
        """text with two ignore regions after its CSDF-LANG line: one with lines the grammar refuses, one with an
        edge that the diagram does not have."""
        head, rest = text.split("\n", 2)[:2], text.split("\n", 2)[2]
        regions = ("' CSDF-IGNORE-BEGIN\nleft to right direction\n' CSDF-IGNORE-END\n"
                   "' CSDF-IGNORE-BEGIN\nIdle --> Idle : nonsense\n' CSDF-IGNORE-END\n")
        return "\n".join(head) + "\n" + regions + rest

    def test_a_blank_line_is_not_read(self):
        m = example("parallel", "output")
        head, rest = write(m).split("\n", 2)[:2], write(m).split("\n", 2)[2]
        self.assertEqual(without_names(read("\n".join(head) + "\n\n" + rest)), without_names(m))

    def test_the_lines_of_an_ignore_region_are_not_read(self):
        m = example("parallel", "output")
        self.assertEqual(without_names(read(self.with_regions(write(m)))), without_names(read(write(m))))

    def test_counterexample_a_region_closed_at_the_last_end_drops_what_lies_between_two_regions(self):
        text = write(example("parallel", "output"))
        lines = text.split("\n")
        between = ["' CSDF-IGNORE-BEGIN", "' CSDF-IGNORE-END"] + [lines[2]] + ["' CSDF-IGNORE-BEGIN", "' CSDF-IGNORE-END"]
        regioned = "\n".join(lines[:2] + between + lines[3:])
        self.assertEqual(without_names(read(regioned)), without_names(read(text)))
        greedy = "\n".join(lines[:2] + lines[3:])
        with self.assertRaises(KeyError):  # the state declared between the regions is gone
            read(greedy)

    def test_an_ignore_region_without_its_end_is_refused(self):
        text = write(example("parallel", "output"))
        lines = text.split("\n")
        with self.assertRaises(ReadError):
            read("\n".join(lines[:2] + ["' CSDF-IGNORE-BEGIN"] + lines[2:]))

    def test_the_edges_read_are_named_as_drawn(self):
        r = read(write(example("parallel", "output")))
        self.assertTrue(all(e["name"]["type"] == "WRITTEN" for e in [r["start_edge"]] + r["edges"] + r["end_edges"]))

    def test_edges_written_alike_are_written_once(self):
        self.assertEqual(write(twin_receives()).count("p__r --> p__r : isabelle: c!1 ; 1 > 0 \\<and> True ; "), 1)

    def test_reading_the_diagram_written_gives_back_the_ir_but_for_the_second_of_the_edges_written_alike(self):
        m = twin_receives()
        once = copy.deepcopy(m)
        once["edges"] = once["edges"][:1]
        self.assertEqual(len(m["edges"]), 2)
        self.assertEqual(without_names(read(write(m))), without_names(once))

    def test_counterexample_a_writer_that_writes_each_edge_gives_back_two_edges_of_one_name(self):
        with mock.patch.object(csdf_text, "written_once", lambda es, form: es):
            names = [json.dumps(e["name"], sort_keys=True) for e in read(write(twin_receives()))["edges"]]
        self.assertEqual(len(names), 2)
        self.assertEqual(len(set(names)), 1)

    def test_counterexample_a_writer_leaving_out_the_hints_loses_them(self):
        with mock.patch.object(csdf_text, "hint_lines", lambda e: []):
            m = hinted(example("parallel", "input")["operands"][0])
            self.assertNotEqual(without_names(read(write(m))), without_names(m))


class PromoteTest(unittest.TestCase):
    def test_the_examples_with_promotes_are_promotions(self):
        for m in promoting():
            with self.subTest(states=[i for i, s in m.ir_states]):
                self.assertEqual(ir.promote_all(m).tag, "Ok")

    def test_only_the_block_that_holds_the_local_diagram_has_a_body(self):
        text = write(ir_json(two_blocks()))
        self.assertIn('state "receipts" as runningReceipts <<promote>> {\n', text)
        self.assertIn('state "receipts" as pausedReceipts <<promote>>\n', text)

    def test_the_syncs_and_the_constrains_are_written_as_their_notes(self):
        text = write(ir_json(enclosed(synced())))
        self.assertIn("sync isabelle: accept : receipts, audits\n", text)
        self.assertIn("note bottom of runningReceipts\n    constrain isabelle: arrive?q ; q mod 10 = 0\n", text)

    def test_a_constrain_of_each_form_is_written_as_its_event(self):
        text = write(ir_json(constrained()))
        self.assertIn("note bottom of pausedReceipts\nconstrain isabelle: accept ; True\nconstrain isabelle: tau ; True\n"
                      "constrain isabelle: report?q ; q > 0\nconstrain isabelle: report.7 ; True\nend note\n", text)

    def test_a_constrain_reads_the_same_with_either_mark(self):
        text = write(ir_json(constrained()))
        self.assertIn("report?q", text)
        self.assertEqual(without_names(read(text.replace("report?q", "report!q"))), without_names(read(text)))

    def test_counterexample_a_writer_that_drops_the_body_of_a_promote_loses_its_local_diagram(self):
        with mock.patch.object(csdf_text, "local_of", lambda p: None):
            for m in map(ir_json, promoting()):
                with self.subTest(states=list(m["states"])):
                    self.assertNotEqual(without_names(read(write(m))), without_names(m))

    def test_counterexample_a_writer_that_writes_the_dictionaries_of_a_sync_out_of_order_swaps_them(self):
        backwards = lambda s: ", ".join(reversed(s["dicts"]))
        with mock.patch.object(csdf_text, "sync_dicts", backwards):
            for m in (ir_json(synced()), ir_json(enclosed(synced()))):
                with self.subTest(states=list(m["states"])):
                    self.assertNotEqual(without_names(read(write(m))), without_names(m))


def unprefixed_lines(m):
    """The diagram of m, of the one representation isabelle, with a line whose label loses the name of the
    representation: a pair of the line and the diagram, one per line with a label."""
    lines = write(m).splitlines()
    return [(x, "\n".join(lines[:i] + [x.replace("isabelle: ", "", 1)] + lines[i + 1:]) + "\n")
            for i, x in enumerate(lines) if "isabelle: " in x]


class TitleTest(unittest.TestCase):
    """The title of a diagram is the name of its IR (IR_COMMANDS_ja.md#csdfir)."""

    def test_the_title_is_written_and_read_back(self):
        m = {**example("parallel", "output"), "name": "SHOP"}
        self.assertTrue(write(m).startswith("@startuml SHOP\n"))
        self.assertEqual(read(write(m))["name"], "SHOP")

    def test_a_diagram_without_a_title_gives_an_ir_without_a_name(self):
        self.assertNotIn("name", read(write(example("parallel", "output"))))

    def test_counterexample_a_title_that_is_no_name_is_refused(self):
        body = write(example("parallel", "output"))[len("@startuml"):]
        for title in ("auto-generated-by: csdfparallel a.puml b.puml", "my shop", "1st", "../x", "自動販売機"):
            with self.subTest(title=title), self.assertRaises(ReadError):
                read("@startuml " + title + body)


class LanguageTest(unittest.TestCase):
    def test_a_diagram_of_one_representation_declares_it_and_prefixes_each_label(self):
        text = write(example("parallel", "output"))
        self.assertTrue(text.startswith("@startuml\n' CSDF-LANG isabelle\n"))
        self.assertIn(" : isabelle: ", text)

    def test_a_diagram_of_two_representations_declares_them_and_prefixes_each_label(self):
        text = write(twofold(example("parallel", "output"), "python"))
        self.assertIn("' CSDF-LANG isabelle python\n", text)
        self.assertIn(" : python: ", text)

    def test_the_reader_reads_the_languages_csdf_lang_declares(self):
        for m in (example("parallel", "output"), twofold(example("parallel", "output"), "python")):
            with self.subTest(langs=m["langs"]):
                self.assertEqual(read(write(m))["langs"], m["langs"])

    def test_the_reader_refuses_a_diagram_that_declares_no_csdf_lang(self):
        with self.assertRaises(ReadError):
            read(write(example("parallel", "output")).replace("' CSDF-LANG isabelle\n", ""))

    def test_the_reader_refuses_a_label_of_a_diagram_of_one_representation_without_its_name(self):
        pairs = [x for m in writable() for x in unprefixed_lines(m)]
        for kind in ("[*] --> ", " --> [*] : ", "channel ", "sync ", "constrain ", "Receipts : "):
            self.assertTrue(any(kind in line for line, text in pairs), kind)
        for line, text in pairs:
            with self.subTest(line=line), self.assertRaises(ReadError):
                read(text)

    def test_the_reader_refuses_csdf_lang_in_the_body_of_a_diagram(self):
        for m in (example("parallel", "output"), twofold(example("parallel", "output"), "python")):
            text = write(m).replace("@enduml", "' CSDF-LANG isabelle python\n@enduml")
            with self.subTest(langs=m["langs"]), self.assertRaises(ReadError):
                read(text)

    def test_counterexample_a_reader_that_lets_one_representation_omit_its_name_reads_the_name_into_the_post(self):
        m = example("parallel", "output")
        bare = "\n".join(x if x.startswith("[*] --> ") else x.replace("isabelle: ", "", 1) for x in write(m).split("\n"))
        with mock.patch.object(csdf_text, "PREFIX", "(?P<lang>)"), \
                mock.patch.object(csdf_text, "out_of_order", lambda langs, lang, done: None):
            self.assertEqual(read(bare)["start_edge"]["post"], ["isabelle: " + m["start_edge"]["post"][0]])

    def test_the_reader_refuses_a_label_prefixed_by_a_name_csdf_lang_does_not_declare(self):
        with self.assertRaises(ReadError):
            read(write(example("parallel", "output")).replace("' CSDF-LANG isabelle\n", "' CSDF-LANG en\n"))


def without_line(text, i):
    """The diagram text without its line i."""
    lines = text.splitlines()
    return "\n".join(lines[:i] + lines[i + 1:]) + "\n"


def twofold_promoting():
    """The diagrams of promoting() of two representations, isabelle and python: the local diagrams are written inline."""
    return [write(twofold(ir_json(m), "python")) for m in promoting()]


class DefinitionTest(unittest.TestCase):
    def test_each_declaration_of_an_inline_local_diagram_has_a_definition_of_each_representation_of_the_enclosing_one(self):
        for text in twofold_promoting():
            lines = text.splitlines()
            inside = [i for i, line in enumerate(lines) if line.startswith("  ") and ("python: " in line)]
            self.assertTrue(inside)
            for i in inside:
                with self.subTest(line=lines[i]), self.assertRaises(ReadError):
                    read(without_line(text, i))

    def test_the_definitions_of_a_declaration_come_in_the_order_of_csdf_lang(self):
        for text in twofold_promoting():
            lines = text.splitlines()
            for i in [i for i, line in enumerate(lines) if "python: " in line]:
                swapped = lines[:i - 1] + [lines[i], lines[i - 1]] + lines[i + 1:]
                with self.subTest(line=lines[i]), self.assertRaises(ReadError):
                    read("\n".join(swapped) + "\n")

    def test_counterexample_a_reader_that_takes_a_declaration_without_a_definition_drops_or_mixes_it(self):
        with mock.patch.object(csdf_text, "undefined", lambda b, n, pending: None), \
                mock.patch.object(csdf_text, "out_of_order", lambda langs, lang, done: None), \
                mock.patch.object(csdf_text, "unsound", lambda b: None):
            for text in twofold_promoting():
                lines = text.splitlines()
                last = max(i for i, line in enumerate(lines) if line.startswith("  ") and "python: " in line)
                with self.subTest(line=lines[last]):
                    try:
                        r = read(without_line(text, last))
                    except ReadError:
                        self.fail("read without the checks")
                    self.assertNotEqual(without_names(r), without_names(read(text)))


class SyncAgreementTest(unittest.TestCase):
    """The representations of a sync declaration name one channel and one list of dictionaries (condition 7 of the
    syntax of SYNTAX_ja.md): the reader refuses a sync whose representations differ."""
    LINE = "sync python: accept : receipts, audits\n"

    def text(self):
        text = write(twofold(ir_json(synced()), "python"))
        self.assertIn(self.LINE, text)
        return text

    def test_the_reader_refuses_a_sync_whose_representations_name_other_channels_or_dictionaries(self):
        for other in ("sync python: remove : receipts, audits\n", "sync python: accept : audits, receipts\n",
                      "sync python: accept : receipts\n"):
            with self.subTest(line=other), self.assertRaises(ReadError):
                read(self.text().replace(self.LINE, other))

    def test_counterexample_a_reader_that_compares_no_representations_of_a_sync_reads_the_first_alone(self):
        with mock.patch.object(csdf_text, "unlike", lambda done, sync: None):
            r = read(self.text().replace(self.LINE, "sync python: accept : audits, receipts\n"))
        self.assertEqual(without_names(r), without_names(read(self.text())))


class NameAgreementTest(unittest.TestCase):
    """The representations of a state variable declaration name one state variable, and the representations of a channel
    declaration name one channel (condition 6 of the syntax of SYNTAX_ja.md): the reader refuses a declaration whose
    representations name different ones."""
    RENAMES = (("channel isabelle: arrive : nat\n", "channel isabelle: depart : nat\n"),
               ("pending : isabelle: amount ; nat\n", "pending : isabelle: total ; nat\n"))

    def text(self):
        text = write(twofold(ir_json(synced()), "python"))
        for line, _ in self.RENAMES:
            self.assertIn(line, text)
        return text

    def test_the_reader_refuses_a_declaration_whose_representations_name_other_channels_or_state_variables(self):
        for line, other in self.RENAMES:
            with self.subTest(line=other), self.assertRaises(ReadError):
                read(self.text().replace(line, other))

    def test_counterexample_the_reader_reads_the_declaration_when_every_representation_names_the_other_one(self):
        for line, other in self.RENAMES:
            with self.subTest(line=other):
                text = self.text().replace(line, other).replace(line.replace("isabelle", "python"),
                                                                other.replace("isabelle", "python"))
                read(text.replace(": arrive?", ": depart?").replace(": arrive :", ": depart :"))


START = "[*] --> running : isabelle: receipts' = Map.empty\n"
GO = " : isabelle: go\n"
RECEIPTS = "running : isabelle: receipts ; dict ReceiptId (tuple state_id Receipt)\n"
# Changes of the diagram of the receipts that break a condition of the semantic analysis of SYNTAX_ja.md, with the
# invariants of the IR that the IR read without the condition breaks.
UNSOUND = {
    "an end edge of the state of a promote": (START, START + "running --> [*]\n", [10]),
    "an end edge of a state with another edge": (START, START + "other --> other" + GO + "other --> [*]\n", [10]),
    "an edge to a promote": (START, START + "running --> runningReceipts" + GO, [3]),
    "an edge from a promote": (START, START + "runningReceipts --> running" + GO, [3]),
    "a start edge to a promote": (START, START.replace("--> running", "--> runningReceipts"), [3]),
    "two state variables of one name": (RECEIPTS,
                                        RECEIPTS * 2, None),
    "two channels of one name": ("channel isabelle: arrive : nat\n", "channel isabelle: arrive : nat\n" * 2, None),
    "a channel not declared": ("    note as channels_runningReceipts\n    channel isabelle: arrive : nat\n    end note\n", "", [7]),
    "an event named as a channel": ("isabelle: accept ;", "isabelle: arrive ;", [7]),
    "a hidden event named as a channel": ("isabelle: accept ;", "isabelle: tau(arrive) ;", [7]),
    "a parent without the dictionary": ("running : isabelle: receipts ; ", "running : isabelle: others ; ", [9]),
    "a dictionary that is no dict": (RECEIPTS, "running : isabelle: receipts ; (ReceiptId, Receipt) map\n", [9]),
    "a dictionary of another key type": (RECEIPTS, RECEIPTS.replace("ReceiptId", "nat"), [9]),
    "a dictionary of another item type": (RECEIPTS, RECEIPTS.replace(" Receipt)", " nat)"), [9]),
    "a dictionary without the local state ID": (RECEIPTS, RECEIPTS.replace("(tuple state_id Receipt)", "Receipt"), [9]),
    "two promotes of one dictionary in one state": (
        "running : isabelle: receipts", 'AGAIN\nrunning : isabelle: receipts', [9]),
}


def unsound(old, new):
    text = write(ir_json(receipts()))
    if "AGAIN" in new:
        i = text.index('  state "receipts" as runningReceipts')
        return text[:i] + '  state "receipts" as again <<promote>>\n  again : isabelle: k ; ReceiptId ; Receipt\n' + text[i:]
    if "other -->" in new:
        text = text.replace('state "Running"', 'state "Other" as other\nstate "Running"')
    assert text.count(old) == 1, old
    return text.replace(old, new)


class SemanticConditionTest(unittest.TestCase):
    def test_the_reader_refuses_a_diagram_that_breaks_a_condition(self):
        for name, (old, new, _) in UNSOUND.items():
            with self.subTest(name), self.assertRaises(ReadError):
                read(unsound(old, new))

    def test_counterexample_a_reader_without_the_conditions_reads_an_ir_that_breaks_the_invariants(self):
        with mock.patch.object(csdf_text, "unsound", lambda b: None):
            for name, (old, new, broken) in UNSOUND.items():
                if broken is not None:
                    with self.subTest(name):
                        self.assertEqual(violations(read(unsound(old, new))), broken)

    def test_the_reader_refuses_a_state_variable_of_a_promote(self):
        text = write(ir_json(receipts())).replace("  runningReceipts : isabelle: k ;",
                                                     "  runningReceipts : isabelle: x ; nat\n  runningReceipts : isabelle: k ;")
        with self.assertRaises(ReadError):
            read(text)

    def test_the_reader_refuses_a_channel_without_a_type_and_a_channel_or_a_dictionary_of_a_reserved_name(self):
        text = write(ir_json(receipts()))
        for old, new in (("channel isabelle: arrive : nat", "channel isabelle: arrive"),
                         ("channel isabelle: arrive : nat", "channel isabelle: arrive : nat\n    channel isabelle: tau : nat"),
                         ("channel isabelle: arrive : nat", "channel isabelle: arrive : nat\n    channel isabelle: tick : nat"),
                         ('"receipts" as', '"tau" as'), ('"receipts" as', '"tick" as')):
            with self.subTest(new=new), self.assertRaises(ReadError):
                read(text.replace(old, new))


class InputTest(unittest.TestCase):
    """csdfir reads a text whose first character but blanks is { as JSON, a composition tree when it is an object with op
    at its top level and an IR otherwise, and any other text as a diagram."""
    TREE = os.path.join(VALIDATION, "..", "tutorial", "ja", "diagrams", "system.json")

    def test_the_kind_of_an_input_is_told_by_its_first_character_and_the_op_at_its_top_level(self):
        with open(self.TREE, encoding="utf-8") as f:
            tree = f.read()
        m = example("parallel", "output")
        for text, kind in ((write(m), "diagram"), (" \n" + json.dumps(m), "ir"), (json.dumps(m, indent=2), "ir"),
                           (tree, "tree"), ("\n" + tree, "tree")):
            with self.subTest(kind=kind, text=text[:20]):
                self.assertEqual(csdf_text.input_kind(text), kind)

    def test_no_ir_of_the_examples_has_op_at_its_top_level(self):
        for d in ("hide", "rename", "parallel", "promotion-single", "promotion-nested"):
            j = example(d, "input")
            for m in j.get("operands", [j.get("operand")]) + [example(d, "output")]:
                with self.subTest(example=d):
                    self.assertNotIn("op", m)

    def test_counterexample_a_reader_that_takes_every_json_for_a_tree_reads_an_ir_as_one(self):
        every_json = lambda text: "tree" if text.lstrip().startswith("{") else "diagram"
        text = json.dumps(example("parallel", "output"))
        self.assertNotEqual(every_json(text), csdf_text.input_kind(text))


class NestingTest(unittest.TestCase):
    def test_the_reader_refuses_a_state_declared_in_the_body_of_a_state(self):
        with self.assertRaises(ReadError):
            read(grouped_text())

    def test_counterexample_a_reader_that_takes_a_state_in_a_state_reads_an_ir_that_breaks_the_invariants(self):
        with mock.patch.object(csdf_text, "nested", lambda parent, promote: None):
            self.assertEqual(violations(read(grouped_text())), [2])


def local_of_receipts(m):
    return m["promotes"]["runningReceipts"]["ir"]


def startless():
    """The receipts whose local diagram has no start edge."""
    m = receipts()
    i, p = m.ir_promotes[0]
    return ir_json(replace(m, ir_promotes=[(i, replace(p, p_ir=replace(p.p_ir, l_starts=[])))]))


def tupled():
    """The receipts whose local diagram receives a tuple on arrive."""
    m = receipts()
    i, p = m.ir_promotes[0]
    chans = [("arrive", C("TyTuple", nat(), nat()))]
    return ir_json(replace(m, ir_promotes=[(i, replace(p, p_ir=replace(p.p_ir, l_channels=chans)))]))


def shapes_apart():
    """The coin box of two representations whose state variable n is nat in the first and a tuple in the second."""
    text = write(twofold(example("parallel", "input")["operands"][0], "python"))
    assert "idle : python: n ; nat" in text
    return text.replace("idle : python: n ; nat", "idle : python: n ; tuple nat nat")


def named_type(name):
    """The coin box whose state variable n has the type name name."""
    m = copy.deepcopy(example("parallel", "input")["operands"][0])
    m["states"]["idle"]["vars"][0]["type"] = {"type": "NAME", "name": [name]}
    return m


def with_text(m, f):
    """The IR JSON m, a copy, changed by f."""
    m = copy.deepcopy(m)
    f(m)
    return m


BROKEN_LINES = [("a post with a line feed", lambda m: m["start_edge"].update(post=["n' =\n0"])),
                ("a type with a carriage return", lambda m: m["states"]["idle"]["vars"][0].update(type={"type": "NAME", "name": ["na\rt"]})),
                ("a guard with a semicolon", lambda m: m["edges"][0]["guard"].__setitem__(0, "0 < x ; True")),
                ("a received identifier with a semicolon", lambda m: m["edges"][0]["pattern"].update(free_ident=["x ; y"]))]


class RefusalTest(unittest.TestCase):
    def test_the_writer_refuses_a_text_with_a_line_break_and_a_text_of_a_label_with_a_semicolon(self):
        for name, f in BROKEN_LINES:
            with self.subTest(text=name), self.assertRaises(WriteError):
                write(with_text(example("parallel", "input")["operands"][0], f))

    def test_counterexample_a_text_with_a_line_break_or_a_semicolon_written_reads_back_otherwise_or_not_at_all(self):
        with mock.patch.object(csdf_text, "refusal", lambda m: None):
            for name, f in BROKEN_LINES:
                m = with_text(example("parallel", "input")["operands"][0], f)
                with self.subTest(text=name):
                    try:
                        self.assertNotEqual(without_names(read(write(m))), without_names(m))
                    except ReadError:
                        pass

    def test_the_outputs_of_promotion_are_written_and_read_back(self):
        for d in ("promotion-single", "promotion-nested"):
            with self.subTest(example=d):
                m = example(d, "output")
                self.assertEqual(without_names(read(write(m))), without_names(m))

    def test_a_built_in_type_is_written_by_its_word_and_its_operands(self):
        self.assertIn("idle : isabelle: n ; dict nat (tuple nat (nat list))", write(built_in_typed()))

    def test_the_reader_refuses_representations_of_a_type_of_different_shapes(self):
        with self.assertRaises(ReadError):
            read(shapes_apart())

    def test_counterexample_a_reader_that_reads_the_shape_of_the_first_representation_takes_a_tuple_as_a_name(self):
        with mock.patch.object(csdf_text, "skeleton", lambda shape: "NAME"):
            t = read(shapes_apart())["states"]["idle"]["vars"][0]["type"]
        self.assertEqual(t["type"], "NAME")

    def test_the_writer_refuses_a_type_name_that_reads_back_as_another_type(self):
        for name in ("tuple nat nat", "dict nat (nat list)"):
            with self.subTest(name=name), self.assertRaises(WriteError):
                write(named_type(name))

    def test_counterexample_a_type_name_like_a_built_in_type_written_reads_back_as_another_type(self):
        with mock.patch.object(csdf_text, "refusal", lambda m: None):
            m = named_type("tuple nat nat")
            self.assertEqual(read(write(m))["states"]["idle"]["vars"][0]["type"]["type"], "TUPLE")

    def test_the_writer_refuses_what_the_lines_of_a_diagram_cannot_hold(self):
        for name, f in (("a quote in a state name", lambda m: m["states"]["running"].update(name='a"b')),
                        ("an empty state name", lambda m: m["states"]["running"].update(name="")),
                        ("an empty field", lambda m: local_of_receipts(m)["start_edges"][0]["pattern"].update(free_ident=[""])),
                        ("a state ID of two diagrams", lambda m: local_of_receipts(m)["states"].update(running=m["states"]["running"]))):
            m = ir_json(receipts())
            f(m)
            with self.subTest(name), self.assertRaises(WriteError):
                write(m)

    def test_the_writer_refuses_a_local_diagram_without_a_start_edge(self):
        with self.assertRaises(WriteError):
            write(startless())

    def test_counterexample_a_local_diagram_written_without_a_start_edge_is_no_diagram_to_read(self):
        with mock.patch.object(csdf_text, "refusal", lambda m: None), self.assertRaises(ReadError):
            read(write(startless()))

    def test_a_hidden_edge_is_written_with_its_original_event_and_read_back(self):
        m = example("hide", "output")
        self.assertIn("tau(vend)", write(m))
        self.assertEqual(without_names(read(write(m))), without_names(m))

    def hidden_send(self):
        """The hide example whose hidden edge is written tau(coin!f(n)): its original event pattern has a ) of its own."""
        return write(example("hide", "output")).replace("tau(vend) ;", "tau(coin!f(n)) ;")

    def test_the_original_event_pattern_of_tau_ends_before_the_last_character_of_the_event_pattern(self):
        hidden = read(self.hidden_send())["edges"][1]["pattern"]
        self.assertEqual(hidden, {"type": "TAU", "original": {"type": "SEND", "name": "coin", "expr": ["f(n)"]}})

    def test_counterexample_a_reader_that_closes_tau_at_its_first_parenthesis_misreads_the_original(self):
        def first_paren(texts):
            if all(t.startswith("tau(") for t in texts):
                return {"type": "TAU", "original": kept_event_of([t[len("tau("):t.index(")")] for t in texts])}
            return kept_event_of(texts)

        with mock.patch.object(csdf_text, "event_of", first_paren):
            hidden = read(self.hidden_send())["edges"][1]["pattern"]
        self.assertEqual(hidden["original"]["expr"], ["f(n"])

    def test_the_reader_refuses_an_event_or_a_channel_of_a_reserved_name(self):
        text = write(example("parallel", "output"))
        for pattern in ("tau.1", "tau?y", "tau!1", "tick", "tick.1", "tick?y", "tick!1", "tau(tau)", "tau(tick)", "tau(tick.1)"):
            with self.subTest(pattern=pattern), self.assertRaises(ReadError):
                read(text.replace(": isabelle: vend ;", ": isabelle: " + pattern + " ;"))

    def test_the_reader_refuses_an_id_of_other_letters_than_those_of_ascii(self):
        text = write(example("parallel", "output"))
        for old, new in (("idle__c0", "待機"), ("vend ;", "排出 ;"), ("channel isabelle: coin", "channel isabelle: 硬貨")):
            self.assertIn(old, text)
            with self.subTest(id=new), self.assertRaises(ReadError):
                read(text.replace(old, new))

    def test_the_display_name_of_a_state_has_any_letters(self):
        text = write(example("parallel", "output")).replace('"(Idle, C0)"', '"待機"')
        self.assertIn("待機", [s["name"] for s in read(text)["states"].values()])

    def test_the_reader_refuses_an_edge_to_a_state_its_diagram_does_not_declare(self):
        text = write(example("parallel", "output"))
        for old, new in (("idle__c1 --> done__c2 :", "idle__c1 --> nowhere :"), ("done__c2 --> [*]", "nowhere --> [*]")):
            with self.subTest(edge=new), self.assertRaises(ReadError):
                read(text.replace(old, new))

    def test_counterexample_a_reader_that_takes_an_undeclared_state_breaks_the_invariant_on_the_states_of_edges(self):
        text = write(example("parallel", "output")).replace("idle__c1 --> done__c2 :", "idle__c1 --> nowhere :")
        with mock.patch.object(csdf_text, "undeclared", lambda b: None):
            m = read(text)
        self.assertTrue(any(e["dst"] not in m["states"] for e in m["edges"]))

    def test_the_reader_refuses_a_constrain_on_a_state_that_is_no_promote(self):
        text = write(ir_json(constrained())).replace("note bottom of pausedReceipts", "note bottom of paused")
        with self.assertRaises(ReadError):
            read(text)

    def test_the_reader_refuses_a_promote_without_the_declaration_of_its_parameters(self):
        text = write(ir_json(constrained()))
        line = next(x for x in text.splitlines() if x.strip().startswith("pausedReceipts : "))
        with self.assertRaises(ReadError):
            read(text.replace(line + "\n", ""))

    def test_counterexample_an_event_named_tau_reads_back_as_the_internal_event(self):
        m = example("parallel", "output")
        e = next(e for e in m["edges"] if e["pattern"]["type"] == "EVENT")
        e["pattern"]["name"] = "tau"
        self.assertEqual(next(x for x in read(write(m))["edges"] if x["src"] == e["src"] and x["dst"] == e["dst"])
                         ["pattern"]["type"], "TAU")

    def test_counterexample_a_hidden_edge_written_as_tau_reads_back_without_its_original_event(self):
        m = example("hide", "output")
        with mock.patch.object(csdf_text, "event_text", lambda ev, i: "tau" if ev["type"] == "TAU" else kept(ev, i)):
            self.assertNotEqual(without_names(read(write(m))), without_names(m))


if __name__ == "__main__":
    unittest.main()
