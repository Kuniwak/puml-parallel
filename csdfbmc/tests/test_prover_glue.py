"""The reference proof glue answers define: an atom by its text, a function
by its call; and defs by its DEFS, a theory of its prover, under its base
name."""
import io
import json
import os
import tempfile
import unittest

from csdfbmc.prover_glue import command, evaluator


def atom(text: list[str], holes: list[int], primed: list[bool]) -> dict:
    return {"text": text, "holes": holes, "primed": primed}


DEFS = 'theory CsdfDefs imports Csdf_Value begin\ndefinition next :: "val \\<Rightarrow> val" where "next v \\<equiv> v"\nend\n'


class ProverGlueTest(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.TemporaryDirectory()
        self.defs = os.path.join(self.dir.name, "CsdfDefs.thy")
        with open(self.defs, "w", encoding="utf-8") as f:
            f.write(DEFS)
        self.handle = evaluator(["isabelle", self.defs])

    def tearDown(self):
        self.dir.cleanup()

    def test_hello_names_the_prover_and_provides_proof(self):
        # Setup: setUp starts the glue of isabelle with DEFS.

        # Execute
        answer = self.handle({"op": "hello", "protocol": 3})

        # Assert
        self.assertEqual({"language": "isabelle", "protocol": 3, "provides": ["proof", "rendering"], "markers": "2",
                          "reads": ["1", "2"], "supports": ["lift"]}, answer)

    def test_define_gives_the_text_with_the_params(self):
        tests = {
            "an atom": ({"atom": atom(["", " > ", ""], [1, 0], [False, False])}, ["p1", "p2"], "p2 > p1"),
            "a function, by its call": ({"function": "next"}, ["p1"], "next p1"),
            "a function of two arguments": ({"function": "pair"}, ["p1", "p2"], "pair p1 p2"),
            "a function of none": ({"function": "origin"}, [], "origin"),
            "a type, left declared": ({"type": "Nat"}, ["p1"], None),
            "no target": ({"function": "next"}, ["v"], "next v"),
        }
        self.handle({"op": "hello", "protocol": 3})
        for name, (entity, params, want) in tests.items():
            with self.subTest(name):
                # Setup
                request = {"op": "define", "name": "c", "params": params} | entity
                if name != "no target":
                    request["target"] = "isabelle"

                # Execute
                answer = self.handle(request)

                # Assert
                self.assertEqual({"definition": want}, answer)

    def test_define_refuses_another_target(self):
        # Setup
        self.handle({"op": "hello", "protocol": 3})

        # Execute
        answer = self.handle({"op": "define", "target": "lean", "type": "Nat", "name": "c", "params": ["p1"]})

        # Assert
        self.assertIn("error", answer)
        self.assertIn("lean", answer["error"])

    def test_defs_is_the_defs_verbatim_under_its_base_name(self):
        # Setup
        self.handle({"op": "hello", "protocol": 3})

        # Execute
        answer = self.handle({"op": "defs"})

        # Assert
        self.assertEqual({"files": {"CsdfDefs.thy": DEFS}}, answer)

    def test_without_defs_defs_is_no_file(self):
        # Setup
        handle = evaluator(["lean"])
        handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "defs"})

        # Assert
        self.assertEqual({"files": {}}, answer)

    def test_prelude_is_no_request_of_it(self):
        # Setup
        self.handle({"op": "hello", "protocol": 3})

        # Execute
        answer = self.handle({"op": "prelude"})

        # Assert
        self.assertIn("error", answer)

    def test_a_prover_it_does_not_know_is_refused(self):
        # Setup: no glue is started.

        # Execute, Assert
        with self.assertRaises(ValueError):
            evaluator(["coq"])


class CommandTest(unittest.TestCase):
    """Run as csdfglue-isabelle or csdfglue-lean."""

    def test_an_argument_it_cannot_run_with_exits_with_its_status_before_hello(self):
        tests = {
            "DEFS it cannot read": (["isabelle", "/no/such/defs.thy"], 2, ["csdfglue-isabelle", "/no/such/defs.thy"]),
            "more than one DEFS": (["lean", "a.lean", "b.lean"], 1, ["usage:"]),
            "an unknown prover": (["coq"], 1, ["usage:"]),
            "no prover": ([], 1, ["usage:"]),
        }
        for name, (argv, want_status, want_said) in tests.items():
            with self.subTest(name):
                # Setup
                stdout, stderr = io.StringIO(), io.StringIO()

                # Execute
                status = command(argv, io.StringIO('{"op": "hello", "protocol": 3}\n'), stdout, stderr)

                # Assert
                self.assertEqual(want_status, status)
                self.assertEqual("", stdout.getvalue())
                for said in want_said:
                    self.assertIn(said, stderr.getvalue())

    def test_a_defs_not_named_after_a_theory_of_its_own_exits_2_before_hello(self):
        tests = {
            "a name no theory has": ("isabelle", "csdf-defs.thy", "csdf-defs"),
            "a name no module has": ("lean", "csdf-defs.lean", "csdf-defs"),
            "a name beginning with a digit": ("isabelle", "1Defs.thy", "1Defs"),
            "a file of another prover": ("isabelle", "CsdfDefs.lean", "CsdfDefs.lean"),
            "the base theory's name": ("isabelle", "Csdf_Value.thy", "Csdf_Value"),
            "the base module's name": ("lean", "CsdfValue.lean", "CsdfValue"),
        }
        for name, (prover, base, want_said) in tests.items():
            with self.subTest(name), tempfile.TemporaryDirectory() as d:
                # Setup
                path = os.path.join(d, base)
                with open(path, "w", encoding="utf-8") as f:
                    f.write("")
                stdout, stderr = io.StringIO(), io.StringIO()

                # Execute
                status = command([prover, path], io.StringIO('{"op": "hello", "protocol": 3}\n'), stdout, stderr)

                # Assert
                self.assertEqual(2, status)
                self.assertEqual("", stdout.getvalue())
                self.assertIn(want_said, stderr.getvalue())

    def test_its_hello_says_its_prover(self):
        for prover in ("isabelle", "lean"):
            with self.subTest(prover):
                # Setup
                stdout = io.StringIO()

                # Execute
                status = command([prover], io.StringIO('{"op": "hello", "protocol": 3}\n'), stdout, io.StringIO())

                # Assert
                self.assertEqual(0, status)
                self.assertEqual(prover, json.loads(stdout.getvalue())["language"])


class ProverRenderingTest(unittest.TestCase):
    """The glue renders a construct as an application of the skeleton's
    csdf_* constant and lifts exactly that application back
    (docs/NO_BUILTIN_SYNTAX.md, Proof glues)."""

    def handler(self, prover: str):
        handle = evaluator([prover])
        handle({"op": "hello", "protocol": 3})
        return handle

    def test_render_spells_an_application_of_the_skeletons_constant(self):
        tests = {
            ("isabelle", "eq of a literal"): ({"eq": [{"arg": 0}, {"value": 0}]}, [True],
                                              atom(["csdf_eq ", " (ValInt 0)"], [0], [True])),
            ("lean", "eq of a literal"): ({"eq": [{"arg": 0}, {"value": 0}]}, [True],
                                          atom(["csdf_eq ", " (Val.ValInt 0)"], [0], [True])),
            ("isabelle", "at of two states"): ({"at": [{"arg": 0}, "Busy", "Done"]}, [False],
                                               atom(["csdf_at ", " [''Busy'', ''Done'']"], [0], [False])),
            ("lean", "at of two states"): ({"at": [{"arg": 0}, "Busy", "Done"]}, [False],
                                           atom(["csdf_at ", ' ["Busy", "Done"]'], [0], [False])),
            ("isabelle", "a conjunction in a form argument"): (
                {"hide": {"body": {"and": [{"empty": [{"arg": 0}]}, {"atom": atom(["", " > 0"], [1], [True, False])}]},
                          "field": 1}}, [True, False],
                atom(["csdf_hide (csdf_empty ", " \\<and> (", " > 0)) ", ""], [0, 1, 1], [True, False])),
            ("lean", "a conjunction in a form argument"): (
                {"hide": {"body": {"and": [{"empty": [{"arg": 0}]}, {"atom": atom(["", " > 0"], [1], [True, False])}]},
                          "field": 1}}, [True, False],
                atom(["csdf_hide (csdf_empty ", " ∧ (", " > 0)) ", ""], [0, 1, 1], [True, False])),
            ("isabelle", "any_value"): ({"any_value": {"var": 0, "type": "Nat"}}, [True], atom(["csdf_any_value ", " ''Nat''"], [0], [True])),
            ("lean", "any_value"): ({"any_value": {"var": 0, "type": "Nat"}}, [True], atom(["csdf_any_value ", ' "Nat"'], [0], [True])),
            ("isabelle", "let"): (
                {"let": {"body": {"atom": atom(["", " > 0"], [0], [False, False, False])},
                         "bindings": [{"hole": 0, "primed": False, "term": {"index": {"map": {"arg": 1}, "key": {"arg": 2}}}}]}},
                [False, False, False],
                atom(["csdf_let (", " > 0) [(", ", (csdf_index ", " ", "))]"], [0, 0, 1, 2], [False, False, False])),
        }
        for (prover, name), (form, primed, want) in tests.items():
            with self.subTest(f"{prover}: {name}"):
                # Setup: the glue is started by handler.

                # Execute
                answer = self.handler(prover)({"op": "render", "form": form, "role": "post", "primed": primed})

                # Assert
                self.assertEqual({"atom": want}, answer)

    def test_lift_refuses_a_let_binding_one_hole_twice(self):
        for prover, form in (("isabelle", "csdf_let ("), ("lean", "csdf_let (")):
            with self.subTest(prover):
                # Execute
                answer = self.handler(prover)({"op": "lift", "role": "post", "atom": atom(
                    [form, " > 0) [(", ", ", "), (", ", ", ")]"], [0, 0, 1, 0, 2], [False, False, False])})

                # Assert
                self.assertIn("each hole bound once", answer.get("error", ""))

    def test_lift_reads_an_application_spaced_otherwise(self):
        # Setup: the glue is started by handler.

        # Execute
        answer = self.handler("isabelle")({"op": "lift", "role": "post",
                                           "atom": atom(["csdf_at  ", "   [ ''Busy'' ,''Done'' ]"], [0], [False])})

        # Assert
        self.assertEqual({"lifted": {"at": [{"arg": 0}, "Busy", "Done"]}}, answer)

    def test_lift_leaves_an_atom_of_no_marker_opaque(self):
        tests = {
            "no constant of the skeleton": atom(["", " > 0"], [0], [False]),
            "a marker under a disjunction": atom(["csdf_empty ", " \\<or> ", " > 0"], [0, 1], [False, False]),
        }
        for name, a in tests.items():
            with self.subTest(name):
                # Setup: the glue is started by handler.

                # Execute
                answer = self.handler("isabelle")({"op": "lift", "role": "guard", "atom": a})

                # Assert
                self.assertEqual({"lifted": None}, answer)

    def test_lift_refuses_a_reserved_constant_of_the_wrong_shape(self):
        tests = {
            "no construct": atom(["csdf_nothing ", ""], [0], [False]),
            "too few arguments": atom(["csdf_eq ", ""], [0], [False]),
            "a state that is no string": atom(["csdf_at ", " [Busy]"], [0], [False]),
        }
        for name, a in tests.items():
            with self.subTest(name):
                # Setup: the glue is started by handler.

                # Execute
                answer = self.handler("isabelle")({"op": "lift", "role": "guard", "atom": a})

                # Assert
                self.assertIn("error", answer)


if __name__ == "__main__":
    unittest.main()
