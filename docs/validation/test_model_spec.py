"""The Isabelle theories in MODEL_ja.md are the files common/infinite/Model_Spec.thy, Model_Of_IR_Spec.thy and LTS_Spec.thy, rendered,
which the Isabelle build checks, and the table of the parts names the conditions the second defines."""
import os
import re
import unittest

from symbols import rendered

HERE = os.path.dirname(os.path.abspath(__file__))


class TestModelSpec(unittest.TestCase):
    def setUp(self):
        with open(os.path.join(HERE, "..", "MODEL_ja.md"), encoding="utf-8") as f:
            self.doc = f.read()

    def theory(self, name):
        with open(os.path.join(HERE, "common", "infinite", name), encoding="utf-8") as f:
            return f.read()

    def test_the_blocks_are_the_built_theories(self):
        blocks = re.findall(r"```isabelle\n(.*?)```", self.doc, re.S)
        self.assertEqual(blocks, [rendered(self.theory(n)) for n in ("Model_Spec.thy", "Model_Of_IR_Spec.thy", "LTS_Spec.thy")])

    def test_the_table_names_every_condition_the_theory_defines_and_no_other(self):
        table = "\n".join(l for l in self.doc.split("\n") if l.startswith("| ") and re.search("`(?:pre|sound)_", l) and l.count("|") == 9)
        self.assertEqual(set(re.findall(r"`((?:pre|post|sound)_\w+)`", table)),
                         set(re.findall(r"^definition ((?:pre|post|sound)_\w+)", self.theory("Model_Of_IR_Spec.thy"), re.M)))

    def test_every_function_has_a_precondition_and_a_postcondition_of_the_same_name_and_arguments(self):
        theory = self.theory("Model_Of_IR_Spec.thy")
        defined = {k: set(re.findall(r"^definition %s_(\w+)" % k, theory, re.M)) for k in ("pre", "post")}
        self.assertEqual(defined["pre"], defined["post"])
        used = re.findall(r"^\s*(?:assumes|and) \w+:\s*\"([^\"]*\bpost_[^\"]*)\"", theory, re.M)
        for condition in used:
            with self.subTest(condition):
                self.assertRegex(condition, r"^pre_(\w+?)((?: [\w']+)*) \\<Longrightarrow> post_\1\2 (?:\1(?:_finite|_infinite)?|\(\1(?:_finite|_infinite)?\2\))$")
        self.assertEqual({re.match(r"pre_(\w+)", c).group(1) for c in used}, defined["pre"])

    def test_a_value_has_a_soundness_condition_and_neither_a_precondition_nor_a_postcondition(self):
        theory = self.theory("Model_Of_IR_Spec.thy")
        used = re.findall(r"^\s*(?:assumes|and) \w+:\s*\"sound_(\w+) (\w+)\"", theory, re.M)
        self.assertEqual([c for c, _ in used], [v for _, v in used])
        self.assertEqual({v for _, v in used}, set(re.findall(r"^definition sound_(\w+)", theory, re.M)))
        for value in {v for _, v in used}:
            with self.subTest(value):
                self.assertNotRegex(theory, r"definition (?:pre|post)_%s " % value)
                self.assertNotRegex(theory, r"(?:fixes|and) %s\s*:: \"[^\"]*\\<Rightarrow>[^\"]*\"" % value)


if __name__ == "__main__":
    unittest.main()
