"""The tools cut a bound hole ?name out of an atom's text and write a
candidate no exists binds back as the shared cases of
csdf/clause/testdata/bound_holes.json say, as csdf/clause does
(docs/NO_BUILTIN_SYNTAX.md, Holes)."""
import json
import os
import re
import unittest

from csdfbmc.lifting import cut_bound_holes, every_name, uncut_bound_holes

with open(os.path.join(os.path.dirname(__file__), "..", "..", "csdf", "clause", "testdata", "bound_holes.json"), encoding="utf-8") as f:
    CASES = json.load(f)


def candidate(name: str) -> dict:
    """The candidate bound hole a name of the shared cases stands for, a
    primed one ending in '."""
    if name.endswith("'"):
        return {"kind": "free", "name": "?" + name[:-1], "primed": True}
    return {"kind": "free", "name": "?" + name}


def cut_of(text: str) -> dict:
    return cut_bound_holes({"kind": "atom", "text": [text], "pieces": [text], "holes": [], "args": [], "primed": []}, every_name)


class CutTest(unittest.TestCase):
    def test_cut_as_the_shared_cases_say(self):
        for case in CASES["cut"]:
            with self.subTest(case["case"]):
                # Execute
                got = cut_of(case["text"])

                # Assert
                self.assertEqual(case["pieces"], got["text"])
                self.assertEqual(case["holes"], got["holes"])
                self.assertEqual([candidate(n) for n in case["names"]], got["args"])
                self.assertTrue(all(got["bound"]))


class UncutTest(unittest.TestCase):
    def test_uncut_as_the_shared_cases_say(self):
        for case in CASES["uncut"]:
            with self.subTest(case["case"]):
                # Setup
                a = cut_of(case["text"])
                conjunct = {"kind": "builtin", "op": "eq", "args": [{"kind": "free", "name": "n"}, a["args"][0]]} \
                    if case.get("builtin") else a

                # Execute, Assert
                if "error" in case:
                    with self.assertRaisesRegex(ValueError, re.escape(case["error"])):
                        uncut_bound_holes([conjunct], "", case["within"])
                    continue
                got = uncut_bound_holes([conjunct], "", case["within"])
                self.assertEqual([case["want"]], got[0]["text"])



if __name__ == "__main__":
    unittest.main()
