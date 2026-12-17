"""The Isabelle theories in INTERNAL_REPRESENTATION_ja.md are the files common/infinite/IR_Spec.thy and IR_Ops_Spec.thy, which the Isabelle build checks."""
import os
import re
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))


class TestIRSpec(unittest.TestCase):
    def test_ir_blocks_are_the_built_theories(self):
        doc = open(os.path.join(HERE, "..", "INTERNAL_REPRESENTATION_ja.md"), encoding="utf-8").read()
        blocks = re.findall(r"```isabelle\n(.*?)```", doc, re.S)
        for name in ("IR_Spec.thy", "IR_Ops_Spec.thy"):
            thy = open(os.path.join(HERE, "common", "infinite", name), encoding="utf-8").read()
            self.assertIn(thy, blocks, name)


if __name__ == "__main__":
    unittest.main()
