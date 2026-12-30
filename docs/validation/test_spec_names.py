"""The names and the comments of the declarations of the specification, common/infinite/*_Spec.thy: the criteria of
.claude/rules/spec-theories.md that a machine can check."""
import glob
import os
import re
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
DOCS = os.path.dirname(HERE)
DECLARATION = re.compile(
    r"^(definition|fun|function|primrec|record|datatype|type_synonym|abbreviation|inductive|inductive_set|locale)\s+"
    r"(?:\((?:in [^)]*|sequential)\)\s*)?(?:\([^)]*\)\s*|'\w+\s+)?(\w+)(?:\s*::\s*\"([^\"]*)\")?", re.M)

# What a name in the section of an operation of IR_Ops_Spec starts with or contains. A helper that several operations use is
# declared in a section before the operations.
SECTIONS = {
    "並行合成": r"^parallel",
    "隠蔽": r"^hide",
    "改名": r"^rename",
    "Promotion": r"promote|lift|sync|inst|constrain|dict|local",
}

# The names of one word, each of which alone says what it names. A one-word name that is not here is too wide until a reader
# who sees the name alone, in the middle of another definition, tells what it does: qualify it, or add it here.
ONE_WORD = {
    "parallel", "hide", "rename", "promote", "localize", "digits",  # IR_Ops_Spec: the operations, and what has no narrower name
    "csdfirswitch", "csdfirpromote", "csdfirhide", "csdfirrename", "csdfirparallel",  # IR_Commands_Spec: the commands
    "outgoing", "occurs", "enabled",  # Model_Of_IR_Spec: an edge and a state, an edge and an event
    "scoped", "renderable",  # Glue_Spec: an expression
}
JUDGED = ("IR_Ops_Spec", "IR_Commands_Spec", "Model_Of_IR_Spec", "Glue_Spec")


def theories():
    out = {}
    for path in sorted(glob.glob(os.path.join(HERE, "common", "infinite", "*_Spec.thy"))):
        with open(path, encoding="utf-8") as f:
            out[os.path.basename(path)[:-4]] = f.read()
    return out


def declarations(text):
    """(section, name, type, paragraph) of each declaration, a paragraph being what stands between blank lines."""
    section = None
    for paragraph in re.split(r"\n\s*\n", text):
        s = re.match(r"section \\<open>(.*?)\\<close>", paragraph)
        section = s[1] if s else section
        for m in DECLARATION.finditer(paragraph):
            yield section, m[2], m[3] or "", paragraph


class TestSpecNames(unittest.TestCase):
    def setUp(self):
        self.all = {t: list(declarations(text)) for t, text in theories().items()}
        self.ops = self.all["IR_Ops_Spec"]

    def test_the_declarations_are_found(self):
        self.assertGreater(len(self.ops), 80)
        self.assertTrue(set(SECTIONS) <= {s for s, *_ in self.ops})

    def test_a_name_in_the_section_of_an_operation_says_the_operation(self):
        self.assertEqual([(s, n) for s, n, *_ in self.ops if s in SECTIONS and not re.search(SECTIONS[s], n)], [])

    def test_a_one_word_name_is_one_that_was_judged_narrow_enough(self):
        self.assertEqual([(t, n) for t in JUDGED for _, n, ty, _ in self.all[t] if "Rightarrow" in ty and "_" not in n and n not in ONE_WORD], [])

    def test_no_name_says_that_two_things_agree_without_saying_on_what(self):
        vague = r"(^|_)(agrees?|matches|matched|compatible|consistent)(_|$)"
        self.assertEqual([(t, n) for t, ds in self.all.items() for _, n, *_ in ds if re.search(vague, n)], [])

    def test_the_name_tells_how_a_function_treats_what_it_cannot_do(self):
        types = {n: t for ds in self.all.values() for _, n, t, _ in ds}
        for n, t in types.items():
            result = t.split("\\<Rightarrow>")[-1].strip()
            with self.subTest(n):
                self.assertEqual(result == "string option", n.endswith("_error"), "_error names what gives only the reason")
                if n.endswith("_unsafe"):
                    self.assertNotIn("result", result)
                    self.assertTrue(types.get(n[:-len("_unsafe")], "").endswith("result"), "the checked counterpart")

    def test_every_function_has_a_comment(self):
        self.assertEqual([(t, n) for t, ds in self.all.items() for _, n, ty, p in ds
                          if "Rightarrow" in ty and "(*" not in p and not re.search(rf"^abbreviation {n}\b", p, re.M)], [])

    def test_the_functions_a_document_names_are_declared(self):
        words = set(re.findall(r"\w+", "\n".join(theories().values())))
        missing = []
        for path in sorted(glob.glob(os.path.join(DOCS, "*_ja.md"))):
            with open(path, encoding="utf-8") as f:
                doc = f.read()
            for group in re.findall(r"(?:関数 ((?:`\w+`・?)+)|（((?:`\w+`・?)+)）。)", doc):
                missing += [(os.path.basename(path), n) for n in re.findall(r"`(\w+)`", "".join(group)) if "_" in n and n not in words]
        self.assertEqual(missing, [])


if __name__ == "__main__":
    unittest.main()
