"""The Isabelle theories in INTERNAL_REPRESENTATION_ja.md are the files common/infinite/IR_Spec.thy and IR_Ops_Spec.thy, and
the one in IR_COMMANDS_ja.md is IR_Commands_Spec.thy, and the one in GLUE_ja.md is Glue_Spec.thy, rendered, which the Isabelle build checks."""
import os
import re
import unittest

from symbols import rendered

HERE = os.path.dirname(os.path.abspath(__file__))


class TestIRSpec(unittest.TestCase):
    def test_ir_blocks_are_the_built_theories(self):
        for doc_name, names in (("INTERNAL_REPRESENTATION_ja.md", ("IR_Spec.thy", "IR_Ops_Spec.thy")),
                                ("IR_COMMANDS_ja.md", ("IR_Commands_Spec.thy",)),
                                ("GLUE_ja.md", ("Glue_Spec.thy",))):
            doc = open(os.path.join(HERE, "..", doc_name), encoding="utf-8").read()
            blocks = re.findall(r"```isabelle\n(.*?)```", doc, re.S)
            for name in names:
                thy = open(os.path.join(HERE, "common", "infinite", name), encoding="utf-8").read()
                self.assertIn(rendered(thy), blocks, name)


if __name__ == "__main__":
    unittest.main()
