"""The diagram as csdfpromote -format json prints it: states, edges with their events, and
clauses as formulas."""
import json
import re
import unittest
from pathlib import Path

from csdfbmc.model import any_value_of, Atom, Bound, Builtin, Diagram, Exists, Free, Index, observed_by_state
from csdfbmc.tests import fixture
from csdfbmc.tests.fixture import continues_name, atom, builtin, diagram, edge, end, exists, family, idx

ROOT = Path(__file__).resolve().parents[2]


class DiagramTest(unittest.TestCase):
    def test_reads_the_variables_a_pass_removed_from_its_annotation(self):
        # Setup
        doc = {**diagram({"s0": ["n"]}, "s0"), "annotations": {"csdfirbmcshrink": {"removed": ["k"]}, "other": {"x": 1}}}

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        self.assertEqual({"csdfirbmcshrink": ["k"]}, d.removed())

    def test_reads_the_independence_a_pass_annotates(self):
        tests = {
            "a pass's": ({"csdfirbmcshrink": {"independent": {"open": {"tickets": {"0": "id", "3": "id"}}}}},
                         {"open": {"tickets": {0: "id", 3: "id"}}}),
            "a pass finding none": ({"csdfirbmcshrink": {"independent": {}}}, {}),
            "none": ({"csdfirbmcshrink": {"removed": []}}, None),
        }
        for name, (annotations, want) in tests.items():
            with self.subTest(name):
                # Setup
                doc = {**diagram({"s0": ["n"]}, "s0"), "annotations": annotations}

                # Execute
                got = Diagram.from_json(doc).independent()

                # Assert
                self.assertEqual(want, got)

    def test_refuses_an_independence_it_cannot_read(self):
        tests = {
            "an edge not an index": ({"p": {"independent": {"s": {"m": {"x": "id"}}}}}, "names the edge 'x', which is no index"),
            "two passes saying it": ({"p": {"independent": {}}, "q": {"independent": {}}}, "the annotations p and q both say the independence"),
        }
        for name, (annotations, want) in tests.items():
            with self.subTest(name):
                # Setup
                doc = {**diagram({"s0": ["n"]}, "s0"), "annotations": annotations}

                # Execute, Assert
                with self.assertRaisesRegex(ValueError, want):
                    Diagram.from_json(doc).independent()

    def test_reads_states_edges_and_their_clauses(self):
        # Setup
        doc = diagram({"s0": ["n"], "s1": []}, "s0", init_post=[atom("$n' == 0")],
                      edges=[edge("s0", "s1", "c?x!n", guard=[atom("$x > $n")],
                                  post=[exists("T", builtin("at", idx("m'", fixture.bound(0)), state="open")),
                                        builtin("at", idx("m'", "x"), states=["open", "shut"])], drawn=[("d.puml", 4)])],
                      ends=[end("s1", drawn=[("d.puml", 6)])])

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        e = d.edges[0]
        self.assertEqual(("s0", ("n",), "s0"), (d.states[0], d.vars["s0"], d.start))
        self.assertEqual(("c", (("?", "x"), ("!", "n")), "c?x!n", (("d.puml", 4),)), (e.name, e.fields, e.event, e.drawn))
        self.assertEqual(("x",), e.params)
        self.assertEqual(("n",), e.sent)
        self.assertEqual(Atom(text=("", " > ", ""), holes=(0, 1), primed=(False, False), function="$_0 > $_1",
                              args=(Free("x"), Free("n"))), e.guard[0])
        self.assertEqual(Exists("T", (Builtin("at", (Index(Free("m", True), Bound(0)),), ("open",)),)), e.post[0])
        self.assertEqual(Builtin("at", (Index(Free("m", True), Free("x")),), ("open", "shut")), e.post[1])
        self.assertEqual(("s1", (("d.puml", 6),)), (d.ends[0].src, d.ends[0].drawn))

    def test_reads_an_atom_of_hinted_holes_as_the_atom_without_its_hints(self):
        # Setup
        hinted = dict(atom("$x > $n"), hints=["y", ""])
        doc = diagram({"s0": ["n"]}, "s0", init_post=[atom("$n' == 0")],
                      edges=[edge("s0", "s0", "c?x", guard=[hinted])])

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        self.assertEqual(Atom(text=("", " > ", ""), holes=(0, 1), primed=(False, False), function="$_0 > $_1",
                              args=(Free("x"), Free("n"))), d.edges[0].guard[0])

    def test_reads_a_hinted_exists_as_the_exists_without_its_hint(self):
        # Setup
        hinted = dict(exists("T", builtin("at", idx("m'", fixture.bound(0)), state="open")), hint="y")
        doc = diagram({"s0": ["n"]}, "s0", init_post=[atom("$n' == 0")],
                      edges=[edge("s0", "s0", "c", post=[hinted])])

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        self.assertEqual(Exists("T", (Builtin("at", (Index(Free("m", True), Bound(0)),), ("open",)),)), d.edges[0].post[0])

    def test_reads_an_any_as_the_variable_after_the_step_and_its_type(self):
        # Setup
        doc = diagram({"s0": ["n"]}, "s0", init_post=[atom("$n' == 0")],
                      edges=[edge("s0", "s0", "c", post=[{"kind": "any_value", "var": {"kind": "free", "name": "n", "primed": True}, "type": "N"}])],
                      types={"n": "N"})

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        self.assertEqual(any_value_of(Free("n", True), "N"), d.edges[0].post[0])

    def test_reads_the_local_states_of_each_family(self):
        # Setup
        doc = diagram({"G": ["m"]}, "G", families=[family("m", "none", {"none": [], "open": ["cnt", "tag"]}, key="key")])

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        f = d.families["m"]
        self.assertEqual(("key", "none", ("none", "open"), {"none": (), "open": ("cnt", "tag")}), (f.key, f.init, f.states, f.vars))

    def test_reads_the_blocks_and_labels_of_each_family(self):
        # Setup
        doc = diagram({"G": ["m"]}, "G", families=[family("m", "none", {"none": [], "open": []}, blocks={"G": "GM"}, labels={"open": "開いている"})])

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        f = d.families["m"]
        self.assertEqual(({"G": "GM"}, {"open": "開いている"}), (dict(f.blocks), dict(f.labels)))

    def test_reads_the_observation_of_each_family(self):
        # Setup
        observing = dict(family("m", "none", {"none": [], "open": ["cnt", "tag"]}),
                         observes=[{"view": "live", "states": ["open"]}, {"var": "cnt"}, {"view": "gone", "states": []}])
        doc = diagram({"G": ["m", "n"]}, "G", families=[observing, family("n", "nil", {"nil": []})])

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        self.assertEqual(((("live", ("open",)), ("cnt", None), ("gone", ())), None),
                         (d.families["m"].observes, d.families["n"].observes))
        seen = observed_by_state(d.families)
        self.assertEqual((frozenset({"cnt"}), frozenset({"live"}), frozenset({"live", "gone"})),
                         (seen["open"].fields, seen["open"].at, seen["open"].views))
        self.assertEqual((None, frozenset(), frozenset()), (seen["nil"].fields, seen["nil"].at, seen["nil"].views))

    def test_reads_the_observation_of_the_diagram(self):
        # Setup
        doc = dict(diagram({"a": ["x"]}, "a"), observes=[{"view": "live", "states": ["a"]}, {"var": "x"}])

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        self.assertEqual((("live", ("a",)), ("x", None)), d.observes)

    def test_reads_the_declared_types(self):
        # Setup
        doc = diagram({"G": ["m", "n"]}, "G", edges=[edge("G", "G", "put?k!n")], types={"m": "K ⇸ V", "n": "N"},
                      families=[family("m", "none", {"none": [], "open": ["cnt"]}, key_type="K", types={"cnt": "any"})])

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        self.assertEqual(({"m": "K ⇸ V", "n": "N"}, {"put": ("k", "N")}, "K", {"cnt": "any"}),
                         (d.types, d.channels, d.families["m"].key_type, dict(d.families["m"].types)))

    def test_refuses_what_the_types_do_not_declare(self):
        tests = {
            "a variable of no type": (dict(diagram({"G": []}, "G"), vars={"G": [{"name": "n", "type": ""}]}), "the variable n has no type"),
            "a variable of two types": (dict(diagram({"G": [], "H": []}, "G"), vars={"G": [{"name": "n", "type": "N"}], "H": [{"name": "n", "type": "M"}]}),
                                        "the variable n is declared of the type N and of the type M"),
            "an undeclared channel with fields": (diagram({"G": []}, "G", edges=[edge("G", "G", "put?k")], channels={}),
                                                  "the channel put carries fields, and the diagram declares no types of them"),
            "an event of another number of fields": (diagram({"G": []}, "G", edges=[edge("G", "G", "put?k")], channels={"put": []}),
                                                     "1 fields, but the channel put is declared with 0"),
        }
        for name, (doc, said) in tests.items():
            with self.subTest(name):
                # Execute, Assert
                with self.assertRaisesRegex(ValueError, said):
                    Diagram.from_json(doc)

    def test_refuses_an_event_that_repeats_a_field_name(self):
        for event in ("put?k!k", "put?k?k", "put!k!k"):
            with self.subTest(event):
                # Setup
                doc = diagram({"G": []}, "G", edges=[edge("G", "G", event)], channels={"put": ["K", "K"]})

                # Execute, Assert
                with self.assertRaisesRegex(ValueError, re.escape(event) + r".* repeats the field k"):
                    Diagram.from_json(doc)

    def test_refuses_families_that_do_not_fit_the_diagram(self):
        at = lambda state: edge("G", "G", "c?k", post=[builtin("frame", "m'", "m", "k"), builtin("at", idx("m'", "k"), state=state)])
        at_any = lambda *states: edge("G", "G", "c?k", post=[builtin("frame", "m'", "m", "k"), builtin("at", idx("m'", "k"), states=list(states))])
        tests = {
            "a family of a map no state holds": (diagram({"G": []}, "G", families=[family("m", "none", {"none": []})]),
                                                 "m is no variable of any state"),
            "two families of one map": (diagram({"G": ["m"]}, "G", families=[family("m", "none", {"none": []})] * 2),
                                        "two families of m"),
            "a start state that is none of its states": (diagram({"G": ["m"]}, "G", families=[family("m", "gone", {"none": []})]),
                                                         "its start state gone is none of its states"),
            "a start state that holds variables": (diagram({"G": ["m"]}, "G", families=[family("m", "none", {"none": ["cnt"]})]),
                                                   "its start state none, which is absence, holds variables"),
            "variables of a state not its own": (diagram({"G": ["m"]}, "G", families=[dict(family("m", "none", {"none": []}), vars={"none": [], "x": []})]),
                                                 "its variables are of the states"),
            "a family without its key": (diagram({"G": ["m"]}, "G", families=[{k: v for k, v in family("m", "none", {"none": []}).items() if k != "key"}]),
                                         "lacks \\['key'\\]"),
            "a key that names nothing": (diagram({"G": ["m"]}, "G", families=[family("m", "none", {"none": []}, key="")]),
                                         "no key names the IDs of its map"),
            "a key a family does not have": (diagram({"G": ["m"]}, "G", families=[dict(family("m", "none", {"none": []}), ids="k")]),
                                             "keys it does not read, \\['ids'\\]"),
            "IDs of no type": (diagram({"G": ["m"]}, "G", families=[family("m", "none", {"none": []}, key_type="")]),
                               "its IDs have no type"),
            "@at of a state of no family's": (diagram({"G": ["m"]}, "G", edges=[at("shut")], families=[family("m", "none", {"none": [], "open": []})]),
                                              "@at\\(m'\\[…\\], shut\\), but shut is no state of the family of m"),
            "@at of the start state, which is absence": (diagram({"G": ["m"]}, "G", edges=[at("none")],
                                                                 families=[family("m", "none", {"none": [], "open": []})]),
                                                         "none is the start state of the family of m, which is absence; say @notin"),
            "@at over several states, one of no family's": (diagram({"G": ["m"]}, "G", edges=[at_any("open", "shut")], families=[family("m", "none", {"none": [], "open": []})]),
                                                            "@at\\(m'\\[…\\], open, shut\\), but shut is no state of the family of m"),
            "@at over a state listed twice": (diagram({"G": ["m"]}, "G", edges=[at_any("open", "open")], families=[family("m", "none", {"none": [], "open": []})]),
                                              "@at\\(m'\\[…\\], open, open\\): the state open twice"),
        }
        for name, (doc, said) in tests.items():
            with self.subTest(name):
                # Execute, Assert
                with self.assertRaisesRegex(ValueError, said):
                    Diagram.from_json(doc)

    def test_refuses_what_it_cannot_read(self):
        tests = {
            "another version": (lambda d: d.update(version=1), "version 1"),
            "a conjunct of an unknown kind": (lambda d: d["init_post"].append({"kind": "or"}), "kind 'or'"),
            "a term of an unknown kind": (lambda d: d["init_post"].append(builtin("empty", {"kind": "var"})), "kind 'var'"),
            "an unknown key": (lambda d: d.update(promotes=[]), "keys it does not read, \\['promotes'\\]"),
            "a missing key": (lambda d: d.pop("labels"), "lacks \\['labels'\\]"),
            "an @at with both a state and states": (lambda d: d["init_post"].append(builtin("at", "t'", state="A", states=["A", "B"])),
                                                    "both a state and states"),
            "an @at with an empty state and states": (lambda d: d["init_post"].append(builtin("at", "t'", state="", states=["A", "B"])),
                                                      "both a state and states"),
            "an @at with an empty state": (lambda d: d["init_post"].append(builtin("at", "t'", state="")), "whose state is empty"),
            "an @at with states of one": (lambda d: d["init_post"].append(builtin("at", "t'", states=["A"])), "states of 1, not 2 or more"),
            "an @at with neither a state nor states": (lambda d: d["init_post"].append(builtin("at", "t'")), "@at: no state"),
            "an @at with no states": (lambda d: d["init_post"].append(builtin("at", "t'", states=[])), "states of 0, not 2 or more"),
            "a key of another kind": (lambda d: d["init_post"].append(dict(builtin("empty", "m'"), type="T")), "keys it does not read, \\['type'\\]"),
        }
        for name, (edit, said) in tests.items():
            with self.subTest(name):
                # Setup
                doc = diagram({"s0": []}, "s0")
                edit(doc)

                # Execute, Assert
                with self.assertRaisesRegex(ValueError, said):
                    Diagram.from_json(doc)


class InputsTest(unittest.TestCase):
    """@inputs(F; a…; f…): the input function F gives the received fields f
    from the inputs a (docs/NEXT_STATE_FUNCTIONS.md, Input functions)."""

    def test_reads_the_function_its_inputs_and_its_fields(self):
        # Setup
        doc = diagram({"s0": ["n"]}, "s0", edges=[edge("s0", "s0", "c?x?y", guard=[fixture.inputs("F", ["n"], ["y", "x"])])],
                      types={"n": "N"}, channels={"c": ["X", "Y"]})

        # Execute
        d = Diagram.from_json(doc)

        # Assert
        b = d.edges[0].guard[0]
        self.assertEqual(Builtin("inputs", (Free("n"), Free("y"), Free("x")), function="F", inputs=1), b)
        self.assertEqual(((Free("n"),), (Free("y"), Free("x"))), (b.ins, b.outs))

    def test_refuses_what_an_input_function_cannot_give(self):
        tests = {
            "a field the edge sends": ("c!x", fixture.inputs("F", ["n"], ["x"]),
                                       "the input function F gives the field x of the channel c, which another process sends"),
            "a name no field of the event": ("c?x", fixture.inputs("F", ["n"], ["z"]),
                                             "the input function F gives z, which is no field of the event"),
            "no field": ("c?x", dict(fixture.inputs("F", ["n"], []), inputs=1), "@inputs of F gives no field"),
            "a field its inputs read": ("c?x?y", fixture.inputs("F", ["y"], ["x", "y"]),
                                        "the inputs of the input function F read y, which the input function F gives"),
            "a function on another builtin": ("c?x", dict(builtin("eq", "x", "n"), function="F"), "@eq takes no function"),
        }
        for name, (event, conjuncts, said) in tests.items():
            with self.subTest(name):
                # Setup
                conjuncts = conjuncts if isinstance(conjuncts, list) else [conjuncts]
                doc = diagram({"s0": ["n"]}, "s0", edges=[edge("s0", "s0", event, guard=conjuncts)], types={"n": "N"}, channels={"c": ["X"] * len(re.findall("[?!]", event))})

                # Execute, Assert
                with self.assertRaisesRegex(ValueError, re.escape(said)):
                    Diagram.from_json(doc)


class FixtureTest(unittest.TestCase):
    """The diagrams the tests write by hand are those csdfpromote -format json prints."""

    def test_an_atom_is_written_as_csdfpromote_writes_it(self):
        # Setup
        atoms = []
        for name in ("printer_formal.json", "printer_retry_formal.json"):
            printed = json.loads((ROOT / "examples" / "csdfirbmc" / name).read_text(encoding="utf-8"))
            atoms += [c for e in printed["edges"] for c in e["guard"] + e["post"] if c["kind"] == "atom"]
        self.assertGreater(len(atoms), 10)

        for a in atoms:
            with self.subTest(a["function"]):
                # Execute
                written = atom(a["pieces"][0] + "".join(_hole(a["args"][h], p) + p for h, p in zip(a["holes"], a["pieces"][1:])))

                # Assert
                self.assertEqual(a, written)


def _hole(t, after):
    """The hole of t as a test writes it, ended by a space where the text
    after it could continue its name."""
    return "$" + t["name"] + ("'" if t.get("primed") else "") + (" " if after and continues_name(after[0]) else "")




class LiteralTest(unittest.TestCase):
    def test_negative_zero_is_read_as_zero(self):
        from csdfbmc.model import term_of
        for name, value, text in [("a float", -0.0, "0.0"), ("in an array", [1, -0.0], "[1,0.0]")]:
            with self.subTest(name):
                got = term_of({"kind": "lit", "value": value}).text
                self.assertEqual(text, got)

    def test_a_literal_that_is_no_value_is_refused(self):
        from csdfbmc.model import term_of
        for name, value, said in [("null", None, "null"), ("infinity", float("inf"), "not finite"),
                                  ("a lone surrogate", "\ud800", "lone surrogate")]:
            with self.subTest(name), self.assertRaisesRegex(ValueError, said):
                term_of({"kind": "lit", "value": value})


if __name__ == "__main__":
    unittest.main()
