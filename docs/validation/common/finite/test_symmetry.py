"""symmetry.py keeps DEFS_ja.md's promise for a symmetry predicate the model honours: the reduced search reaches a
bad state exactly when the full one does. The counterexample is a model that tells the grouped values apart."""
import unittest

import load  # noqa: F401  (the import path)
from model import Model, And
from symmetry import classes, judge, permuter, reachable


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
    """The renaming r applied to the lock's one state variable, the holder."""
    return (s[0], r.get(s[1], s[1]))


def permute_event(r, b):
    """The renaming r applied to the field of the lock's visible event b, if it has one."""
    return b[:1] + tuple(r.get(v, v) for v in b[1:])


def bad(states):
    return any(s[0] == "Error" for s in states)


SAME = permuter(["a", "b"], lambda v, w: True, permute, permute_event)


class SymmetryTest(unittest.TestCase):
    def test_the_predicate_splits_the_values_into_classes(self):
        self.assertEqual(classes(["a", "b", "c"], lambda v, w: (v == "c") == (w == "c")), [["a", "b"], ["c"]])

    def test_a_model_that_does_not_tell_the_values_apart_is_reduced_without_changing_the_verdict(self):
        m = lock()
        full, reduced = reachable(m), reachable(m, SAME)
        self.assertLess(len(reduced), len(full))
        self.assertEqual(bad(reduced), bad(full))

    def test_a_permuter_that_gives_fewer_maps_reduces_less_and_keeps_the_verdict(self):
        m = lock()
        self.assertEqual(reachable(m, lambda s: []), reachable(m))
        self.assertEqual(bad(reachable(m, lambda s: [])), bad(reachable(m, SAME)))

    def test_counterexample_a_model_that_tells_the_grouped_values_apart_loses_a_bad_state(self):
        m = lock(bad_holder="b")
        self.assertTrue(bad(reachable(m)))
        self.assertFalse(bad(reachable(m, SAME)))


# The judges DEFS names: the keys K are all interchangeable, the values V are told apart.
NAMED = {"K": lambda v, w: True, "V": lambda v, w: v == w}.get


def swap(d):
    """The permutation that swaps the keys a and b, applied to a dict of K to V."""
    return {{"a": "b", "b": "a"}.get(k, k): v for k, v in d.items()}


class CompoundJudgeTest(unittest.TestCase):
    """The symmetry judge of a builtin type with type arguments is made of those of its type arguments, which DEFS
    names (DEFS_ja.md#対称判定子): a tuple's values are judged in place, and two dicts are judged by a bijection of their
    keys that relates each key and its value. Counterexample: a dict judge that relates the values of one key alone
    judges false a dict and the dict a permutation of the keys maps it onto."""

    def test_a_tuple_is_judged_by_its_values_in_place(self):
        j = judge(("tuple", "K", "V"), NAMED)
        self.assertTrue(j(("a", 1), ("b", 1)))
        self.assertFalse(j(("a", 1), ("a", 2)))

    def test_a_dict_is_judged_by_a_bijection_of_its_keys(self):
        j = judge(("dict", "K", "V"), NAMED)
        d = {"a": 1, "b": 2}
        self.assertTrue(j(d, swap(d)))
        self.assertFalse(j(d, {"a": 1, "b": 1}))
        self.assertFalse(j(d, {"a": 1}))

    def test_a_judge_of_nested_types_is_made_of_the_named_judges_alone(self):
        asked = []
        judge(("dict", "K", ("tuple", "K", "V")), lambda name: asked.append(name) or NAMED(name))
        self.assertEqual(sorted(asked), ["K", "K", "V"])

    def test_counterexample_a_dict_judge_by_the_values_of_one_key_judges_a_permuted_dict_apart(self):
        d = {"a": 1, "b": 2}
        by_key = lambda e, f: e.keys() == f.keys() and all(NAMED("V")(e[k], f[k]) for k in e)
        self.assertFalse(by_key(d, swap(d)))


if __name__ == "__main__":
    unittest.main()
