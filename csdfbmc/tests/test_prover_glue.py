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
        self.assertEqual({"language": "isabelle", "protocol": 3, "provides": ["proof"]}, answer)

    def test_define_gives_the_text_with_the_params(self):
        tests = {
            "an atom": ({"atom": atom(["", " > ", ""], [1, 0], [False, False])}, ["p1", "p2"], "p2 > p1"),
            "a function": ({"function": "next"}, ["p1"], "p1 + 1"),
            "a type": ({"type": "Nat"}, ["p1"], "p1 \\<ge> 0"),
            "a function of no definition": ({"function": "prev"}, ["p1"], None),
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


if __name__ == "__main__":
    unittest.main()
