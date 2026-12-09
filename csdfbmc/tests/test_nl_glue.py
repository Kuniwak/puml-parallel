"""The natural-language glues render each construct as a fixed phrase of
their language and lift exactly those phrases back (docs/NO_BUILTIN_SYNTAX.md,
Natural-language glues)."""
import io
import json
import os
import re
import unittest

from csdfbmc import construct_table, nl_glue

FORMS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "marker_forms.json")
LANGUAGES = ("ja", "en")


def _holds_term(form) -> bool:
    if isinstance(form, dict):
        return list(form) == ["term"] or any(_holds_term(v) for v in form.values())
    if isinstance(form, list):
        return any(_holds_term(v) for v in form)
    return False


def _nests_a_conjunction(form) -> bool:
    """Whether form holds a conjunction as a conjunct of a conjunction,
    which a natural-language clause does not spell."""
    if isinstance(form, dict):
        items = form.get("and")
        if isinstance(items, list) and any(isinstance(f, dict) and "and" in f for f in items):
            return True
        return any(_nests_a_conjunction(v) for v in form.values())
    if isinstance(form, list):
        return any(_nests_a_conjunction(v) for v in form)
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
                self.assertEqual({"language": language, "protocol": 3, "provides": ["rendering"], "markers": "2",
                                  "reads": ["1", "2"], "supports": ["lift", "lint", "lint_function"]}, got)

    def test_lint_says_why_an_atom_is_not_one_of_the_language(self):
        tests = {
            "a phrase": ("$0 is positive", "guard", None),
            "a post phrase": ("$0 is one more than $1", "post", None),
            "a phrase holding balanced brackets": ("$0 is [| odd |]", "guard", None),
            "a phrase holding an unclosed atom bracket": ("$0 is [| odd", "guard", "unclosed"),
            "a phrase holding an unopened atom bracket": ("$0 is odd |]", "guard", "unopened"),
            "a phrase holding a character of a hole": ("$0 is \ue000", "guard", "U+E000"),
        }
        for language in LANGUAGES:
            h = handle(language)
            for name, (text, role, said) in tests.items():
                with self.subTest(language=language, case=name):
                    # Execute
                    answer = h({"op": "lint", "atom": text_atom(text, [role == "post", False]), "role": role})

                    # Assert
                    self.assertEqual(said is None, answer.get("ok"), answer)
                    self.assertIn(said or "", answer.get("why", ""))

    def test_lint_function_says_why_a_next_state_function_is_not_of_the_glue(self):
        tests = {
            "a phrase": ("the states one more than $0", [False], None),
            "a phrase holding balanced brackets": ("[| the next of $0 |]", [False], None),
            "a phrase holding an unclosed atom bracket": ("[| the next of $0", [False], "unclosed"),
            "a phrase of a primed hole": ("the states one more than $0", [True], "reading a value after the step"),
            "an unclosed atom bracket and a primed hole": ("[| the next of $0", [True], "reading a value after the step"),
        }
        for language in LANGUAGES:
            h = handle(language)
            for name, (text, primed, said) in tests.items():
                with self.subTest(language=language, case=name):
                    # Execute
                    answer = h({"op": "lint_function", "atom": text_atom(text, primed), "role": "post"})

                    # Assert
                    self.assertEqual(said is None, answer.get("ok"), answer)
                    self.assertIn(said or "", answer.get("why", ""))

    def test_lint_and_lint_function_refuse_a_role_they_do_not_read(self):
        tests = {
            "lint, a role it does not know": ("lint", "$0 is positive", "Post", "'guard' or 'post'"),
            "lint_function, a role other than post": ("lint_function", "the next of $0", "guard", "'post'"),
        }
        for language in LANGUAGES:
            for name, (op, text, role, said) in tests.items():
                with self.subTest(language=language, case=name):
                    # Setup
                    h = handle(language)

                    # Execute
                    answer = h({"op": op, "atom": text_atom(text, [False]), "role": role})

                    # Assert
                    self.assertIn(said, answer.get("error", ""))

    def test_an_unknown_language_is_refused(self):
        # Execute, Assert
        with self.assertRaises(ValueError):
            nl_glue.evaluator(["fr"])

    def test_a_lift_answers_its_conjuncts_each_lifting_back_to_the_conjunct_in_its_place(self):
        conjuncts = [{"empty": [{"arg": 0}]}, {"eq": [{"arg": 0}, {"arg": 1}]}]
        for language in LANGUAGES:
            with self.subTest(language):
                # Setup
                h = handle(language)
                rendered = h({"op": "render", "form": {"and": conjuncts}, "role": "guard", "primed": [False, False]})

                # Execute
                got = h({"op": "lift", "atom": rendered["atom"], "role": "guard"})

                # Assert
                self.assertEqual(conjuncts, [h({"op": "lift", "atom": c, "role": "guard"})["lifted"] for c in got["conjuncts"]])

    def test_every_shared_form_of_holes_and_literals_lifts_from_its_rendering(self):
        for language in LANGUAGES:
            # Setup
            h = handle(language)
            for case in _shared_forms():
                if _holds_term(case["form"]) or _nests_a_conjunction(case["form"]):
                    continue
                with self.subTest(language=language, case=case["name"]):
                    # Execute
                    rendered = h({"op": "render", "form": case["form"], "role": "guard", "primed": case["primed"]})
                    got = h({"op": "lift", "atom": rendered["atom"], "role": "guard"})

                    # Assert
                    self.assertEqual(case["form"], got["lifted"])

    def test_the_shared_forms_of_holes_and_literals_hold_every_construct(self):
        # Setup
        forms = [case["form"] for case in _shared_forms()
                 if not _holds_term(case["form"]) and not _nests_a_conjunction(case["form"])]

        # Execute
        names = {k for f in forms for k in json.dumps(f).split('"') if k in construct_table.CONSTRUCTS}

        # Assert
        self.assertEqual(set(construct_table.CONSTRUCTS), names)

    def test_the_rendered_phrases(self):
        cases = [
            # language, case, form, primed, want
            ("ja", "eq", {"eq": [{"arg": 0}, {"value": 0}]}, [True], "{|$0 は0に等しい|}"),
            ("en", "eq", {"eq": [{"arg": 0}, {"value": 0}]}, [True], "{|$0 equals 0|}"),
            ("ja", "at", {"at": [{"arg": 0}, "Busy", "Done"]}, [False], "{|$0 は<|Busy|>か<|Done|>のいずれかの状態にある|}"),
            ("en", "at", {"at": [{"arg": 0}, "Busy", "Done"]}, [False], "{|$0 is in the state <|Busy|> or <|Done|>|}"),
            ("ja", "frame", {"frame": [{"arg": 0}, {"arg": 1}, {"arg": 2}, {"arg": 3}]}, [True, False, False, False],
             "{|$0 は$1 の$2、$3 以外を変えない|}"),
            ("ja", "exists of an atom",
             {"exists": {"type": "Nat", "bound": 1, "body": {"atom": text_atom("$1 は$0 より大きい", [False, False])}}},
             [False, False], "{|<|Nat|>型の$1 が存在して[|$1 は$0 より大きい|]|}"),
            ("ja", "any_value", {"any_value": {"var": 0, "type": "Nat"}}, [True], "{|$0 は<|Nat|>型の任意の値|}"),
            ("en", "any_value", {"any_value": {"var": 0, "type": "Nat"}}, [True], "{|$0 is any value of type <|Nat|>|}"),
            ("ja", "a conjunction", {"and": [{"empty": [{"arg": 0}]}, {"atom": text_atom("$1 は準備できている", [True, False])}]},
             [True, False], "{|$0 は空である|} かつ [|$1 は準備できている|]"),
            ("en", "a conjunction", {"and": [{"empty": [{"arg": 0}]}, {"atom": text_atom("$1 is ready", [True, False])}]},
             [True, False], "{|$0 is empty|} and [|$1 is ready|]"),
            ("ja", "join of a conjunction",
             {"join": [{"and": [{"empty": [{"arg": 0}]}, {"empty": [{"arg": 1}]}]}, {"empty": [{"arg": 1}]}]},
             [True, True], "{|(|{|$0 は空である|} かつ {|$1 は空である|}|)と{|$1 は空である|}がともに成り立つ|}"),
            ("ja", "at of an index", {"at": [{"index": {"map": {"arg": 0}, "key": {"arg": 1}}}, "Busy"]}, [False, False],
             "{|$0 の $1 番目は<|Busy|>のいずれかの状態にある|}"),
            ("en", "at of an index", {"at": [{"index": {"map": {"arg": 0}, "key": {"arg": 1}}}, "Busy"]}, [False, False],
             "{|entry $1 of $0 is in the state <|Busy|>|}"),
            ("ja", "eq of a field of an index",
             {"eq": [{"arg": 0}, {"field": {"of": {"index": {"map": {"arg": 1}, "key": {"arg": 2}}}, "name": "在庫"}}]},
             [True, True, False], "{|$0 は$1 の $2 番目の<|在庫|>に等しい|}"),
            ("en", "eq of a field of an index",
             {"eq": [{"arg": 0}, {"field": {"of": {"index": {"map": {"arg": 1}, "key": {"arg": 2}}}, "name": "f"}}]},
             [True, True, False], "{|$0 equals <|f|> of entry $2 of $1|}"),
            ("en", "an atom holding balanced brackets and escaped ones",
             {"exists": {"type": "Nat", "bound": 0,
                         "body": {"atom": text_atom("$0 [|in|] {|x \\|] <|", [False])}}},
             [False], "{|there is $0 of type <|Nat|> such that [|$0 [|in|] {|x \\|] <||]|}"),
            ("ja", "let", {"let": {"body": {"atom": text_atom("$0 が $1 以上ある かつ $2 は満杯", [False, False, True, False, True, False])},
                      "bindings": [
                          {"hole": 0, "primed": False, "term": {"field": {"of": {"index": {"map": {"arg": 3}, "key": {"arg": 5}}}, "name": "在庫"}}},
                          {"hole": 2, "primed": True, "term": {"field": {"of": {"index": {"map": {"arg": 4}, "key": {"arg": 5}}}, "name": "在庫"}}}]}},
             [False, False, True, False, True, False],
             "{|[|$0 が $1 以上ある かつ $2 は満杯|]、ただし $0 は $3 の $5 番目の<|在庫|>、$2 は $4 の $5 番目の<|在庫|>|}"),
            ("en", "let", {"let": {"body": {"atom": text_atom("$0 が $1 以上ある かつ $2 は満杯", [False, False, True, False, True, False])},
                      "bindings": [
                          {"hole": 0, "primed": False, "term": {"field": {"of": {"index": {"map": {"arg": 3}, "key": {"arg": 5}}}, "name": "在庫"}}},
                          {"hole": 2, "primed": True, "term": {"field": {"of": {"index": {"map": {"arg": 4}, "key": {"arg": 5}}}, "name": "在庫"}}}]}},
             [False, False, True, False, True, False],
             "{|[|$0 が $1 以上ある かつ $2 は満杯|], where $0 is <|在庫|> of entry $5 of $3, $2 is <|在庫|> of entry $5 of $4|}"),
        ]
        for language, name, form, primed, want in cases:
            with self.subTest(language=language, case=name):
                # Setup
                h = handle(language)

                # Execute
                got = h({"op": "render", "form": form, "role": "guard", "primed": primed})

                # Assert
                self.assertEqual({"atom": text_atom(want, primed)}, got)

    def test_a_nested_access_has_exactly_one_reading_and_round_trips(self):
        def a(i):
            return {"arg": i}

        def index(m, k):
            return {"index": {"map": m, "key": k}}

        def field(of, name):
            return {"field": {"of": of, "name": name}}
        terms = {
            "an index of an index": (index(index(a(1), a(2)), a(3)),
                                     {"ja": "$1 の $2 番目 の $3 番目", "en": "entry $3 of entry $2 of $1"}),
            "an index by an index": (index(a(1), index(a(2), a(3))),
                                     {"ja": "$1 の $2 の $3 番目 番目", "en": "entry entry $3 of $2 of $1"}),
            "a field of a field": (field(field(a(1), "f"), "g"), {"ja": "$1 の<|f|>の<|g|>", "en": "<|g|> of <|f|> of $1"}),
            "an index by a field": (index(a(1), field(a(2), "k")), {"ja": "$1 の $2 の<|k|> 番目", "en": "entry <|k|> of $2 of $1"}),
            "a field of an index": (field(index(a(1), a(2)), "f"), {"ja": "$1 の $2 番目の<|f|>", "en": "<|f|> of entry $2 of $1"}),
        }
        verbs = {"ja": ("{|$0 は", "に等しい|}"), "en": ("{|$0 equals ", "|}")}
        for name, (term, texts) in terms.items():
            for language in LANGUAGES:
                with self.subTest(language=language, case=name):
                    # Setup
                    form = {"eq": [a(0), term]}
                    primed = [False] * 4
                    before, after = verbs[language]
                    h = handle(language)

                    # Execute
                    rendered = h({"op": "render", "form": form, "role": "guard", "primed": primed})
                    got = h({"op": "lift", "atom": text_atom(before + texts[language] + after, primed), "role": "guard"})

                    # Assert
                    self.assertEqual({"atom": text_atom(before + texts[language] + after, primed)}, rendered)
                    self.assertEqual(form, got["lifted"])

    def test_a_let_binding_one_hole_twice_is_an_error(self):
        for language, text in (("ja", "{|[|$0 > 0|]、ただし $0 は $1、$0 は $2|}"), ("en", "{|[|$0 > 0|], where $0 is $1, $0 is $2|}")):
            with self.subTest(language):
                # Setup
                h = handle(language)

                # Execute
                got = h({"op": "lift", "atom": text_atom(text, [False, False, False]), "role": "guard"})

                # Assert
                self.assertIn("each hole bound once", got.get("error", ""))

    def test_a_text_of_more_than_one_reading_is_an_error(self):
        # Setup: a spelling whose index template reads an index of an index
        # and an index by an index alike.
        from csdfbmc import nl_glue
        spelling = nl_glue.Spelling("en", nl_glue.MARKERS)
        spelling.tokens = dict(spelling.tokens, index=nl_glue.template_tokens("{0} of {1}"))
        text = nl_glue.joined_text(text_atom("{|$0 equals $1 of $2 of $3|}", [False] * 4))

        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "more than one reading"):
            spelling.lift(text, [False] * 4)

    def test_text_holding_a_marker_bracket_but_no_exact_phrase_is_an_error_naming_the_nearest_construct(self):
        cases = [
            # language, case, text, nearest
            ("ja", "spaced otherwise", "{|$0 は 0に等しい|}", "eq"),
            ("ja", "a literal written otherwise", "{|$0 は0.0e0に等しい|}", "eq"),
            ("ja", "an unclosed marker", "{|$0 は0に含まれない", "notin"),
            ("ja", "text after a marker", "{|$0 は空である|}ので", "empty"),
            ("ja", "no phrase of a construct", "{|$0 は0に近い|}", "eq"),
            ("en", "a name unquoted", "{|$0 is in the state Busy|}", "at"),
            ("en", "a closing bracket alone", "$0 is empty|}", "empty"),
            ("ja", "a conjunction unspaced", "{|$0 は空である|}かつ[|$0 は古い|]", "empty"),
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
            ("ja", "another language's version 1 phrase", "⟦$0 equals 0⟧"),
            ("en", "a sentence", "$0 equals 0"),
            ("en", "a version 1 quoted atom alone", "“$0 is ready”"),
            ("ja", "a question mark in a sentence", "正しい?はい"),
            ("ja", "a version 1 phrase", "〔$0 は0に等しい〕"),
            ("ja", "a version 1 marker quote in a sentence", "〔注〕 です"),
            ("ja", "escaped bracket tokens", "$0 は \\{|0\\|} \\[| \\(| \\<| \\|] \\|) \\|> に等しい"),
            ("ja", "a bracketed atom alone", "[|$0 は古い|]"),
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
            ("ja", "an atom holding its closing bracket",
             {"exists": {"type": "Nat", "bound": 0, "body": {"atom": text_atom("$0 |]", [False])}}}, [False], "|]"),
            ("en", "an atom holding an unclosed bracket",
             {"exists": {"type": "Nat", "bound": 0, "body": {"atom": text_atom("$0 [|", [False])}}}, [False], "[|"),
            ("en", "an atom ending in a backslash",
             {"exists": {"type": "Nat", "bound": 0, "body": {"atom": text_atom("$0 \\", [False])}}}, [False], "backslash"),
            ("en", "a conjunction holding a conjunction",
             {"and": [{"empty": [{"arg": 0}]}, {"and": [{"empty": [{"arg": 0}]}, {"empty": [{"arg": 0}]}]}]}, [False],
             "conjunction"),
            ("ja", "a name holding a bracket", {"at": [{"arg": 0}, "A|>"]}, [False], "|>"),
            ("ja", "a name holding another bracket", {"at": [{"arg": 0}, "A{|"]}, [False], "{|"),
        ]
        for language, name, form, primed, said in cases:
            with self.subTest(language=language, case=name):
                # Setup
                h = handle(language)

                # Execute
                got = h({"op": "render", "form": form, "role": "guard", "primed": primed})

                # Assert
                self.assertIn(said, got.get("error", ""))

    def test_a_clause_holding_a_bracket_not_of_the_clause_shape_is_an_error(self):
        shape = "is not of the shape of a clause"
        cases = [
            # language, case, text, said
            ("ja", "text before an atom", "前置き [|$0 は古い|]", shape),
            ("ja", "a conjunction unspaced", "[|$0 は古い|]かつ[|$0 は新しい|]", shape),
            ("ja", "a conjunction spaced twice", "[|$0 は古い|]  かつ [|$0 は新しい|]", shape),
            ("ja", "a trailing conjunction", "[|$0 は古い|] かつ ", shape),
            ("ja", "a clause across a literal \\n", "[|$0 は古い|] かつ\\n[|$0 は新しい|]", shape),
            ("en", "a group at the top", "(|[|$0 is old|] and [|$0 is new|]|)", shape),
            ("en", "a name at the top", "<|Busy|>", shape),
            ("en", "an unclosed atom", "[|$0 is old", shape),
            ("en", "an atom whose closing bracket is escaped", "[|$0 is old\\|]", shape),
            ("en", "a closing atom bracket alone", "$0 is old|]", shape),
            ("en", "an atom closed by a marker bracket", "[|$0 is empty|}", "nearest is the construct empty"),
        ]
        for language, name, text, said in cases:
            with self.subTest(language=language, case=name):
                # Setup
                h = handle(language)

                # Execute
                got = h({"op": "lift", "atom": text_atom(text, [False]), "role": "guard"})

                # Assert
                self.assertIn(said, got.get("error", ""))

    def test_a_clause_lifts_to_the_form_it_spells(self):
        cases = [
            # case, text, lifted
            ("a marker keeps its atom's text as written between its brackets",
             "{|<|T|>型の$0 が存在して[|$0 は[|内側|]と\\|]を持ち ?c と {|x を含む|]|}",
             {"exists": {"type": "T", "bound": 0, "body": {
                 "atom": text_atom("$0 は[|内側|]と\\|]を持ち ?c と {|x を含む", [False])}}}),
            ("a conjunction of atoms lifts as their conjunction", "[|$0 は古い|] かつ [|?c は $0 にある|]",
             {"and": [{"atom": text_atom("$0 は古い", [False])}, {"atom": text_atom("?c は $0 にある", [False])}]}),
        ]
        for name, text, lifted in cases:
            with self.subTest(case=name):
                # Setup
                h = handle("ja")

                # Execute
                got = h({"op": "lift", "atom": text_atom(text, [False]), "role": "guard"})

                # Assert
                self.assertEqual(lifted, got["lifted"])

    def test_an_atom_holding_a_bracket_lifts_from_its_rendering(self):
        cases = [
            # language, case, text
            ("ja", "a marker bracket pair", "{|x|}"),
            ("ja", "a marker's exact rendering", "{|$0 は0に等しい|}"),
            ("ja", "a conjunction of bracketed atoms", "[|p|] かつ [|q|]"),
            ("en", "a conjunction of a marker and an atom", "{|$0 is empty|} and [|$0 is old|]"),
        ]
        for language, name, text in cases:
            with self.subTest(language=language, case=name):
                # Setup
                h = handle(language)
                form = {"atom": text_atom(text, [False])}

                # Execute
                rendered = h({"op": "render", "form": form, "role": "guard", "primed": [False]})
                got = h({"op": "lift", "atom": rendered["atom"], "role": "guard"})

                # Assert
                self.assertEqual(form, got["lifted"])

    def test_a_lift_asking_for_version_1_reads_version_1_only(self):
        cases = [
            # language, case, text, lifted
            ("ja", "a conjunction", "〔$0 は空である〕かつ「$0 は古い」",
             {"and": [{"empty": [{"arg": 0}]}, {"atom": text_atom("$0 は古い", [False])}]}),
            ("en", "at", "⟦$0 is in the state ‘Busy’ or ‘Done’⟧", {"at": [{"arg": 0}, "Busy", "Done"]}),
            ("ja", "a version 2 phrase", "{|$0 は空である|}", None),
        ]
        for language, name, text, lifted in cases:
            with self.subTest(language=language, case=name):
                # Setup
                h = handle(language)

                # Execute
                got = h({"op": "lift", "atom": text_atom(text, [False]), "role": "guard", "markers": "1"})

                # Assert
                self.assertEqual(lifted, got["lifted"])

    def test_a_lift_asking_for_a_version_the_glue_does_not_read_is_an_error(self):
        # Setup
        h = handle("ja")

        # Execute
        got = h({"op": "lift", "atom": text_atom("$0 は古い", [False]), "role": "guard", "markers": "0"})

        # Assert
        self.assertIn("marker version 0", got.get("error", ""))

    def test_the_bracket_tokens_of_a_text(self):
        cases = [
            # case, text, tokens, bracketed
            ("none", "a b", [None, None, None], False),
            ("adjacent tokens", "[||]{|", ["[|", "|]", "{|"], True),
            ("an escaped token", "\\{|x", ["\\{|", None], False),
            ("an escape and a token", "\\|]|]", ["\\|]", "|]"], True),
            ("a trailing backslash", "a\\", [None, None], False),
            ("a backslash before no token", "\\x<|", [None, None, "<|"], True),
        ]
        spelling = nl_glue.Spelling("en", nl_glue.MARKERS)
        for name, text, tokens, bracketed in cases:
            with self.subTest(case=name):
                # Execute
                got = (list(spelling.scan(text)), spelling.bracketed(text))

                # Assert
                self.assertEqual((tokens, bracketed), got)

    def test_no_evaluation_is_provided(self):
        # Setup
        h = handle("ja")

        # Execute
        got = h({"op": "guard", "atom": text_atom("$0 は0に等しい", [False]), "values": [[0]]})

        # Assert
        self.assertIn("error", got)


class CommandTest(unittest.TestCase):
    """Run as csdfglue-ja or csdfglue-en, a glue reads no definitions."""

    def test_a_defs_is_refused_with_exit_2_before_hello(self):
        for language in LANGUAGES:
            with self.subTest(language):
                # Setup
                stdout, stderr = io.StringIO(), io.StringIO()

                # Execute
                status = nl_glue.command([language, "defs.txt"], io.StringIO('{"op": "hello", "protocol": 3}\n'), stdout, stderr)

                # Assert
                self.assertEqual(2, status)
                self.assertEqual("", stdout.getvalue())
                self.assertIn(f"csdfglue-{language}", stderr.getvalue())
                self.assertIn("defs.txt", stderr.getvalue())

    def test_without_defs_its_hello_says_its_language(self):
        for language in LANGUAGES:
            with self.subTest(language):
                # Setup
                stdout = io.StringIO()

                # Execute
                status = nl_glue.command([language], io.StringIO('{"op": "hello", "protocol": 3}\n'), stdout, io.StringIO())

                # Assert
                self.assertEqual(0, status)
                self.assertEqual(language, json.loads(stdout.getvalue())["language"])

    def test_a_missing_or_unknown_language_is_a_usage_error_with_exit_1(self):
        for name, argv in {"missing": [], "unknown": ["fr"]}.items():
            with self.subTest(name):
                # Setup
                stdout, stderr = io.StringIO(), io.StringIO()

                # Execute
                status = nl_glue.command(argv, io.StringIO('{"op": "hello", "protocol": 3}\n'), stdout, stderr)

                # Assert
                self.assertEqual(1, status)
                self.assertEqual("", stdout.getvalue())
                self.assertIn("usage:", stderr.getvalue())
                self.assertNotIn("Traceback", stderr.getvalue())


if __name__ == "__main__":
    unittest.main()
