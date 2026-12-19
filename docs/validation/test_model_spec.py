"""The Isabelle theory in MODEL_ja.md is the file common/infinite/Model_Spec.thy, which the Isabelle build checks."""
import os
import re
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))


class TestModelSpec(unittest.TestCase):
    def test_model_spec_block_is_the_built_theory(self):
        doc = open(os.path.join(HERE, "..", "MODEL_ja.md"), encoding="utf-8").read()
        blocks = re.findall(r"```isabelle\n(.*?)```", doc, re.S)
        thy = open(os.path.join(HERE, "common", "infinite", "Model_Spec.thy"), encoding="utf-8").read()
        self.assertIn(thy, blocks)


if __name__ == "__main__":
    unittest.main()
