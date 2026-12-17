"""The invariants of the IR (INTERNAL_REPRESENTATION_ja.md#不変条件) hold on the JSON of the examples of the IR
operations, and each counterexample breaks the one invariant it is built to break."""
import copy
import json
import os
import unittest

from invariants import violations
from ir_examples import VALIDATION

EXAMPLES = ("hide", "parallel", "promotion-single", "promotion-nested")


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


def boxes(m):
    """The local model of the boxes, nested in the shelves."""
    return shelves(m)["promotes"]["openBoxes"]["model"]


class InvariantTest(unittest.TestCase):
    def test_the_inputs_and_the_outputs_of_the_examples_satisfy_the_invariants(self):
        for d in EXAMPLES:
            for name, m in [("input", m) for m in operands(d)] + [("output", read(d, "output.json"))]:
                with self.subTest(example=d, json=name):
                    self.assertEqual(violations(m), [])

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
        for field, value in (("name", "Shelves"), ("parent", None), ("vars", [{"name": "n", "type": ["nat"]}])):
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

    def test_counterexample_a_text_with_a_line_break(self):
        for text in ("n' = 0\n", "n' =\r0"):
            with self.subTest(text=text):
                m = broken("hide", lambda m: m["start_edge"].update(post=[text]))
                self.assertEqual(violations(m), [6])

    def test_counterexample_a_text_of_a_label_with_a_semicolon(self):
        m = broken("hide", lambda m: m["edges"][1]["guard"].__setitem__(0, "2 <= n ; True"))
        self.assertEqual(violations(m), [7])


if __name__ == "__main__":
    unittest.main()
