"""The names and the shared event type of the models one emit request holds (GLUE_ja.md#emit), and the names the
commands give the IRs they write (IR_COMMANDS_ja.md).

Counterexamples: names compared with their case take two models that a file system without case writes to one file; a
name by the position alone names two models alike when a diagram has the title Model2; and a comparison of the channels
alone takes a channel that is another diagram's event, or the hidden event of its own diagram."""
import copy
import unittest

import load  # noqa: F401  (the import path)
from emit_request import event_type, model_names, output_name, refusal

RESERVED = ["Events", "Defs"]


def ir(name=None, channels=None, events=(), hidden=()):
    """An IR JSON of the channels {name: type name}, with an edge per event and per hidden event."""
    plain = lambda n: {"type": "EVENT", "name": n}
    patterns = [plain(n) for n in events] + [{"type": "TAU", "original": plain(n)} for n in hidden]
    m = {"langs": ["isabelle"], "promotes": {}, "syncs": [],
         "channels": {c: {"name": c, "field_type": {"type": "NAME", "name": [t]}} for c, t in (channels or {}).items()},
         "edges": [{"pattern": p} for p in patterns], "end_edges": []}
    return m if name is None else {**m, "name": name}


def request(*ms):
    return [(m, 0) for m in ms]


class NamesTest(unittest.TestCase):
    def test_the_title_names_the_model(self):
        self.assertEqual(model_names([ir("SPEC"), ir("IMPL")]), ["SPEC", "IMPL"])

    def test_a_model_without_a_title_is_model_alone_and_numbered_by_its_position_among_several(self):
        self.assertEqual(model_names([ir()]), ["Model"])
        self.assertEqual(model_names([ir(), ir()]), ["Model1", "Model2"])
        self.assertEqual(model_names([ir("SPEC"), ir()]), ["SPEC", "Model2"])

    def test_two_models_of_one_name_are_an_error_their_case_ignored(self):
        for a, b in (("SPEC", "SPEC"), ("Spec", "SPEC")):
            with self.subTest(names=(a, b)):
                self.assertEqual(refusal(request(ir(a), ir(b)), RESERVED), 5)

    def test_a_model_of_the_name_of_the_event_type_or_of_the_module_of_defs_is_an_error(self):
        for name in ("events", "DEFS"):
            with self.subTest(name=name):
                self.assertEqual(refusal(request(ir(name)), RESERVED), 5)

    def test_counterexample_a_title_that_is_the_number_of_another_model(self):
        self.assertEqual(refusal(request(ir("Model2"), ir()), RESERVED), 5)

    def test_counterexample_the_names_compared_with_their_case_differ(self):
        self.assertEqual(len(set(model_names([ir("Spec"), ir("SPEC")]))), 2)


class EventTypeTest(unittest.TestCase):
    def test_the_event_type_holds_the_events_and_the_channels_of_every_model(self):
        ms = request(ir("A", {"coin": "nat"}, events=["vend"]), ir("B", {"coin": "nat", "lamp": "bool"}, hidden=["reset"]))
        self.assertIsNone(refusal(ms, RESERVED))
        nat, boolean = {"type": "NAME", "name": "nat"}, {"type": "NAME", "name": "bool"}
        self.assertEqual(event_type(ms), {"vend": None, "reset": None, "coin": nat, "lamp": boolean})

    def test_a_channel_of_two_types_is_an_error(self):
        self.assertEqual(refusal(request(ir("A", {"c": "nat"}), ir("B", {"c": "bool"})), RESERVED), 6)

    def test_the_types_are_those_of_the_representation_each_model_is_emitted_in(self):
        a, b = ir("A", {"c": "nat"}), ir("B", {"c": "nat"})
        a, b = copy.deepcopy(a), copy.deepcopy(b)
        a["channels"]["c"]["field_type"]["name"] = ["int", "nat"]
        self.assertIsNone(refusal([(a, 1), (b, 0)], RESERVED))
        self.assertEqual(refusal([(a, 0), (b, 0)], RESERVED), 6)

    def test_a_channel_that_is_another_models_event_is_an_error(self):
        self.assertEqual(refusal(request(ir("A", {"c": "nat"}), ir("B", events=["c"])), RESERVED), 7)

    def test_counterexample_a_hidden_event_of_the_same_model_named_as_its_channel(self):
        m = ir("A", {"c": "nat"}, hidden=["c"])
        self.assertEqual(refusal(request(m), RESERVED), 7)


class OutputNameTest(unittest.TestCase):
    def test_one_input_keeps_its_name(self):
        self.assertEqual(output_name(["SPEC"]), "SPEC")
        self.assertIsNone(output_name([None]))

    def test_a_parallel_composition_names_its_operands_in_order(self):
        self.assertEqual(output_name(["A", "B"]), "parallel_A_with_B")
        self.assertEqual(output_name(["A", "B", "C"]), "parallel_A_with_B_with_C")

    def test_an_operand_without_a_name_leaves_the_output_without_one(self):
        self.assertIsNone(output_name(["A", None]))


if __name__ == "__main__":
    unittest.main()
