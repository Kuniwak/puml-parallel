"""symmetry.py keeps DEFS_ja.md's promise for a symmetry predicate the model honours: the reduced search reaches a
bad state exactly when the full one does. The counterexample is a model that tells the grouped values apart."""
import unittest

import load  # noqa: F401  (the import path)
from model import Model, And
from symmetry import classes, reachable


def lock(bad_holder=None):
    """Free --take?x--> Held(x) --release--> Free; when bad_holder is given, Held(bad_holder) --> Error as well."""
    edges = [("Free", "take", "Held"), ("Held", "release", "Free")] + ([("Held", "err", "Error")] if bad_holder else [])
    labels = {"take": ("Free --> Held : take?x", ("take", "?")), "release": ("Held --> Free : release", ("release",)),
              "err": ("Held --> Error : err", ("err",))}
    return Model(init=lambda: [("Free", None)], state_id=lambda s: s[0], edges=edges, name=lambda e: labels[e][0], pattern=lambda e: labels[e][1],
                 inputs={"take": ["a", "b"]},
                 guard=lambda e, s, b: e != "err" or s[1] == bad_holder, leaves=lambda e, s, b: [],
                 guard_tree=lambda e: And(()),
                 trans=lambda e, s, b: [{"take": ("Held", b[1] if len(b) > 1 else None), "release": ("Free", None),
                                         "err": ("Error", s[1])}[e]])


def permute(r, s):
    """The glue's permuter for the lock's one state variable, the holder."""
    return (s[0], r.get(s[1], s[1]))


def bad(states):
    return any(s[0] == "Error" for s in states)


SAME = classes(["a", "b"], lambda v, w: True)


class SymmetryTest(unittest.TestCase):
    def test_the_predicate_splits_the_values_into_classes(self):
        self.assertEqual(classes(["a", "b", "c"], lambda v, w: (v == "c") == (w == "c")), [["a", "b"], ["c"]])

    def test_a_model_that_does_not_tell_the_values_apart_is_reduced_without_changing_the_verdict(self):
        m = lock()
        full, reduced = reachable(m), reachable(m, permute, SAME)
        self.assertLess(len(reduced), len(full))
        self.assertEqual(bad(reduced), bad(full))

    def test_counterexample_a_model_that_tells_the_grouped_values_apart_loses_a_bad_state(self):
        m = lock(bad_holder="b")
        self.assertTrue(bad(reachable(m)))
        self.assertFalse(bad(reachable(m, permute, SAME)))


if __name__ == "__main__":
    unittest.main()
