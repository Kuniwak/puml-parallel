"""The equality and the fingerprint of IRs (INTERNAL_REPRESENTATION_ja.md#等しさと指紋). Two IRs are equal when their
JSON are equal as structures, all the representations included, whatever the order of the members and the spacing.
The fingerprint, which emit embeds in the model and the difftest driver returns, is the SHA-256, in lowercase
hexadecimal, of the UTF-8 of the RFC 8785 canonical JSON of the IR: equal IRs have equal fingerprints, and a tool that
compares fingerprints takes two IRs of one fingerprint for equal.

Counterexamples: a hash of the JSON as written tells one IR from itself; a hash of the representation emitted alone
takes two IRs for one; and a short digest takes two of the IRs here for one."""
import copy
import hashlib
import json
import os
import re
import unittest

import load  # noqa: F401  (the import path)
from builtin_json import canonical
from fingerprint import equal, fingerprint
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

    def test_irs_that_differ_in_a_representation_are_not_equal(self):
        m = twofold(self.M)
        other = copy.deepcopy(m)
        other["edges"][0]["guard"][1] = "True"
        self.assertFalse(equal(m, other))


class FingerprintTest(unittest.TestCase):
    M = example("parallel", "output")

    def test_the_fingerprint_is_a_sha256_in_lowercase_hexadecimal(self):
        self.assertRegex(fingerprint(self.M), r"\A[0-9a-f]{64}\Z")

    def test_equal_irs_have_equal_fingerprints(self):
        written = json.loads(json.dumps(reordered(self.M), indent=4))
        self.assertTrue(equal(written, self.M))
        self.assertEqual(fingerprint(written), fingerprint(self.M))

    def test_irs_that_differ_in_a_representation_have_different_fingerprints(self):
        m = twofold(self.M)
        other = copy.deepcopy(m)
        other["edges"][0]["guard"][1] = "True"
        self.assertNotEqual(fingerprint(m), fingerprint(other))

    def test_counterexample_a_hash_of_the_json_as_written_tells_one_ir_from_itself(self):
        written = lambda j: hashlib.sha256(json.dumps(j).encode("utf-8")).hexdigest()
        self.assertNotEqual(written(reordered(self.M)), written(self.M))

    def test_counterexample_a_hash_of_the_representation_emitted_alone_takes_two_irs_for_one(self):
        m = twofold(self.M)
        other = copy.deepcopy(m)
        other["edges"][0]["guard"][1] = "True"
        first = lambda j: fingerprint(json.loads(re.sub(r'\[("(?:[^"\\]|\\.)*"), "(?:[^"\\]|\\.)*"\]', r"[\1]",
                                                        json.dumps(j, ensure_ascii=False))))
        self.assertFalse(equal(m, other))
        self.assertEqual(first(m), first(other))

    def test_counterexample_a_short_digest_takes_two_irs_for_one(self):
        short = lambda j: hashlib.sha256(canonical(j).encode("utf-8")).digest()[:1]
        seen = {}
        for i in range(300):
            v = variant(self.M, i)
            seen.setdefault(short(v), []).append(v)
        pair = next(vs for vs in seen.values() if len(vs) > 1)
        self.assertFalse(equal(pair[0], pair[1]))
        self.assertNotEqual(fingerprint(pair[0]), fingerprint(pair[1]))


if __name__ == "__main__":
    unittest.main()
