"""The natural-language glues render each construct as a fixed phrase of
their language and lift exactly those phrases back (docs/NO_BUILTIN_SYNTAX.md,
Natural-language glues)."""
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
                # Setup
                h = nl_glue.evaluator([language])

                # Execute
                got = h({"op": "hello", "protocol": 3})

                # Assert
                self.assertEqual({"language": language, "protocol": 3, "provides": ["rendering"], "markers": "1",
                                  "reads": ["1"], "supports": ["lift"]}, got)

    def test_an_unknown_language_is_refused(self):
        # Execute, Assert
        with self.assertRaises(ValueError):
            nl_glue.evaluator(["fr"])

    def test_every_shared_form_of_holes_and_literals_lifts_from_its_rendering(self):
        for language in LANGUAGES:
            # Setup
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
        # Setup
        forms = [case["form"] for case in _shared_forms() if not _holds_term(case["form"])]

        # Execute
        names = {k for f in forms for k in json.dumps(f).split('"') if k in construct_table.CONSTRUCTS}

        # Assert
        self.assertEqual(set(construct_table.CONSTRUCTS), names)

    def test_the_rendered_phrases(self):
        cases = [
            # language, case, form, primed, want
            ("ja", "eq", {"eq": [{"arg": 0}, {"value": 0}]}, [True], "〔$0 は0に等しい〕"),
            ("en", "eq", {"eq": [{"arg": 0}, {"value": 0}]}, [True], "⟦$0 equals 0⟧"),
            ("ja", "at", {"at": [{"arg": 0}, "Busy", "Done"]}, [False], "〔$0 は『Busy』か『Done』のいずれかの状態にある〕"),
            ("en", "at", {"at": [{"arg": 0}, "Busy", "Done"]}, [False], "⟦$0 is in the state ‘Busy’ or ‘Done’⟧"),
            ("ja", "frame", {"frame": [{"arg": 0}, {"arg": 1}, {"arg": 2}, {"arg": 3}]}, [True, False, False, False],
             "〔$0 は$1 の$2、$3 以外を変えない〕"),
            ("ja", "exists of an atom",
             {"exists": {"type": "Nat", "bound": 1, "body": {"atom": text_atom("$1 は$0 より大きい", [False, False])}}},
             [False, False], "〔『Nat』型の$1 が存在して「$1 は$0 より大きい」〕"),
            ("en", "a conjunction", {"and": [{"empty": [{"arg": 0}]}, {"atom": text_atom("$1 is ready", [True, False])}]},
             [True, False], "⟦$0 is empty⟧ and “$1 is ready”"),
            ("en", "join of a conjunction",
             {"join": [{"and": [{"empty": [{"arg": 0}]}, {"empty": [{"arg": 1}]}]}, {"empty": [{"arg": 1}]}]},
             [True, True], "⟦both (⟦$0 is empty⟧ and ⟦$1 is empty⟧) and ⟦$1 is empty⟧ hold⟧"),
        ]
        for language, name, form, primed, want in cases:
            with self.subTest(language=language, case=name):
                # Setup
                h = handle(language)

                # Execute
                got = h({"op": "render", "form": form, "role": "guard", "primed": primed})

                # Assert
                self.assertEqual({"atom": text_atom(want, primed)}, got)

    def test_text_holding_a_marker_bracket_but_no_exact_phrase_is_an_error_naming_the_nearest_construct(self):
        cases = [
            # language, case, text, nearest
            ("ja", "spaced otherwise", "〔$0 は 0に等しい〕", "eq"),
            ("ja", "a literal written otherwise", "〔$0 は0.0e0に等しい〕", "eq"),
            ("ja", "an unclosed marker", "〔$0 は0に含まれない", "notin"),
            ("ja", "text after a marker", "〔$0 は空である〕ので", "empty"),
            ("ja", "no phrase of a construct", "〔$0 は0に近い〕", "eq"),
            ("en", "a name unquoted", "⟦$0 is in the state Busy⟧", "at"),
            ("en", "a closing bracket alone", "$0 is empty⟧", "empty"),
        ]
        for language, name, text, nearest in cases:
            with self.subTest(language=language, case=name):
                # Setup
                h = handle(language)

                # Execute
                got = h({"op": "lift", "atom": text_atom(text, [False]), "role": "guard"})

                # Assert
                self.assertIn(f"nearest is the construct {nearest}", got.get("error", ""))

    def test_text_holding_no_marker_bracket_is_an_opaque_atom(self):
        cases = [
            # language, case, text
            ("ja", "a sentence", "$0 は0に等しい"),
            ("ja", "another language's phrase", "⟦$0 equals 0⟧"),
            ("en", "a sentence", "$0 equals 0"),
            ("en", "a quoted atom alone", "“$0 is ready”"),
        ]
        for language, name, text in cases:
            with self.subTest(language=language, case=name):
                # Setup
                h = handle(language)

                # Execute
                got = h({"op": "lift", "atom": text_atom(text, [False]), "role": "guard"})

                # Assert
                self.assertEqual({"lifted": None}, got)

    def test_what_a_phrase_cannot_hold_is_an_error_naming_it(self):
        cases = [
            # language, case, form, primed, said
            ("ja", "a term", {"eq": [{"arg": 0}, {"term": text_atom("F($0)", [False])}]}, [False], "construct eq"),
            ("en", "a term", {"eq": [{"arg": 0}, {"term": text_atom("F($0)", [False])}]}, [False], "construct eq"),
            ("ja", "a tuple", {"eq": [{"arg": 0}, {"value": (1, 2)}]}, [False], "spells no tuple, set or map"),
            ("ja", "an atom holding its closing quote",
             {"exists": {"type": "Nat", "bound": 0, "body": {"atom": text_atom("$0 」", [False])}}}, [False], "」"),
            ("en", "an atom holding its closing quote",
             {"exists": {"type": "Nat", "bound": 0, "body": {"atom": text_atom("$0 ”", [False])}}}, [False], "”"),
            ("en", "an atom holding a marker bracket",
             {"exists": {"type": "Nat", "bound": 0, "body": {"atom": text_atom("$0 ⟧", [False])}}}, [False],
             "reserves for its markers"),
            ("ja", "a name holding its closing quote", {"at": [{"arg": 0}, "A』"]}, [False], "』"),
        ]
        for language, name, form, primed, said in cases:
            with self.subTest(language=language, case=name):
                # Setup
                h = handle(language)

                # Execute
                got = h({"op": "render", "form": form, "role": "guard", "primed": primed})

                # Assert
                self.assertIn(said, got.get("error", ""))

    def test_no_evaluation_is_provided(self):
        # Setup
        h = handle("ja")

        # Execute
        got = h({"op": "guard", "atom": text_atom("$0 は0に等しい", [False]), "values": [[0]]})

        # Assert
        self.assertIn("error", got)


if __name__ == "__main__":
    unittest.main()
