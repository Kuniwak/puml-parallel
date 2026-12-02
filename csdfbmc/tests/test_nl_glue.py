"""The natural-language glues render each construct as a fixed phrase of
their language and lift exactly those phrases back; any other text is an
opaque atom (docs/NO_BUILTIN_SYNTAX.md, Natural-language glues)."""
import json
import os
import re
import unittest

from csdfbmc import construct_table, nl_glue

FORMS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "marker_forms.json")
LANGUAGES = ("ja", "en")


def _holds_term(form) -> bool:
    if isinstance(form, dict):
        return "term" in form or any(_holds_term(v) for v in form.values())
    if isinstance(form, list):
        return any(_holds_term(v) for v in form)
    return False


def _shared_forms() -> list[dict]:
    with open(FORMS, encoding="utf-8") as f:
        return json.load(f)


def handle(language: str):
    h = nl_glue.evaluator([language])
    h({"op": "hello", "protocol": 3})
    return h


def text_atom(text: str, primed: list[bool]) -> dict:
    """The atom of text whose holes are written $0, $1, ..."""
    pieces = re.split(r"\$(\d+)", text)
    return {"text": pieces[0::2], "holes": [int(h) for h in pieces[1::2]], "primed": primed}


class NaturalLanguageGlueTest(unittest.TestCase):
    def test_hello_names_the_language_and_the_marker_version_and_provides_rendering_only(self):
        for language in LANGUAGES:
            with self.subTest(language):
                # Execute
                got = nl_glue.evaluator([language])({"op": "hello", "protocol": 3})

                # Assert
                self.assertEqual({"language": language, "protocol": 3, "provides": ["rendering"], "markers": "1",
                                  "reads": ["1"], "supports": ["lift"]}, got)

    def test_an_unknown_language_is_refused(self):
        with self.assertRaises(ValueError):
            nl_glue.evaluator(["fr"])

    def test_every_shared_form_of_holes_and_literals_lifts_from_its_rendering(self):
        for language in LANGUAGES:
            h = handle(language)
            for case in _shared_forms():
                if _holds_term(case["form"]):
                    continue
                with self.subTest(language=language, case=case["name"]):
                    # Execute
                    rendered = h({"op": "render", "form": case["form"], "role": "guard", "primed": case["primed"]})
                    got = h({"op": "lift", "atom": rendered["atom"], "role": "guard"})

                    # Assert
                    self.assertEqual({"lifted": case["form"]}, got)

    def test_the_shared_forms_of_holes_and_literals_hold_every_construct(self):
        names = set()
        for case in _shared_forms():
            if not _holds_term(case["form"]):
                names.update(k for k in json.dumps(case["form"]).split('"') if k in construct_table.CONSTRUCTS)
        self.assertEqual(set(construct_table.CONSTRUCTS), names)

    def test_a_term_that_is_no_hole_nor_literal_is_an_error_naming_the_construct(self):
        for language in LANGUAGES:
            h = handle(language)
            for case in _shared_forms():
                if not _holds_term(case["form"]):
                    continue
                with self.subTest(language=language, case=case["name"]):
                    # Execute
                    got = h({"op": "render", "form": case["form"], "role": "guard", "primed": case["primed"]})

                    # Assert
                    self.assertIn("error", got)
                    self.assertIn("construct eq", got["error"])

    def test_the_rendered_phrases(self):
        cases = {
            ("ja", "eq"): ({"eq": [{"arg": 0}, {"value": 0}]}, "〔$0 は 0 に等しい〕"),
            ("en", "eq"): ({"eq": [{"arg": 0}, {"value": 0}]}, "⟦$0 equals 0⟧"),
            ("ja", "at"): ({"at": [{"arg": 0}, "Busy", "Done"]}, '〔$0 は状態 ["Busy", "Done"] のいずれかにある〕'),
            ("en", "at"): ({"at": [{"arg": 0}, "Busy", "Done"]}, '⟦$0 is at one of the states ["Busy", "Done"]⟧'),
            ("ja", "exists of an atom"): (
                {"exists": {"type": "Nat", "bound": 1, "body": {"atom": text_atom("$1 は $0 より大きい", [False, False])}}},
                '〔型 "Nat" の $1 が存在して 「$1 は $0 より大きい」〕'),
            ("en", "a conjunction"): (
                {"and": [{"empty": [{"arg": 0}]}, {"atom": text_atom("$1 is ready", [True, False])}]},
                "⟦$0 is empty⟧ and “$1 is ready”"),
        }
        for (language, name), (form, want) in cases.items():
            with self.subTest(language=language, case=name):
                primed = [False, False] if "$1" in want else [False]
                # Execute
                got = handle(language)({"op": "render", "form": form, "role": "guard", "primed": primed})

                # Assert
                self.assertEqual({"atom": text_atom(want, primed)}, got)

    def test_text_that_is_no_exact_phrase_is_an_opaque_atom(self):
        cases = {
            ("ja", "a sentence"): "$0 は 0 に等しい",
            ("ja", "spaced otherwise"): "〔$0 は  0 に等しい〕",
            ("ja", "another language's phrase"): "⟦$0 equals 0⟧",
            ("ja", "a literal written otherwise"): "〔$0 は 0.0e0 に等しい〕",
            ("ja", "an unclosed marker"): "〔$0 は 0 に等しい",
            ("ja", "text after a marker"): "〔$0 は 0 に等しい〕 ので",
            ("ja", "no phrase of a construct"): "〔$0 は 0 に近い〕",
            ("en", "a sentence"): "$0 equals 0",
            ("en", "a string unquoted"): "⟦$0 is at one of the states [Busy]⟧",
            ("en", "a quoted atom alone"): "“$0 is ready”",
        }
        for (language, name), text in cases.items():
            with self.subTest(language=language, case=name):
                # Execute
                got = handle(language)({"op": "lift", "atom": text_atom(text, [False]), "role": "guard"})

                # Assert
                self.assertEqual({"lifted": None}, got)

    def test_an_atom_in_a_form_holding_its_closing_quote_is_an_error(self):
        # Setup
        form = {"exists": {"type": "Nat", "bound": 0, "body": {"atom": text_atom("$0 」", [False])}}}

        # Execute
        got = handle("ja")({"op": "render", "form": form, "role": "guard", "primed": [False]})

        # Assert
        self.assertIn("error", got)

    def test_no_evaluation_is_provided(self):
        # Execute
        got = handle("ja")({"op": "guard", "atom": text_atom("$0 は 0 に等しい", [False]), "values": [[0]]})

        # Assert
        self.assertIn("error", got)


if __name__ == "__main__":
    unittest.main()
