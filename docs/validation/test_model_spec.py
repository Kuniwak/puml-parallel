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
        table = "\n".join(l for l in self.doc.split("\n") if l.startswith("| ") and "`p" in l and l.count("|") == 8)
        self.assertEqual(set(re.findall(r"`((?:pre|post)_\w+)`", table)),
                         set(re.findall(r"^definition ((?:pre|post)_\w+)", self.theory("Model_Of_IR_Spec.thy"), re.M)))


if __name__ == "__main__":
    unittest.main()
