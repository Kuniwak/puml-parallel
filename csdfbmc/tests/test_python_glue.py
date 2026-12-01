"""The reference glue answers the requests of the protocol about atoms: text
with holes, whose values come by the index of their argument."""
import os
import tempfile
import unittest

from csdfbmc.python_glue import Glue, evaluator
from csdfbmc.values import FrozenMap, Instance


def atom(text: list[str], holes: list[int], primed: list[bool]) -> dict:
    return {"text": text, "holes": holes, "primed": primed}


class PythonGlueAtomTest(unittest.TestCase):
    def setUp(self):
        self.handle = evaluator([])
        self.handle({"op": "hello", "protocol": 3})

    def test_a_guard_is_evaluated_per_list_of_values(self):
        tests = {
            "two lists of values": (atom(["", " > ", ""], [0, 1], [False, False]), [[3, 2], [1, 2]], [True, False]),
            "no holes": (atom(["1 < 2"], [], []), [[]], [True]),
            "holes read inside a generator expression": (
                atom(["all(", "[k] == ", "[k] for k in ('a', 'b'))"], [0, 1], [False, False]),
                [[{"a": 1, "b": 2}, {"a": 1, "b": 2}], [{"a": 1, "b": 2}, {"a": 1, "b": 3}]], [True, False]),
            "holes read inside a comprehension": (
                atom(["[x + ", " for x in (1, 2)] == [2, 3]"], [0], [False]), [[1], [2]], [True, False]),
        }
        for name, (a, values, want) in tests.items():
            with self.subTest(name):
                # Setup
                request = {"op": "guard", "atom": a, "values": values}

                # Execute
                answer = self.handle(request)

                # Assert
                self.assertEqual({"results": want}, answer)

    def test_a_post_gives_the_values_after_the_step_per_list_of_values_before_it(self):
        tests = {
            "one value, by ==": (atom(["", " == ", " + 1"], [0, 1], [True, False]), [[2]], [[[3]]]),
            "a choice, by in": (atom(["", " in (", ", ", " + 1)"], [0, 1, 1], [True, False]), [[1]], [[[1], [2]]]),
            "two values at once": (atom(["(", ", ", ") == (", ", ", ")"], [0, 1, 2, 3], [True, True, False, False]), [[5, 6]], [[[5, 6]]]),
        }
        for name, (a, values, want) in tests.items():
            with self.subTest(name):
                # Setup
                request = {"op": "post", "atom": a, "values": values}

                # Execute
                answer = self.handle(request)

                # Assert
                self.assertEqual({"results": want}, answer)

    def test_a_post_of_another_shape_is_refused(self):
        tests = {
            "no value after the step on the left": (atom(["", " == ", ""], [0, 1], [False, True]), [[1]],
                                                    "argument 0 is a value before the step"),
            "a value after the step on the right": (atom(["", " == ", ""], [0, 1], [True, True]), [[]], "a post atom of this glue"),
            "not an equation": (atom(["", " > 0"], [0], [True]), [[]], "a post atom of this glue"),
        }
        for name, (a, values, said) in tests.items():
            with self.subTest(name):
                # Execute
                answer = self.handle({"op": "post", "atom": a, "values": values})

                # Assert
                self.assertIn(said, answer["error"])

    def test_a_malformed_request_is_refused(self):
        tests = {
            "text not one piece more than the holes": (
                {"op": "guard", "atom": atom(["", " > 0", ""], [0], [False]), "values": [[1]]}, "one piece of text more than"),
            "a hole reading no argument": (
                {"op": "guard", "atom": atom(["", " > 0"], [1], [False]), "values": [[1]]}, "argument 1"),
            "values of another number than the arguments": (
                {"op": "guard", "atom": atom(["", " > 0"], [0], [False]), "values": [[1, 2]]}, "2 values"),
            "an atom that is not Python": (
                {"op": "guard", "atom": atom(["", " が停止されていない"], [0], [False]), "values": [[1]]}, "SyntaxError"),
            "an atom outside the pure subset": (
                {"op": "guard", "atom": atom(["open(", ")"], [0], [False]), "values": [["f"]]}, "calling open"),
            "text naming what stands for a hole": (
                {"op": "guard", "atom": atom(["_csdf_hole_0 + ", " > 0"], [0], [False]), "values": [[1]]}, "_csdf_hole_"),
            "an unprimed hole on the left of a post": (
                {"op": "post", "atom": atom(["(", ", ", ") == (1, 2)"], [0, 1], [True, False]), "values": [[1]]},
                "argument 1 is a value before the step"),
            "a choice of another length than the values after the step": (
                {"op": "post", "atom": atom(["(", ", ", ") in [(1, 2, 3)]"], [0, 1], [True, True]), "values": [[]]},
                "3 values"),
        }
        for name, (request, said) in tests.items():
            with self.subTest(name):
                # Execute
                answer = self.handle(request)

                # Assert
                self.assertIn(said, answer.get("error", ""))

    def test_symmetric_says_whether_an_atom_tells_two_ids_apart(self):
        tests = {
            "an ID looked up": (atom(["", " in ", ""], [0, 1], [False, False]), [1], True, None),
            "an ID compared with a constant": (atom(["", " == 'a1'"], [0], [False]), [], False, "'a1'"),
            "an ID ordered": (atom(["", " < ", "['x']"], [0, 1], [False, False]), [1], False, "argument 0 is ordered"),
        }
        for name, (a, maps, symmetric, said) in tests.items():
            with self.subTest(name):
                # Setup
                request = {"op": "symmetric", "atom": a, "params": [0], "maps": maps, "groups": [["a1", "a2"]]}

                # Execute
                answer = self.handle(request)

                # Assert
                why = answer.get("why")
                self.assertEqual(symmetric, answer["symmetric"])
                self.assertEqual(said is None, why is None)
                self.assertIn(said or "", why or "")


class LintTest(unittest.TestCase):
    """lint says, without values, whether an atom is Python of the pure
    subset in its role, reading only its holes, the builtins and the
    definitions."""

    def test_lint_says_why_an_atom_is_not_of_the_language(self):
        tests = {
            "a guard": (atom(["", " > 0"], [0], [False]), "guard", None),
            "a post": (atom(["", " == ", " + 1"], [0, 1], [True, False]), "post", None),
            "a name bound by a comprehension": (atom(["all(x > 0 for x in ", ")"], [0], [False]), "guard", None),
            "a builtin": (atom(["len(", ") > 0"], [0], [False]), "guard", None),
            "not Python": (atom(["", " >"], [0], [False]), "guard", "SyntaxError"),
            "a float": (atom(["", " > 1.5"], [0], [False]), "guard", "float"),
            "a post of another shape": (atom(["", " > 1"], [0], [True]), "post", "a post atom of this glue is"),
            "an undefined name": (atom(["", " > LIMIT"], [0], [False]), "guard", "LIMIT"),
            "a hole read past the arguments": (atom(["", " > 0"], [1], [False]), "guard", "hole 0 reads argument 1"),
        }
        handle = evaluator([])
        handle({"op": "hello", "protocol": 3})
        for name, (a, role, said) in tests.items():
            with self.subTest(name):
                # Execute
                answer = handle({"op": "lint", "atom": a, "role": role})

                # Assert
                self.assertEqual(said is None, answer.get("ok"), answer)
                self.assertIn(said or "", answer.get("why", ""))

    def test_lint_refuses_a_role_it_does_not_know(self):
        # Setup
        handle = evaluator([])
        handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "lint", "atom": atom(["", " > 0"], [0], [False]), "role": "Post"})

        # Assert
        self.assertIn("'guard' or 'post'", answer.get("error", ""))

    def test_lint_reads_the_names_of_the_definitions(self):
        # Setup
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        path = os.path.join(d.name, "defs.py")
        with open(path, "w", encoding="utf-8") as f:
            f.write("LIMIT = 1\n")
        handle = evaluator([path])
        handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "lint", "atom": atom(["", " > LIMIT"], [0], [False]), "role": "guard"})

        # Assert
        self.assertEqual({"ok": True}, answer)


class InputsTest(unittest.TestCase):
    """An input function is a function of the glue's definitions, returning
    the valuations of the fields it gives."""

    def test_an_input_function_of_the_definitions_is_called_per_list_of_values(self):
        # Setup
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        path = os.path.join(d.name, "defs.py")
        with open(path, "w", encoding="utf-8") as f:
            f.write("def Jobs(n, m):\n    return [(n + m, 0), (n, 1)]\n")
        handle = evaluator([path])
        hello = handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "inputs", "function": "Jobs", "values": [[1, 2], [0, 0]]})

        # Assert
        self.assertIn("inputs", hello["supports"])
        self.assertEqual({"results": [[[3, 0], [1, 1]], [[0, 0], [0, 1]]]}, answer)

    def test_a_function_of_the_definitions_tells_where_an_instance_is_by_at(self):
        # Setup: the entries of the map m at the view open.
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        path = os.path.join(d.name, "defs.py")
        with open(path, "w", encoding="utf-8") as f:
            f.write("def Open(m):\n    return [(k,) for k in m if at(m[k], \"open\")]\n")
        glue = Glue([path])

        def instance(view):
            return Instance(at=[view], views=["open", "shut"])

        # Execute
        got = glue.inputs("Open", [FrozenMap({"a": instance("open"), "b": instance("shut")})])

        # Assert
        self.assertEqual([["a"]], got)

    def test_a_definitions_module_defining_at_is_refused(self):
        # Setup
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        path = os.path.join(d.name, "defs.py")
        with open(path, "w", encoding="utf-8") as f:
            f.write("def at(r, v):\n    return True\n")

        # Execute
        with self.assertRaises(ValueError) as caught:
            Glue([path])

        # Assert
        self.assertIn("defines at, which the glue gives its functions; give it another name", str(caught.exception))

    def _defs(self, source: str) -> str:
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        path = os.path.join(d.name, "defs.py")
        with open(path, "w", encoding="utf-8") as f:
            f.write(source)
        return path

    def test_a_function_of_the_definitions_enumerates_a_type_of_types_by_type_values(self):
        # Setup: TYPES gives Prio as a sample; type_values gives the sample.
        glue = Glue([self._defs("from csdfbmc.values import sample\n"
                                'TYPES = {"Prio": sample([0, 1], [2])}\n'
                                'def Jobs(n):\n    return [(n + 1, p) for p in type_values("Prio")]\n')])

        # Execute
        got = glue.inputs("Jobs", [3])

        # Assert
        self.assertEqual([[4, 0], [4, 1]], got)

    def test_type_values_of_a_type_types_has_not_is_a_key_error_naming_it(self):
        # Setup
        glue = Glue([self._defs('TYPES = {"Prio": [0, 1]}\ndef Jobs(n):\n    return [(p,) for p in type_values("Lane")]\n')])

        # Execute
        with self.assertRaises(KeyError) as caught:
            glue.inputs("Jobs", [0])

        # Assert
        self.assertIn("Lane is no type of TYPES", str(caught.exception))

    def test_a_definitions_module_defining_type_values_is_refused(self):
        # Setup
        path = self._defs("def type_values(t):\n    return []\n")

        # Execute
        with self.assertRaises(ValueError) as caught:
            Glue([path])

        # Assert
        self.assertIn("defines type_values, which the glue gives its functions; give it another name", str(caught.exception))

    def test_a_name_that_is_no_function_of_the_definitions_is_an_error(self):
        tests = {
            "a name nothing defines": ("Jobs", "no input function Jobs among the definitions"),
            "a builtin of the glue": ("len", "len is a builtin of the glue, not an input function of the definitions; give the input function another name"),
        }
        for name, (function, said) in tests.items():
            with self.subTest(name):
                # Setup
                handle = evaluator([])
                handle({"op": "hello", "protocol": 3})

                # Execute
                answer = handle({"op": "inputs", "function": function, "values": [[1]]})

                # Assert
                self.assertIn(said, answer.get("error", ""))


class DefinitionsTest(unittest.TestCase):
    """The glue's arguments are modules whose public names every atom may use."""

    def test_an_atom_evaluates_with_the_definitions(self):
        # Setup
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        path = os.path.join(d.name, "defs.py")
        with open(path, "w", encoding="utf-8") as f:
            f.write("STEP = 1\ndef step(n):\n    return n + STEP\n")
        handle = evaluator([path])
        handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "guard", "atom": atom(["step(", ") > STEP"], [0], [False]), "values": [[1]]})

        # Assert
        self.assertEqual({"results": [True]}, answer)


if __name__ == "__main__":
    unittest.main()
