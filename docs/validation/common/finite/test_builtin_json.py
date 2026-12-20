"""The JSON of the values of the builtin types (BUILTIN_ja.md#組み込み型の-json): deserializing the JSON of a value gives
the value back; a tuple is an array of its two values; a dict is an array of the pairs of its keys and values in the
ascending order of the RFC 8785 canonical JSON of the keys compared as UTF-16 code units, so that equal dicts have equal
JSON whatever the order their keys were put in; and a post has no JSON."""
import json
import os
import re
import unittest
from unittest import mock

import builtin_json
from builtin_json import canonical, to_json, from_json

INT, STR = "int", "str"
PAIR = ("tuple", INT, STR)
STOCK = ("dict", STR, INT)
GRID = ("dict", ("tuple", INT, INT), STR)
NESTED = ("dict", INT, ("dict", STR, ("tuple", STR, INT)))

SAMPLES = [(PAIR, (1, "a")), (STOCK, {}), (STOCK, {"b": 2, "a": 1}), (GRID, {(1, 2): "x", (1, 10): "y", (0, 9): "z"}),
           (NESTED, {10: {"q": ("pending", 3)}, 9: {}})]


def text(v, t):
    return json.dumps(to_json(v, t), ensure_ascii=False)


class BuiltinJsonTest(unittest.TestCase):
    def test_deserializing_the_json_of_a_value_gives_it_back(self):
        for t, v in SAMPLES:
            with self.subTest(value=v):
                self.assertEqual(from_json(json.loads(text(v, t)), t), v)

    def test_a_tuple_is_an_array_of_its_two_values(self):
        self.assertEqual(to_json((1, "a"), PAIR), [1, "a"])

    def test_a_dict_is_an_array_of_its_pairs_in_the_order_of_the_canonical_json_of_the_keys(self):
        self.assertEqual(to_json({9: {}, 10: {"q": ("pending", 3)}}, NESTED), [[10, [["q", ["pending", 3]]]], [9, []]])
        self.assertEqual(to_json({(1, 2): "x", (1, 10): "y", (0, 9): "z"}, GRID), [[[0, 9], "z"], [[1, 10], "y"], [[1, 2], "x"]])

    def test_the_keys_are_compared_as_utf16_code_units(self):
        self.assertEqual(to_json({"｡": 1, "\U0001f600": 2}, STOCK), [["\U0001f600", 2], ["｡", 1]])

    def test_equal_dicts_have_equal_json_whatever_the_order_their_keys_were_put_in(self):
        self.assertEqual(text({"a": 1, "b": 2}, STOCK), text({"b": 2, "a": 1}, STOCK))

    def test_the_canonical_json_sorts_the_members_of_an_object_by_utf16_code_units(self):
        self.assertEqual(canonical({"｡": 1, "\U0001f600": [True, None, "é"]}), '{"\U0001f600":[true,null,"é"],"｡":1}')

    def test_a_post_has_no_json(self):
        with self.assertRaises(ValueError):
            to_json([{"n": 1}], "post")

    def test_deserializing_an_array_with_two_pairs_of_one_key_is_an_error(self):
        for t, j in ((STOCK, [["a", 1], ["a", 2]]), (GRID, [[[0, 9], "z"], [[0, 9], "z"]])):
            with self.subTest(json=j), self.assertRaises(ValueError):
                from_json(j, t)

    def test_counterexample_a_deserialize_that_takes_two_pairs_of_one_key_loses_one_and_writes_back_another_json(self):
        j = [["a", 1], ["a", 2]]
        with mock.patch.object(builtin_json, "repeated", lambda pairs: False):
            self.assertNotEqual(to_json(from_json(j, STOCK), STOCK), j)

    def test_counterexample_a_dict_in_the_order_its_keys_were_put_in_gives_equal_dicts_unequal_json(self):
        with mock.patch.object(builtin_json, "ordered", lambda pairs: pairs):
            self.assertNotEqual(text({"a": 1, "b": 2}, STOCK), text({"b": 2, "a": 1}, STOCK))

    def test_counterexample_keys_compared_as_code_points_or_as_values_give_another_order(self):
        by_code_points = lambda pairs: sorted(pairs, key=lambda p: canonical(p[0]))
        by_values = lambda pairs: sorted(pairs, key=lambda p: p[0])
        for name, order, v, t in (("code points", by_code_points, {"｡": 1, "\U0001f600": 2}, STOCK),
                                  ("values", by_values, {9: {}, 10: {}}, NESTED)):
            with self.subTest(order=name), mock.patch.object(builtin_json, "ordered", order):
                wrong = to_json(v, t)
            self.assertNotEqual(wrong, to_json(v, t))


def trace_examples(doc):
    """The JSON of the events in the backquotes of the text doc, the names k, k2 and v of JSON values taken as 0."""
    return [re.sub(r"\b(k2|k|v)\b", "0", e) for e in re.findall(r'`(\{"type": "CHANNEL".*?\})`', doc)]


class TraceExampleTest(unittest.TestCase):
    PATH = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "DRIVER_JSON_ja.md")

    def test_the_events_of_the_trace_of_the_guard_judge_driver_are_json(self):
        with open(self.PATH, encoding="utf-8") as f:
            examples = trace_examples(f.read())
        self.assertEqual(len(examples), 2)
        for e in examples:
            with self.subTest(example=e):
                json.loads(e)

    def test_counterexample_a_tuple_written_in_parentheses_is_no_json(self):
        with self.assertRaises(json.JSONDecodeError):
            json.loads(trace_examples('`{"type": "CHANNEL", "name": "c", "value": (k, v)}`')[0])


if __name__ == "__main__":
    unittest.main()
