"""The accessors of the state variables and of the dictionaries (model_vars and model_finite_vars of Model_Spec) that the
models give, with the counterexamples of Model_Examples."""
import unittest
from dataclasses import replace
from itertools import product

import load  # noqa: F401  (the import path)
import examples
import ir
from glue import interpret, lts
from ir_examples import coin_box_py, receipts_py

INPUTS = {"arrive": [(1, 10), (2, 20)], "accept": [(1, 10), (2, 20)], "rs": [1, 2], "coin": [1, 2]}


def models():
    """The models of the examples and of the IRs, one of a dictionary beside another diagram included."""
    promoted = ir.promote_all(receipts_py())[1]
    return {**{n: getattr(examples, n) for n in ("coin_box", "customer", "receipts", "shop")},
            "promoted": interpret(promoted, INPUTS), "coin_box of an IR": interpret(coin_box_py(), INPUTS),
            "beside": interpret(ir.parallel([], promoted, coin_box_py())[1], INPUTS)}


def states_of(m, most=40):
    init, steps = lts(m)
    return sorted(init | {s for _, _, s in steps if s is not None}, key=repr)[:most]


def with_entry(m, x, k, y, s, s2):
    """Model_Spec's with_entry."""
    a, b = m.var_of(s), m.var_of(s2)
    if m.state_id(s) != m.state_id(s2) or a.keys() != b.keys() or x not in a or any(a[z] != b[z] for z in a if z != x):
        return False
    d, d2 = m.dict_of(a[x]), m.dict_of(b[x])
    return d is not None and d2 is not None and d2 == {**{j: z for j, z in d.items() if j != k}, **({} if y is None else {k: y})}


def faults(m):
    """What the model breaks of Model_Spec's conditions on the accessors, among the states it reaches."""
    states, out = states_of(m), []
    for s, s2 in product(states, states):
        if s != s2 and m.state_id(s) == m.state_id(s2) and m.var_of(s) == m.var_of(s2):
            out.append(("vars_determine", s, s2))
    ds = [(x, m.dict_of(v)) for s in states for x, v in m.var_of(s).items() if m.dict_of(v) is not None]
    ks = list(dict.fromkeys(k for _, d in ds for k in d)) or [(0, "no key")]
    ys = [None] + list(dict.fromkeys(y for _, d in ds for y in d.values()))
    for s in states:
        if len(set(m.vars(s))) != len(m.vars(s)) or set(m.vars(s)) != m.var_of(s).keys():
            out.append(("vars_all", s))
        for x, v in m.var_of(s).items():
            if m.dict_of(v) is not None and (len(set(m.keys(v))) != len(m.keys(v)) or set(m.keys(v)) != m.dict_of(v).keys()):
                out.append(("keys_all", s, x))
        for x, k, y in product(m.vars(s), ks, ys):
            s2 = m.put_entry(x, k, y, s)
            if s2 is not None and not with_entry(m, x, k, y, s, s2):
                out.append(("put_entry_iff", x, k, y, s))
            if s2 is None and any(with_entry(m, x, k, y, s, z) for z in states):
                out.append(("put_entry_iff, none", x, k, y, s))
    return out


class AccessorsTest(unittest.TestCase):
    def test_the_models_meet_the_conditions(self):
        for name, m in models().items():
            with self.subTest(model=name):
                self.assertEqual(faults(m), [])

    def test_the_dictionaries_and_the_local_states_of_the_receipts_are_found(self):
        for name in ("receipts", "promoted"):
            m, x = models()[name], "rs"
            [s0] = m.init()
            s = m.put_entry(x, 1, next(y for s in states_of(m) for y in m.dict_of(m.var_of(s)[x]).values()), s0)
            self.assertEqual(m.keys(m.var_of(s)[x]), [1])
            self.assertIn(m.local_id(m.dict_of(m.var_of(s)[x])[1]), ("pending", "accepted"))
            self.assertEqual(m.put_entry(x, 1, None, s), s0)

    def test_a_value_that_is_no_dictionary_has_no_entries(self):
        self.assertIsNone(examples.coin_box.dict_of(0))
        self.assertIsNone(examples.coin_box.put_entry("n", 1, 2, ("Idle", 0)))

    def test_counterexample_an_accessor_that_reads_no_variable_does_not_determine_the_state(self):
        self.assertIn("vars_determine", {f[0] for f in faults(replace(examples.coin_box, var_of=lambda s: {}))})

    def test_counterexample_a_setter_that_drops_the_other_entries_changes_more_than_one(self):
        m = examples.receipts
        self.assertIn("put_entry_iff", {f[0] for f in faults(replace(
            m, put_entry=lambda x, k, y, s: ("G", () if y is None else ((k, y),))))})

    def test_counterexample_a_setter_that_gives_no_state_misses_one_there_is(self):
        self.assertIn("put_entry_iff, none", {f[0] for f in faults(replace(examples.receipts, put_entry=lambda x, k, y, s: None))})


if __name__ == "__main__":
    unittest.main()
