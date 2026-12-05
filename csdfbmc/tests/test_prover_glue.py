"""The reference proof glue answers define: an atom by its text, a function
or a type by the definitions module it is given."""
import os
import tempfile
import unittest

from csdfbmc.prover_glue import evaluator


def atom(text: list[str], holes: list[int], primed: list[bool]) -> dict:
    return {"text": text, "holes": holes, "primed": primed}


class ProverGlueTest(unittest.TestCase):
    def setUp(self):
        fd, self.defs = tempfile.mkstemp(suffix=".py")
        with os.fdopen(fd, "w") as f:
            f.write('DEFINITIONS = {"next": "$_0 + 1", "Nat": "$_0 \\\\<ge> 0"}\n')
        self.handle = evaluator(["isabelle", self.defs])

    def tearDown(self):
        os.remove(self.defs)

    def test_hello_names_the_prover_and_provides_proof(self):
        # Execute
        answer = self.handle({"op": "hello", "protocol": 3})

        # Assert
        self.assertEqual({"language": "isabelle", "protocol": 3, "provides": ["proof", "rendering"], "markers": "1",
                          "reads": ["1"], "supports": ["lift"]}, answer)

    def test_define_gives_the_text_with_the_params(self):
        tests = {
            "an atom": ({"atom": atom(["", " > ", ""], [1, 0], [False, False])}, ["p1", "p2"], "p2 > p1"),
            "a function, by its call": ({"function": "next"}, ["p1"], "next p1"),
            "a function of two arguments": ({"function": "pair"}, ["p1", "p2"], "pair p1 p2"),
            "a function of none": ({"function": "origin"}, [], "origin"),
            "a type": ({"type": "Nat"}, ["p1"], "p1 \\<ge> 0"),
            "no target": ({"type": "Nat"}, ["v"], "v \\<ge> 0"),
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

    def test_without_a_definitions_module_only_atoms_are_defined(self):
        # Setup
        handle = evaluator(["lean"])
        handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "define", "type": "Nat", "name": "c", "params": ["p1"]})

        # Assert
        self.assertEqual({"definition": None}, answer)

    def test_a_prover_it_does_not_know_is_refused(self):
        with self.assertRaises(SystemExit):
            evaluator(["coq"])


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
        }
        for (prover, name), (form, primed, want) in tests.items():
            with self.subTest(f"{prover}: {name}"):
                # Execute
                answer = self.handler(prover)({"op": "render", "form": form, "role": "post", "primed": primed})

                # Assert
                self.assertEqual({"atom": want}, answer)

    def test_lift_reads_an_application_spaced_otherwise(self):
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
                # Execute
                answer = self.handler("isabelle")({"op": "lift", "role": "guard", "atom": a})

                # Assert
                self.assertIn("error", answer)


if __name__ == "__main__":
    unittest.main()
