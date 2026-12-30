"""The check check-equality of the bounded model checker (DRIVER_ja.md): built with it, the driver stops with status 4 at a
recorded state whose edges tell it from the equal state with the entries of its dictionaries added in the reverse order.

Counterexample: a driver that does not check gives a verdict that depends on the order in which it takes the transitions."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from glue import fdict
from model import Leaf, Model, no_leaf_texts
from typed import Defs, Typed
from typed_examples import COIN_BOX, NEVER_LINKED

INNER = fdict({1: 0, 2: 0})
BACKWARDS = lambda ts: list(reversed(ts))


def add(k):
    return lambda d: [fdict({**d, k: 0})]


def model(guard=lambda d: False, send=lambda d: 0, post=lambda d: [d], leaves=None, init=fdict()):
    """The state variable d is a dictionary. The edges a and b add the keys 1 and 2 to it, and bad has the parts given."""
    posts, guards = {"a": add(1), "b": add(2), "bad": post}, {"a": lambda d: 1 not in d, "b": lambda d: 2 not in d, "bad": guard}

    def put_entry(x, k, y, s):
        rest = {j: z for j, z in s[1].items() if j != k}
        return ("S", fdict(rest if y is None else {**rest, k: y}))

    m = Model(init=lambda: [("S", init)], state_id=lambda s: s[0], edges=[("S", e, "S") for e in posts], name=lambda e: e,
              pattern=lambda e: ("bad", "!") if e == "bad" else (e,), inputs={}, send=lambda e, s: send(s[1]),
              guard=lambda e, s, b: guards[e](s[1]),
              leaves=lambda e, s, b: leaves(s[1]) if leaves and e == "bad" else [guards[e](s[1])],
              leaf_texts=no_leaf_texts, guard_tree=lambda e: Leaf(0), trans=lambda e, s, b: [("S", d) for d in posts[e](s[1])], start_edge="start",
              var_of=lambda s: {"d": s[1]}, dict_of=lambda v: v if isinstance(v, fdict) else None, put_entry=put_entry)
    return Typed(model=m, channel_types={"bad": "Count"}, var_types={"S": {"d": ("dict", "Count", "Count")}}, make_state=None)


def first(d):
    return next(iter(d), 0)


def run(t, defs=Defs(NEVER_LINKED), **options):
    return drivers.bmc_run(t, defs, **options)


class CheckEqualityTest(unittest.TestCase):
    def test_a_guard_that_reads_the_order_of_the_keys_is_an_error_that_names_the_edge_and_the_states(self):
        status, out, [err] = run(model(guard=lambda d: first(d) == 2), check_equality=True)
        self.assertEqual((status, out), (4, []))
        for part in ("bad", "{1: 0, 2: 0}", "{2: 0, 1: 0}"):
            self.assertIn(part, err)

    def test_a_send_a_leaf_and_a_post_that_read_the_order_are_errors(self):
        for name, t in (("send", model(send=first)), ("leaf", model(leaves=lambda d: [first(d) == 2, False])),
                        ("post", model(guard=lambda d: True, post=lambda d: [fdict({first(d): 0})]))):
            with self.subTest(name):
                self.assertEqual(run(t, check_equality=True)[0], 4)

    def test_expressions_that_do_not_read_the_order_are_no_error(self):
        for name, t in (("sorted", model(guard=lambda d: sorted(d)[:1] == [2])), ("no dictionary", COIN_BOX),
                        ("a list of post-states in another order", model(guard=lambda d: True, post=lambda d: [fdict({k: 0}) for k in d]))):
            with self.subTest(name):
                self.assertEqual(run(t, check_equality=True), run(t))
                self.assertEqual(run(t)[0], 0)

    def test_counterexample_without_the_check_the_verdict_depends_on_the_order_of_the_search(self):
        t = model(guard=lambda d: len(d) == 2 and first(d) == 2)
        defs = Defs({**NEVER_LINKED, "csdf_monitor": lambda g, b, s: (b != ("bad", 0), None)})
        self.assertEqual({run(t, defs)[0], run(t, defs, order=BACKWARDS)[0]}, {0, 6})
        self.assertEqual({run(t, defs, check_equality=True)[0], run(t, defs, check_equality=True, order=BACKWARDS)[0]}, {4})

    def test_the_order_of_a_dictionary_within_an_entry_is_not_told(self):
        t = model(guard=lambda d: 0 in d and first(d[0]) == 2, init=fdict({0: INNER}))
        self.assertEqual(run(t, check_equality=True)[0], 0)


if __name__ == "__main__":
    unittest.main()
