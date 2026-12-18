"""The identity of an IR (INTERNAL_REPRESENTATION_ja.md#同一性): the SHA-256, in lowercase hexadecimal, of the UTF-8 of
the RFC 8785 canonical JSON of the IR, all its representations included, so that the difftest harness tells the models
of one IR from those of another whatever the order and the spacing of the JSON the IR was written in."""
import copy
import hashlib
import json
import os
import re
import unittest

import load  # noqa: F401  (the import path)
from fingerprint import fingerprint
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


class FingerprintTest(unittest.TestCase):
    M = example("parallel", "output")

    def test_the_identity_is_a_sha256_in_lowercase_hexadecimal(self):
        self.assertRegex(fingerprint(self.M), r"\A[0-9a-f]{64}\Z")

    def test_the_identity_does_not_depend_on_the_order_and_the_spacing_of_the_json(self):
        written = json.dumps(reordered(self.M), indent=4)
        self.assertEqual(fingerprint(json.loads(written)), fingerprint(self.M))

    def test_irs_that_differ_in_a_representation_have_different_identities(self):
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
        self.assertEqual(first(m), first(other))


if __name__ == "__main__":
    unittest.main()
