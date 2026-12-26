"""The edge names of a finite-mode model (names_distinct of Model_Spec)."""
import unittest

import load  # noqa: F401  (the import path)
from dataclasses import replace

import examples
from glue import interpret
from ir_examples import coin_box_py
from model import names_distinct


class NamesTest(unittest.TestCase):
    """names_distinct of Model_Spec: the name part names the start edge and the edges of the edge enumerator apart."""

    def test_the_examples_name_the_start_edge_and_the_edges_apart(self):
        for name in ("coin_box", "customer", "receipts", "shop"):
            with self.subTest(model=name):
                self.assertTrue(names_distinct(getattr(examples, name)))

    def test_the_model_of_an_ir_names_its_start_edge_by_the_name_of_the_ir_s_start_edge(self):
        ir_model = coin_box_py()
        m = interpret(ir_model, {"coin": [1, 2]})
        self.assertEqual(m.name(m.start_edge), repr(ir_model.ir_start.s_name))
        self.assertNotIn(m.start_edge, [e for _, e, _ in m.edges])
        self.assertTrue(names_distinct(m))

    def test_counterexample_a_start_edge_named_as_an_edge_breaks_names_distinct(self):
        m = examples.coin_box
        twin = replace(m, name=lambda e: m.name("e_coin") if e == m.start_edge else m.name(e))
        self.assertFalse(names_distinct(twin))


if __name__ == '__main__':
    unittest.main()
