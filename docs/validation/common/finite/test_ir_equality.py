"""The equality and the canonical form of IRs (INTERNAL_REPRESENTATION_ja.md#等しさと正規形). The canonical form, which
emit embeds in the model and the difftest driver returns, is the RFC 8785 canonical JSON text of the IR, all the
representations included; two IRs are equal exactly when their canonical forms are equal as strings, whatever the order
of the members and the spacing, so a tool that compares them never takes two IRs for one.

Counterexamples: the JSON as written tells one IR from itself; the representation emitted alone takes two IRs for one;
a short digest of the canonical form takes two of the IRs here for one; and an equality of the JSON as structures need
not agree with the canonical form (RFC 8785 writes -0 as 0, and Python's == takes 1 for true)."""
import copy
import hashlib
import itertools
import json
import os
import re
import unittest

import load  # noqa: F401  (the import path)
from builtin_json import canonical
from ir_equality import equal, canonical_form
from ir_examples import VALIDATION


def example(d, key):
    with open(os.path.join(VALIDATION, d, key + ".json"), encoding="utf-8") as f:
        return json.load(f)


def reordered(j):
    """The JSON value j with the members of each object in the reverse order."""
    if isinstance(j, dict):
        return {k: reordered(j[k]) for k in reversed(list(j))}
    if isinstance(j, list):
        return [reordered(x) for x in j]
    return j


def twofold(m):
    """The IR m with a second representation whose texts are those of the first but for the guard of its first edge."""
    m = copy.deepcopy(m)
    m["langs"] = m["langs"] * 2
    text = json.dumps(m, ensure_ascii=False)
    m = json.loads(re.sub(r'\[("(?:[^"\\]|\\.)*")\]', r"[\1, \1]", text))
    m["edges"][0]["guard"][1] = "False"
    return m


def variant(m, i):
    """The IR m with the i-th guard text in its first edge's guard."""
    m = copy.deepcopy(m)
    m["edges"][0]["guard"][0] = "x == %d" % i
    return m


class EqualityTest(unittest.TestCase):
    M = example("parallel", "output")

    def test_an_ir_is_equal_to_itself_written_in_another_order_and_spacing(self):
        self.assertTrue(equal(json.loads(json.dumps(reordered(self.M), indent=4)), self.M))

    def test_jsons_of_different_canonical_forms_are_not_equal(self):
        self.assertNotEqual(canonical({"v": 1}), canonical({"v": True}))
        self.assertFalse(equal({"v": 1}, {"v": True}))

    def test_counterexample_an_equality_of_the_json_as_structures_takes_two_canonical_forms_for_one(self):
        self.assertTrue({"v": 1} == {"v": True})

    def test_an_ir_has_no_json_number(self):
        def numbers(j):
            if isinstance(j, dict):
                return [x for v in j.values() for x in numbers(v)]
            if isinstance(j, list):
                return [x for v in j for x in numbers(v)]
            return [j] if isinstance(j, (int, float)) and not isinstance(j, bool) else []

        for d in ("hide", "rename", "parallel", "promotion-single", "promotion-nested"):
            with self.subTest(example=d):
                self.assertEqual(numbers(example(d, "output")), [])

    def test_irs_that_differ_in_a_representation_are_not_equal(self):
        m = twofold(self.M)
        other = copy.deepcopy(m)
        other["edges"][0]["guard"][1] = "True"
        self.assertFalse(equal(m, other))


class CanonicalFormTest(unittest.TestCase):
    M = example("parallel", "output")

    def test_equal_irs_have_equal_canonical_forms(self):
        written = json.loads(json.dumps(reordered(self.M), indent=4))
        self.assertTrue(equal(written, self.M))
        self.assertEqual(canonical_form(written), canonical_form(self.M))

    def test_irs_are_equal_exactly_when_their_canonical_forms_are(self):
        ms = [variant(self.M, i) for i in range(20)] + [reordered(variant(self.M, i)) for i in range(20)]
        for a, b in itertools.product(ms, ms):
            self.assertEqual(equal(a, b), canonical_form(a) == canonical_form(b))

    def test_irs_that_differ_in_a_representation_have_different_canonical_forms(self):
        m = twofold(self.M)
        other = copy.deepcopy(m)
        other["edges"][0]["guard"][1] = "True"
        self.assertNotEqual(canonical_form(m), canonical_form(other))

    def test_counterexample_the_json_as_written_tells_one_ir_from_itself(self):
        self.assertNotEqual(json.dumps(reordered(self.M)), json.dumps(self.M))

    def test_counterexample_the_representation_emitted_alone_takes_two_irs_for_one(self):
        m = twofold(self.M)
        other = copy.deepcopy(m)
        other["edges"][0]["guard"][1] = "True"
        first = lambda j: canonical_form(json.loads(re.sub(r'\[("(?:[^"\\]|\\.)*"), "(?:[^"\\]|\\.)*"\]', r"[\1]",
                                                           json.dumps(j, ensure_ascii=False))))
        self.assertFalse(equal(m, other))
        self.assertEqual(first(m), first(other))

    def test_counterexample_a_short_digest_takes_two_irs_for_one(self):
        short = lambda j: hashlib.sha256(canonical_form(j).encode("utf-8")).digest()[:1]
        seen = {}
        for i in range(300):
            v = variant(self.M, i)
            seen.setdefault(short(v), []).append(v)
        pair = next(vs for vs in seen.values() if len(vs) > 1)
        self.assertFalse(equal(pair[0], pair[1]))
        self.assertNotEqual(canonical_form(pair[0]), canonical_form(pair[1]))


if __name__ == "__main__":
    unittest.main()
