"""The TypeScript of every document writes its JSON alike: a constant string in UPPER_SNAKE_CASE, a field name in
snake_case, the fields of an object separated by a semicolon, a field that may be left out as T | undefined, and a
semicolon after each type."""
import glob
import os
import re
import unittest

DOCS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")


def blocks():
    """(document, TypeScript without comments) of every TypeScript block."""
    for path in sorted(glob.glob(os.path.join(DOCS, "*.md"))):
        with open(path, encoding="utf-8") as f:
            for b in re.findall(r"```typescript\n(.*?)```", f.read(), re.S):
                yield os.path.basename(path), re.sub(r"//.*", "", b)


class JsonNotationTest(unittest.TestCase):
    def none(self, found):
        self.assertEqual([x for x in found], [])

    def test_constants_are_upper_snake_case(self):
        self.none((d, s) for d, b in blocks() for s, field in re.findall(r'"([^"\n]*)"(\s*\??:)?', b)
                  if not field and not re.fullmatch(r"[A-Z]+(_[A-Z]+)*", s))

    def test_field_names_are_snake_case(self):
        self.none((d, s) for d, b in blocks() for s in re.findall(r'"([^"\n]*)"\s*\??:', b)
                  if not re.fullmatch(r"[a-z]+(_[a-z]+)*", s))

    def test_a_field_that_may_be_left_out_is_written_as_undefined(self):
        self.none((d, s) for d, b in blocks() for s in re.findall(r'"[^"\n]*"\?\s*:', b))

    def test_fields_are_separated_by_semicolons(self):
        self.none((d, s) for d, b in blocks() for s in re.findall(r'[^\n]*,\s*"[^"\n]*"\s*:[^\n]*', b))

    def test_each_type_ends_with_a_semicolon(self):
        self.none((d, t[:40]) for d, b in blocks() for t in re.split(r"\n(?=type )", b)
                  if t.startswith("type ") and not t.rstrip().endswith(";"))


if __name__ == "__main__":
    unittest.main()
