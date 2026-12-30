"""The documents link the Isabelle theories of the specification, common/infinite/*_Spec.thy, and copy none of them."""
import glob
import os
import re
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
DOCS = os.path.dirname(HERE)


class TestTheoryLinks(unittest.TestCase):
    def setUp(self):
        self.docs = {}
        for path in glob.glob(os.path.join(DOCS, "*_ja.md")):
            with open(path, encoding="utf-8") as f:
                self.docs[os.path.basename(path)] = f.read()

    def linked(self):
        return {(name, target) for name, doc in self.docs.items() for target in re.findall(r"\]\(([^)#]+\.thy)\)", doc)}

    def test_no_document_copies_a_theory(self):
        self.assertEqual([name for name, doc in self.docs.items() if "```isabelle" in doc], [])

    def test_every_theory_a_document_links_exists(self):
        self.assertEqual([l for l in self.linked() if not os.path.exists(os.path.join(DOCS, l[1]))], [])

    def test_every_theory_of_the_specification_is_linked(self):
        theories = {os.path.relpath(p, DOCS) for p in glob.glob(os.path.join(HERE, "common", "infinite", "*_Spec.thy"))}
        self.assertEqual(theories - {target for _, target in self.linked()}, set())


if __name__ == "__main__":
    unittest.main()
