"""The invariants of the IR (INTERNAL_REPRESENTATION_ja.md#不変条件) hold on the JSON of the examples of the IR
operations, and each counterexample breaks the one invariant it is built to break."""
import copy
import json
import os
import unittest
from dataclasses import replace

from invariants import violations
import ir
from glue import model_json
from ir import C
from ir_examples import (VALIDATION, TRUE, edge, meter_py, promoting, tally_py)

EXAMPLES = ("hide", "rename", "parallel", "promotion-single", "promotion-nested")


def read(d, f):
    with open(os.path.join(VALIDATION, d, f), encoding="utf-8") as h:
        return json.load(h)


def operands(d):
    j = read(d, "input.json")
    return j["operands"] if "operands" in j else [j["operand"]]


def broken(d, f):
    """The first operand of the example d, changed by f."""
    m = copy.deepcopy(operands(d)[0])
    f(m)
    return m


def shelves(m):
    """The local model of the shelves of the nested example."""
    return m["promotes"]["runningShelves"]["model"]


def event_edge(m):
    """The first edge of the local diagram of the receipts."""
    return m["promotes"]["runningReceipts"]["model"]["edges"][0]


def boxes(m):
    """The local model of the boxes, nested in the shelves."""
    return shelves(m)["promotes"]["openBoxes"]["model"]


class InvariantTest(unittest.TestCase):
    def test_the_inputs_and_the_outputs_of_the_examples_satisfy_the_invariants(self):
        for d in EXAMPLES:
            for name, m in [("input", m) for m in operands(d)] + [("output", read(d, "output.json"))]:
                with self.subTest(example=d, json=name):
                    self.assertEqual(violations(m), [])

    def test_the_operations_keep_the_invariants(self):
        for k, m in enumerate(promoting()):
            with self.subTest(promoting=k):
                self.assertEqual(violations(model_json(m)), [])
                r = ir.promote(m)
                self.assertEqual((r.tag, violations(model_json(r[1]))), ("Ok", []))
        for sync in ([], ["coin"]):
            with self.subTest(sync=sync):
                r = ir.parallels(sync, tally_py(), [meter_py()])
                self.assertEqual((r.tag, violations(model_json(r[1]))), ("Ok", []))
                h = ir.hide(["coin"], r[1])
                self.assertEqual((h.tag, violations(model_json(h[1]))), ("Ok", []))
                n = ir.rename_events([("coin", "money"), ("reset", "clear")], h[1])
                self.assertEqual((n.tag, violations(model_json(n[1]))), ("Ok", []))

    def test_counterexample_an_edge_to_a_promote_state_promotes_to_an_edge_to_no_state(self):
        m = promoting()[0]
        to = replace(m, m_edges=[edge([], "running", "runningReceipts", "go", C("EvName", "go"), TRUE, TRUE)])
        self.assertEqual(violations(model_json(to)), [3])
        self.assertEqual(violations(model_json(ir.promote(to)[1])), [3])

    def test_counterexample_an_edge_that_moves_an_instance_of_no_dictionary_of_its_states(self):
        r = ir.promote(promoting()[0])[1]
        for path in ([], [("unheld", C("RecvVar", "k"))]):
            with self.subTest(path=path):
                e = r.m_edges[0]
                m = replace(r, m_edges=[replace(e, e_moves=[replace(e.e_moves[0], mv_path=path)])] + r.m_edges[1:])
                self.assertEqual(violations(model_json(m)), [11])

    def test_counterexample_a_repr_with_more_values_than_langs(self):
        m = broken("hide", lambda m: m["edges"][0]["guard"].append("True"))
        self.assertEqual(violations(m), [1])

    def test_counterexample_a_parent_that_no_state_of_the_model_has(self):
        m = broken("promotion-nested", lambda m: boxes(m)["states"]["stored"].update(parent="open"))
        self.assertEqual(violations(m), [2])

    def test_counterexample_a_state_in_a_state_that_is_no_promote_state(self):
        def grouped(m):
            m["states"]["grp"] = {"name": "Group", "parent": None, "vars": []}
            m["states"]["running"]["parent"] = "grp"
        self.assertEqual(violations(broken("promotion-nested", grouped)), [2])

    def test_counterexample_an_edge_to_a_state_that_no_state_of_the_model_has(self):
        m = broken("promotion-nested", lambda m: boxes(m)["start_edges"][0].update(dst="open"))
        self.assertEqual(violations(m), [3])

    def test_counterexample_a_promote_state_unlike_its_promote(self):
        for field, value in (("name", "Shelves"), ("parent", None), ("vars", [{"name": "n", "type": {"type": "NAME", "name": ["nat"]}}])):
            with self.subTest(field=field):
                m = broken("promotion-nested", lambda m: m["states"]["runningShelves"].update({field: value}))
                self.assertEqual(violations(m), [4])

    def test_counterexample_two_edges_of_one_name(self):
        def twin(m):
            es = m["promotes"]["runningReceipts"]["model"]["edges"]
            es[1]["name"] = copy.deepcopy(es[0]["name"])
        self.assertEqual(violations(broken("promotion-single", twin)), [5])

    def test_counterexample_two_edges_of_one_id_in_two_local_models(self):
        m = broken("promotion-nested", lambda m: boxes(m)["start_edges"][0].update(id=shelves(m)["start_edges"][0]["id"]))
        self.assertEqual(violations(m), [5])

    def test_counterexample_an_edge_of_a_promote_state(self):
        # promote removes the promote states: the edge would be left without its state.
        for name, f in (("start edge", lambda m: m["start_edge"].update(dst="runningReceipts")),
                        ("parent", lambda m: m["promotes"]["runningReceipts"].update(parent="runningReceipts"))):
            with self.subTest(end=name):
                self.assertIn(3, violations(broken("promotion-single", f)))

    def test_counterexample_no_representation(self):
        m = broken("hide", lambda m: m.update(langs=[]))
        self.assertIn(1, violations(m))

    def test_counterexample_a_name_that_is_no_identifier_or_is_tau(self):
        for name in ("c?x", "1st", "tau", "投入", "café"):
            with self.subTest(name=name):
                m = broken("promotion-single", lambda m: event_edge(m).update(pattern={"type": "EVENT", "name": name}))
                self.assertEqual(violations(m), [6])

    def test_counterexample_a_model_name_that_is_no_identifier(self):
        for name in ("a-b", "投入"):
            with self.subTest(name=name):
                self.assertEqual(violations(broken("promotion-single", lambda m: m.update(name=name))), [6])
        self.assertEqual(violations(broken("promotion-single", lambda m: m.update(name="tau"))), [])

    def test_counterexample_a_channel_undeclared_or_shared_with_an_event(self):
        patterns = ({"type": "RECV", "name": "undeclared", "free_ident": ["x"]},
                    {"type": "TAU", "original": {"type": "RECV", "name": "undeclared", "free_ident": ["x"]}})
        for p in patterns:
            with self.subTest(pattern=p["type"]):
                self.assertEqual(violations(broken("promotion-single", lambda m: event_edge(m).update(pattern=p))), [7])

        def shared(m):
            L = m["promotes"]["runningReceipts"]["model"]
            L["channels"]["e"] = {"name": "e", "field_type": {"type": "NAME", "name": ["nat"]}}
            event_edge(m).update(pattern={"type": "EVENT", "name": "e"})
        self.assertEqual(violations(broken("promotion-single", shared)), [7])

        def shared_hidden(m):
            shared(m)
            event_edge(m).update(pattern={"type": "TAU", "original": {"type": "EVENT", "name": "e"}})
        self.assertEqual(violations(broken("promotion-single", shared_hidden)), [7])

    def test_counterexample_a_channel_under_another_key(self):
        def renamed(m):
            m["channels"]["other"] = {"name": "c", "field_type": {"type": "NAME", "name": ["nat"]}}
        self.assertEqual(violations(broken("hide", renamed)), [7])

    def test_counterexample_two_state_variables_of_one_name_in_a_state(self):
        m = broken("promotion-single", lambda m: m["states"]["running"]["vars"].append(m["states"]["running"]["vars"][0]))
        self.assertEqual(violations(m), [8])

    def test_counterexample_a_parent_without_its_dictionary(self):
        m = broken("promotion-single", lambda m: m["states"]["running"].update(vars=[]))
        self.assertEqual(violations(m), [9])

    def test_counterexample_two_promotes_of_one_dictionary_in_one_state(self):
        def twin(m):
            m["states"]["again"] = copy.deepcopy(m["states"]["runningReceipts"])
            m["promotes"]["again"] = {**m["promotes"]["runningReceipts"], "model": None, "constrains": []}
        self.assertEqual(violations(broken("promotion-single", twin)), [9])

    def test_counterexample_an_end_edge_of_a_state_with_another_edge_or_a_promote(self):
        def ended(src):
            return lambda m: m["end_edges"].append({"type": "END_EDGE", "id": "tt", "src": src, "pattern": {"type": "TICK"},
                                                    "name": {"type": "WRITTEN", "scope": [], "src": src, "labels": [], "dst": "[*]"}})
        self.assertEqual(violations(broken("promotion-single", ended("running"))), [10])
        self.assertEqual(violations(broken("hide", lambda m: ended(m["edges"][0]["src"])(m))), [10])

    def test_a_text_with_a_line_break_or_a_semicolon_breaks_no_invariant_the_diagram_writer_refuses_it(self):
        for name, f in (("line break", lambda m: m["start_edge"].update(post=["n' =\n0"])),
                        ("semicolon", lambda m: m["edges"][1]["guard"].__setitem__(0, "2 <= n ; True"))):
            with self.subTest(text=name):
                self.assertEqual(violations(broken("hide", f)), [])


if __name__ == "__main__":
    unittest.main()
