"""The reference glue answers the requests of the protocol about atoms: text
with holes, whose values come by the index of their argument."""
import ast
import copy
import io
import re
import unittest

from csdfbmc.protocol import atom_text, leaves
from csdfbmc.python_glue import Glue, evaluator, main
from csdfbmc.tests import fixture
from csdfbmc.values import FrozenMap, Instance, on_demand_record, sample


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
            "a field holding an ID ordered": (atom(["", "['o'] < 3"], [0], [False]), [], False, "argument 0 is ordered",
                                              {"fields": ["o"], "scalars": []}),
            "a field holding a number ordered": (atom(["", "['n'] < 3"], [0], [False]), [], True, None, {"fields": ["o"], "scalars": []}),
            "any field ordered when none is said to hold no ID": (atom(["", "['n'] < 3"], [0], [False]), [], False, "argument 0 is ordered"),
            "the length of an ID": (atom(["len(", ") < 3"], [0], [False]), [], False, "spelling"),
            "the length of a set of IDs": (atom(["len(", ") < 3"], [0], [False]), [], True, None, {"scalars": []}),
            "an ID plus one": (atom(["", " + 1 == 2"], [0], [False]), [], False, "computed"),
        }
        for name, (a, maps, symmetric, said, *holding) in tests.items():
            with self.subTest(name):
                # Setup
                request = {"op": "symmetric", "atom": a, "params": [0], "maps": maps, "groups": [["a1", "a2"]], **(holding[0] if holding else {})}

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

    def test_lint_function_says_why_a_next_state_function_is_not_of_the_language(self):
        tests = {
            "a list of records": (atom(["[{'n': ", " + 1}]"], [0], [False]), None),
            "a call of a builtin": (atom(["[{'n': max(", ", 0)}]"], [0], [False]), None),
            "a comprehension": (atom(["[{'n': k} for k in range(", ")]"], [0], [False]), None),
            "not Python": (atom(["[{'n': ", " +}]"], [0], [False]), "SyntaxError"),
            "a float": (atom(["[{'n': ", " + 1.5}]"], [0], [False]), "float"),
            "an undefined name": (atom(["Dec(", ")"], [0], [False]), "Dec"),
            "a primed hole": (atom(["[{'n': ", " + 1}]"], [0], [True]), "reading a value after the step"),
            "not Python, with a primed hole": (atom(["[{'n': ", " +}]"], [0], [True]), "reading a value after the step"),
        }
        handle = evaluator([])
        handle({"op": "hello", "protocol": 3})
        for name, (a, said) in tests.items():
            with self.subTest(name):
                # Execute
                answer = handle({"op": "lint_function", "atom": a, "role": "post"})

                # Assert
                self.assertEqual(said is None, answer.get("ok"), answer)
                self.assertIn(said or "", answer.get("why", ""))

    def test_lint_function_refuses_an_atom_without_primed(self):
        # Setup
        handle = evaluator([])
        handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "lint_function", "atom": {"text": ["x"], "holes": []}, "role": "post"})

        # Assert
        self.assertIn("primed", answer.get("error", ""))

    def test_lint_lint_function_and_boundaries_refuse_a_role_they_do_not_read(self):
        tests = {
            "boundaries, a role it does not know": ("boundaries", atom(["", " > 0"], [0], [False]), "Guard", "'guard' or 'post'"),
            "lint, a role it does not know": ("lint", atom(["", " > 0"], [0], [False]), "Post", "'guard' or 'post'"),
            "lint_function, a role other than post": ("lint_function", atom(["[{'n': ", "}]"], [0], [False]), "guard", "'post'"),
        }
        for name, (op, a, role, said) in tests.items():
            with self.subTest(name):
                # Setup
                handle = evaluator([])
                handle({"op": "hello", "protocol": 3})

                # Execute
                answer = handle({"op": op, "atom": a, "role": role})

                # Assert
                self.assertIn(said, answer.get("error", ""))

    def test_lint_reads_the_names_of_the_definitions(self):
        # Setup
        path = fixture.written(self, "defs.py", "LIMIT = 1\n")
        handle = evaluator([path])
        handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "lint", "atom": atom(["", " > LIMIT"], [0], [False]), "role": "guard"})

        # Assert
        self.assertEqual({"ok": True}, answer)


class InputsTest(unittest.TestCase):
    """An input function is a function of the glue's definitions, returning
    the valuations of the fields it gives."""

    def _defs(self, source: str) -> str:
        path = fixture.written(self, "defs.py", source)
        return path

    def test_an_input_function_of_the_definitions_is_called_per_list_of_values(self):
        # Setup
        path = self._defs("def Jobs(n, m):\n    return [(n + m, 0), (n, 1)]\n")
        handle = evaluator([path])
        hello = handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "inputs", "function": "Jobs", "values": [[1, 2], [0, 0]]})

        # Assert
        self.assertIn("inputs", hello["supports"])
        self.assertEqual({"results": [[[3, 0], [1, 1]], [[0, 0], [0, 1]]]}, answer)

    def test_a_function_of_the_definitions_tells_where_an_instance_is_by_at(self):
        # Setup: the entries of the map m at the view open.
        path = self._defs("def Open(m):\n    return [(k,) for k in m if at(m[k], \"open\")]\n")
        glue = Glue([path])

        def instance(view):
            return Instance(at=[view], views=["open", "shut"])

        # Execute
        got = glue.inputs("Open", [FrozenMap({"a": instance("open"), "b": instance("shut")})])

        # Assert
        self.assertEqual([["a"]], got)

    def test_a_definitions_module_defining_at_is_refused(self):
        # Setup
        path = self._defs("def at(r, v):\n    return True\n")

        # Execute
        with self.assertRaises(ValueError) as caught:
            Glue([path])

        # Assert
        self.assertIn("defines at, which the glue gives its functions; give it another name", str(caught.exception))

    def test_a_function_of_the_definitions_enumerates_a_type_of_the_types_given_by_type_values(self):
        # Setup: the checks give Prio as a sample; type_values gives the
        # sample.
        glue = Glue([self._defs('def Jobs(n):\n    return [(n + 1, p) for p in type_values("Prio")]\n')])
        glue.give_types({"Prio": sample([0, 1], [2])})

        # Execute
        got = glue.inputs("Jobs", [3])

        # Assert
        self.assertEqual([[4, 0], [4, 1]], got)

    def test_type_values_raises_what_it_cannot_give_as_spec_type_values_does(self):
        tests = {
            "a type the checks have not": ({"Prio": [0, 1]}, KeyError),
            "an on_demand_record": ({"Lane": on_demand_record(id=["a"])}, TypeError),
            "no types given": (None, ValueError),
        }
        for name, (types, kind) in tests.items():
            with self.subTest(name):
                # Setup
                glue = Glue([self._defs('def Jobs(n):\n    return [(p,) for p in type_values("Lane")]\n')])
                if types is not None:
                    glue.give_types(types)

                # Execute
                with self.assertRaises(kind) as caught:
                    glue.inputs("Jobs", [0])

                # Assert
                self.assertIn("Lane", str(caught.exception))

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
        path = fixture.written(self, "defs.py", "STEP = 1\ndef step(n):\n    return n + STEP\n")
        handle = evaluator([path])
        handle({"op": "hello", "protocol": 3})

        # Execute
        answer = handle({"op": "guard", "atom": atom(["step(", ") > STEP"], [0], [False]), "values": [[1]]})

        # Assert
        self.assertEqual({"results": [True]}, answer)


class CommandTest(unittest.TestCase):
    """Run as csdfglue-python DEFS..., the glue loads DEFS when it starts."""

    def test_a_defs_with_an_error_is_refused_with_exit_2_before_hello(self):
        # Setup
        path = fixture.written(self, "defs.py", "STEP = undefined_name\n")
        stdout, stderr = io.StringIO(), io.StringIO()

        # Execute
        status = main([path], io.StringIO('{"op": "hello", "protocol": 3}\n'), stdout, stderr)

        # Assert
        self.assertEqual(2, status)
        self.assertEqual("", stdout.getvalue())
        self.assertIn(path, stderr.getvalue())
        self.assertIn("undefined_name", stderr.getvalue())


def spelled(text: str, primed: list[bool]) -> dict:
    """The atom text spells, $N a hole reading argument N, its arguments
    primed as primed says."""
    pieces = re.split(r"\$(\d+)", text)
    return {"text": pieces[0::2], "holes": [int(h) for h in pieces[1::2]], "primed": primed}


def arg(i: int) -> dict:
    return {"arg": i}


# Atoms spelling markers as the glue renders them, by the arguments primed,
# with the forms they spell (docs/NO_BUILTIN_SYNTAX.md, Constructs).
MARKERS = {
    "eq of two holes": ("csdfbuiltin.eq($0, $1)", [True, False], {"eq": [arg(0), arg(1)]}),
    "ne": ("csdfbuiltin.ne($0, $1)", [False, False], {"ne": [arg(0), arg(1)]}),
    "in": ("csdfbuiltin.in_($0, $1)", [False, False], {"in": [arg(0), arg(1)]}),
    "notin": ("csdfbuiltin.notin($0, $1)", [False, False], {"notin": [arg(0), arg(1)]}),
    "eq of an integer": ("csdfbuiltin.eq($0, 0)", [True], {"eq": [arg(0), {"value": 0}]}),
    "eq of a negative integer": ("csdfbuiltin.eq($0, -1)", [True], {"eq": [arg(0), {"value": -1}]}),
    "eq of a string": ('csdfbuiltin.eq($0, "待機")', [True], {"eq": [arg(0), {"value": "待機"}]}),
    "eq of a truth value": ("csdfbuiltin.eq($0, True)", [True], {"eq": [arg(0), {"value": True}]}),
    "eq of a tuple": ('csdfbuiltin.eq($0, (1, "a"))', [True], {"eq": [arg(0), {"value": (1, "a")}]}),
    "eq of a one-tuple": ("csdfbuiltin.eq($0, (1,))", [True], {"eq": [arg(0), {"value": (1,)}]}),
    "eq of a map": ('csdfbuiltin.eq($0, {"k": 1})', [True], {"eq": [arg(0), {"value": FrozenMap({"k": 1})}]}),
    "eq of a term": ("csdfbuiltin.eq($0, $1 + 1)", [True, False],
                     {"eq": [arg(0), {"term": {"text": ["", " + 1"], "holes": [1], "primed": [True, False]}}]}),
    "at": ('csdfbuiltin.at($0, "Busy", "Done")', [False], {"at": [arg(0), "Busy", "Done"]}),
    "update": ("csdfbuiltin.update($0, $1, $2, $3)", [True, False, False, False], {"update": [arg(0), arg(1), arg(2), arg(3)]}),
    "frame of no key": ("csdfbuiltin.frame($0, $1)", [True, False], {"frame": [arg(0), arg(1)]}),
    "frame of two keys": ("csdfbuiltin.frame($0, $1, $2, $3)", [True, False, False, False], {"frame": [arg(0), arg(1), arg(2), arg(3)]}),
    "empty": ("csdfbuiltin.empty($0)", [True], {"empty": [arg(0)]}),
    "exists": ('csdfbuiltin.exists("Job", $1, csdfbuiltin.in_($1, $0))', [False, False],
               {"exists": {"type": "Job", "bound": 1, "body": {"in": [arg(1), arg(0)]}}}),
    "exists of an atom": ('csdfbuiltin.exists("Nat", $1, $1 > $0)', [False, False],
                          {"exists": {"type": "Nat", "bound": 1, "body": {"atom": {"text": ["", " > ", ""], "holes": [1, 0], "primed": [False, False]}}}}),
    "inputs": ('csdfbuiltin.inputs("Jobs", ($0,), ($1,))', [False, False], {"inputs": {"function": "Jobs", "in": [0], "fields": [1]}}),
    "promote_inputs": ("csdfbuiltin.promote_inputs(csdfbuiltin.eq($0, $1), $2, $3)", [True, False, False, False],
                       {"promote_inputs": {"body": {"eq": [arg(0), arg(1)]}, "map": arg(2), "key": arg(3)}}),
    "promote": ('csdfbuiltin.promote($2, $3, "a", "b", csdfbuiltin.eq($0, $1))', [True, False, False, False],
                {"promote": {"body": {"eq": [arg(0), arg(1)]}, "map": arg(2), "key": arg(3), "source": "a", "target": "b"}}),
    "create": ('csdfbuiltin.create($2, $3, "b", csdfbuiltin.eq($0, $1))', [True, False, False, False],
               {"create": {"body": {"eq": [arg(0), arg(1)]}, "map": arg(2), "key": arg(3), "target": "b"}}),
    "remove": ('csdfbuiltin.remove($0, $1, "a")', [False, False], {"remove": {"map": arg(0), "key": arg(1), "source": "a"}}),
    "join": ("csdfbuiltin.join(csdfbuiltin.eq($0, $1), csdfbuiltin.empty($2))", [True, False, True],
             {"join": [{"eq": [arg(0), arg(1)]}, {"empty": [arg(2)]}]}),
    "hide": ("csdfbuiltin.hide(csdfbuiltin.eq($0, $1), $1)", [True, False], {"hide": {"body": {"eq": [arg(0), arg(1)]}, "field": 1}}),
    "any_value": ('csdfbuiltin.any_value($0, "Nat")', [True], {"any_value": {"var": 0, "type": "Nat"}}),
    "let": ("csdfbuiltin.let($0 >= $1, $0, csdfbuiltin.index($2, $3), $1, $2)", [False, True, True, False],
            {"let": {"body": {"atom": {"text": ["", " >= ", ""], "holes": [0, 1], "primed": [False, True, True, False]}},
                     "bindings": [{"hole": 0, "primed": False, "term": {"index": {"map": arg(2), "key": arg(3)}}},
                                  {"hole": 1, "primed": True, "term": arg(2)}]}}),
    "a conjunction of markers and an atom": ("csdfbuiltin.eq($0, $1) and $1 > 0 and csdfbuiltin.at($2, \"Busy\")", [True, False, False],
                                             {"and": [{"eq": [arg(0), arg(1)]}, {"atom": {"text": ["", " > 0"], "holes": [1], "primed": [True, False, False]}},
                                                      {"at": [arg(2), "Busy"]}]}),
    "a conjunction holding a disjunction": ("csdfbuiltin.eq($0, $1) and ($1 > 0 or $1 < -1)", [True, False],
                                            {"and": [{"eq": [arg(0), arg(1)]},
                                                     {"atom": {"text": ["(", " > 0 or ", " < -1)"], "holes": [1, 1], "primed": [True, False]}}]}),
    "a conjunction holding a conditional expression": ("csdfbuiltin.eq($0, $1) and ($1 > 0 if $1 else $1 < -1)", [True, False],
                                                       {"and": [{"eq": [arg(0), arg(1)]},
                                                                {"atom": {"text": ["(", " > 0 if ", " else ", " < -1)"], "holes": [1, 1, 1], "primed": [True, False]}}]}),
    "a conjunction holding an assignment expression": ("csdfbuiltin.eq($0, $1) and (x := $1)", [True, False],
                                                       {"and": [{"eq": [arg(0), arg(1)]},
                                                                {"atom": {"text": ["(x := ", ")"], "holes": [1], "primed": [True, False]}}]}),
    "a conjunction holding a conjunction": ("csdfbuiltin.eq($0, $1) and (csdfbuiltin.empty($0) and $1 > 0)", [True, False],
                                            {"and": [{"eq": [arg(0), arg(1)]},
                                                     {"and": [{"empty": [arg(0)]}, {"atom": {"text": ["", " > 0"], "holes": [1], "primed": [True, False]}}]}]}),
}


class RenderingTest(unittest.TestCase):
    """The glue provides rendering: it spells each construct as a call of
    csdfbuiltin, its marker, and lifts exactly those calls back
    (docs/NO_BUILTIN_SYNTAX.md)."""

    def setUp(self):
        self.handle = evaluator([])
        self.hello = self.handle({"op": "hello", "protocol": 3})

    def test_its_hello_says_it_provides_rendering_in_marker_version_2_and_reads_version_1(self):
        # Assert
        self.assertEqual((["evaluation", "rendering"], "2", ["1", "2"]), (self.hello["provides"], self.hello["markers"], self.hello["reads"]))
        self.assertIn("lift", self.hello["supports"])

    def test_a_marker_lifts_to_the_construct_it_spells(self):
        for name, (text, primed, form) in MARKERS.items():
            with self.subTest(name):
                # Execute
                answer = self.handle({"op": "lift", "atom": spelled(text, primed), "role": "guard"})

                # Assert
                self.assertEqual(form, answer["lifted"])

    def test_a_construct_renders_as_its_marker(self):
        for name, (text, primed, form) in MARKERS.items():
            with self.subTest(name):
                # Execute
                answer = self.handle({"op": "render", "form": form, "role": "post", "primed": primed})

                # Assert
                self.assertEqual({"atom": spelled(text, primed)}, answer)

    def test_an_atom_in_its_parentheses_renders_in_them_once(self):
        tests = {"as it is (representative value)": "($0 < 3 or $0 == 9)", "after a space": " ($0 < 3 or $0 == 9)"}
        for name, text in tests.items():
            with self.subTest(name):
                # Execute
                answer = self.handle({"op": "render", "form": {"and": [{"empty": [arg(0)]}, {"atom": spelled(text, [False])}]},
                                      "role": "guard", "primed": [False]})

                # Assert
                self.assertEqual({"atom": spelled(f"csdfbuiltin.empty($0) and {text}", [False])}, answer)

    def test_a_conjunction_of_no_marker_lifts_to_its_conjuncts(self):
        # Execute
        answer = self.handle({"op": "lift", "atom": spelled("$0 > 0 and ($0 < 3 or $0 == 9)", [False]), "role": "guard"})

        # Assert
        self.assertEqual({"and": [{"atom": spelled("$0 > 0", [False])},
                              {"atom": spelled("($0 < 3 or $0 == 9)", [False])}]}, answer["lifted"])

    def test_a_lift_answers_the_top_level_conjuncts_of_its_form_each_as_the_glue_writes_it(self):
        # Execute
        answer = self.handle({"op": "lift", "atom": spelled("csdfbuiltin.empty($0) and ($0 < 3 or $0 == 9)", [False]),
                              "role": "guard"})

        # Assert
        self.assertEqual([spelled("csdfbuiltin.empty($0)", [False]), spelled("($0 < 3 or $0 == 9)", [False])],
                         answer["conjuncts"])

    def test_an_atom_that_is_no_marker_is_not_lifted(self):
        tests = {
            "an atom of no marker": ("$0 > 0", [False]),
            "a bare name of a construct": ('at($0, "Busy")', [False]),
            "a negated marker": ("not csdfbuiltin.eq($0, 1)", [False]),
            "a disjunction of markers": ("csdfbuiltin.eq($0, 1) or csdfbuiltin.eq($0, 2)", [False]),
            "text that is not Python": ("csdfbuiltin.eq($0, ", [False]),
        }
        for name, (text, primed) in tests.items():
            with self.subTest(name):
                # Execute
                answer = self.handle({"op": "lift", "atom": spelled(text, primed), "role": "guard"})

                # Assert
                self.assertEqual({"lifted": None}, answer)


class MalformedMarkerTest(unittest.TestCase):
    """A call of csdfbuiltin whose arguments are not of its construct's
    shape is an error, which the glue answers, naming the atom and the
    shape it wants."""

    def setUp(self):
        self.handle = evaluator([])
        self.handle({"op": "hello", "protocol": 3})

    def test_a_call_of_the_marker_package_of_no_markers_shape_is_an_error(self):
        tests = {
            "a marker of another arity": ("csdfbuiltin.eq($0)", [False], "want csdfbuiltin.eq(TERM, TERM)"),
            "a marker of too few states": ("csdfbuiltin.at($0)", [False], "want csdfbuiltin.at(TERM, STRING... (at least 1))"),
            "a marker of a state that is no string": ("csdfbuiltin.at($0, Busy)", [False], "want csdfbuiltin.at("),
            "a marker with keywords": ("csdfbuiltin.eq($0, b=$0)", [False], "want csdfbuiltin.eq("),
            "a marker of no construct": ("csdfbuiltin.nothing($0)", [False], "want a construct of the marker package"),
            "a marker of a bound name that is no hole": ('csdfbuiltin.exists("Nat", x, x > 0)', [], "want csdfbuiltin.exists(STRING, HOLE, FORM)"),
            "a conjunction holding a marker of another arity": ("csdfbuiltin.eq($0) and $0 > 0", [False], "want csdfbuiltin.eq("),
            "a malformed marker inside an opaque atom": ("not csdfbuiltin.eq($0)", [False], "want csdfbuiltin.eq("),
            "an index standing as a conjunct": ("csdfbuiltin.index($0, $1)", [False, False], "want csdfbuiltin.index(TERM, TERM), a TERM"),
            "a let binding one hole twice": ("csdfbuiltin.let($0 > 0, $0, $1, $0, $2)", [False, False, False], "each hole bound once"),
        }
        for name, (text, primed, said) in tests.items():
            with self.subTest(name):
                # Execute
                answer = self.handle({"op": "lift", "atom": spelled(text, primed), "role": "guard"})

                # Assert
                self.assertIn("MarkerError", answer.get("error", ""))
                self.assertIn(said, answer["error"])


class MarkerPackageTest(unittest.TestCase):
    """The atoms call the marker package, csdfbuiltin: a marker the glue can
    evaluate means its construct, and one only the tools evaluate raises."""

    def setUp(self):
        self.handle = evaluator([])
        self.handle({"op": "hello", "protocol": 3})

    def test_a_marker_the_glue_evaluates_means_its_construct(self):
        tests = {
            "eq tells kinds apart": ("csdfbuiltin.eq($0, $1)", [[1, 1], [1, 1.0], [1, True]], [True, False, False]),
            "ne": ("csdfbuiltin.ne($0, $1)", [[1, 2], [1, 1]], [True, False]),
            "in, of a map's keys": ("csdfbuiltin.in_($0, $1)", [["a", FrozenMap({"a": 1})], ["b", FrozenMap({"a": 1})]], [True, False]),
            "notin": ("csdfbuiltin.notin($0, $1)", [["a", FrozenMap({"a": 1})]], [False]),
            "empty": ("csdfbuiltin.empty($0)", [[FrozenMap()], [FrozenMap({"a": 1})]], [True, False]),
            "update": ("csdfbuiltin.update($0, $1, $2, $3)", [[FrozenMap({"a": 2}), FrozenMap({"a": 1}), "a", 2],
                                                               [FrozenMap({"a": 1}), FrozenMap({"a": 1}), "a", 2]], [True, False]),
            "frame": ("csdfbuiltin.frame($0, $1, $2)", [[FrozenMap({"a": 2, "b": 1}), FrozenMap({"a": 1, "b": 1}), "a"],
                                                         [FrozenMap({"a": 1, "b": 2}), FrozenMap({"a": 1, "b": 1}), "a"]], [True, False]),
            "index": ("csdfbuiltin.eq(csdfbuiltin.index($0, $1), 1)", [[FrozenMap({"a": 1}), "a"], [FrozenMap({"a": 2}), "a"]], [True, False]),
            "field": ('csdfbuiltin.eq(csdfbuiltin.field($0, "n"), 1)', [[FrozenMap({"n": 1})], [FrozenMap({"n": 2})]], [True, False]),
            "at": ('csdfbuiltin.at($0, "Busy")', [[Instance({}, at=["Busy"], views=["Busy", "Done"])],
                                                  [Instance({}, at=["Done"], views=["Busy", "Done"])]], [True, False]),
        }
        for name, (text, values, want) in tests.items():
            with self.subTest(name):
                # Execute
                answer = self.handle({"op": "guard", "atom": spelled(text, [False] * len(values[0])), "values": values})

                # Assert
                self.assertEqual({"results": want}, answer)

    def test_a_marker_only_the_tools_evaluate_raises(self):
        tests = ["exists", "inputs", "promote_inputs", "join", "hide", "promote", "create", "remove", "let", "any_value"]
        for name in tests:
            with self.subTest(name):
                # Execute
                answer = self.handle({"op": "guard", "atom": spelled(f"csdfbuiltin.{name}($0)", [False]), "values": [[1]]})

                # Assert
                self.assertIn(f"csdfbuiltin.{name} is evaluated by the tools, not by the glue", answer["error"])

    def test_the_marker_package_cannot_be_bound_to_anything_else(self):
        # Setup
        path = fixture.written(self, "defs.py", "csdfbuiltin = 1\n")
        handle = evaluator([])
        handle({"op": "hello", "protocol": 3})
        tests = {
            "by a module of definitions": (lambda: evaluator([path]), "binds csdfbuiltin"),
            "by an atom": (lambda: _raised(handle({"op": "guard", "atom": spelled("[csdfbuiltin for csdfbuiltin in (1,)]", []), "values": [[]]})),
                           "binds csdfbuiltin"),
        }
        for name, (do, said) in tests.items():
            with self.subTest(name):
                # Execute, Assert
                with self.assertRaisesRegex(Exception, said):
                    do()


def _raised(answer: dict) -> None:
    """Raises the error answer carries, if any."""
    if "error" in answer:
        raise ValueError(answer["error"])


def written(text: str, arity: int = 1) -> dict:
    """The guard atom text spells, $i its holes reading argument i."""
    pieces = re.split(r"\$(\d+)", text)
    return atom(pieces[0::2], [int(h) for h in pieces[1::2]], [False] * arity)


def leaf(*points: tuple) -> dict:
    """The leaf of the points, each a pair of valuations on and off, or of
    none when no point is given."""
    return {"leaf": {"points": [{"on": on, "off": off} for on, off in points] or None}}


def without_atoms(tree: dict | None) -> dict | None:
    """tree with its leaves' atoms left out."""
    tree = copy.deepcopy(tree)
    for found in leaves(tree):
        found.pop("atom", None)
    return tree


def normalised(a: dict) -> str:
    """The text of the atom a, $i its holes reading argument i, laid out as
    ast.unparse lays it out."""
    source = atom_text(a, lambda i: f"_hole{i}_")
    return re.sub(r"_hole(\d+)_", r"$\1", ast.unparse(ast.parse(source, mode="eval")))


# Guard atoms the glue reads, with the atom of each leaf, left to right.
LEAF_ATOMS = {
    "a call alone": ("f($0)", 1, ["f($0)"]),
    "or": ("f($0) or g($0)", 1, ["f($0)", "g($0)"]),
    "and of three": ("f($0) and g($0) and h($0)", 1, ["f($0)", "g($0)", "h($0)"]),
    "not": ("not f($0)", 1, ["f($0)"]),
    "nested": ("not (f($0) or g($0)) and h($0)", 1, ["f($0)", "g($0)", "h($0)"]),
    "strings": ("$0 == 'a' or $0 != 'b' or 'c' == $0", 1, ["$0 == 'a'", "$0 != 'b'", "'c' == $0"]),
    "two arguments": ("$0 == 3 and $1 < 'b' or $1", 2, ["$0 == 3", "$1 < 'b'", "$1"]),
    "a chain, its pairs": ("0 < $0 <= 3", 1, ["0 < $0", "$0 <= 3"]),
    "in a tuple, its equalities": ("$0 in ('a', 'b')", 1, ["$0 == 'a'", "$0 == 'b'"]),
    "in a set": ("$0 in {'a', 'b'}", 1, ["$0 == 'a'", "$0 == 'b'"]),
    "in, with a negative literal": ("$0 in (-1, 2)", 1, ["$0 == -1", "$0 == 2"]),
    "not in": ("$0 not in ('a', 'b')", 1, ["$0 == 'a'", "$0 == 'b'"]),
    "a comprehension": ("$0 == 'a' or any($0 == 'b' for $0 in XS)", 1, ["$0 == 'a'", "any($0 == 'b' for $0 in XS)"]),
    "a name of DEFS": ("$0 <= LIMIT", 1, ["$0 <= LIMIT"]),
    "a call of a function": ("f($0) == 1", 1, ["f($0) == 1"]),
    "a quantifier": ("all(v > 0 for v in $0)", 1, ["all(v > 0 for v in $0)"]),
    "None": ("$0 == None", 1, ["$0 == None"]),
    "membership of a name of DEFS": ("$0 in VALUES", 1, ["$0 in VALUES"]),
    "an ordering of strings": ("$0 < 'b'", 1, ["$0 < 'b'"]),
    "the only string the atom writes": ("$0 == 'a'", 1, ["$0 == 'a'"]),
    "a comparison of two arguments": ("$0 > $1", 2, ["$0 > $1"]),
    "an expression of the argument": ("$0 + 1 == 2", 1, ["$0 + 1 == 2"]),
    "the holes in another order": ("$1 == $0 + 1 and $0 > 0", 2, ["$1 == $0 + 1", "$0 > 0"]),
    "a hole beyond ten": ("$10 == 1 or $0", 11, ["$10 == 1", "$0"]),
}


class BoundariesTest(unittest.TestCase):
    """The glue answers boundaries: the truth structure of a guard atom, its
    leaves the conditions with values of the atom's arguments on and just
    off their boundaries (docs/GLUE_COMMANDS.md, Boundaries)."""

    def setUp(self):
        self.handle = evaluator([])
        self.hello = self.handle({"op": "hello", "protocol": 3})

    def boundaries(self, a: dict, role: str = "guard") -> dict:
        return self.handle({"op": "boundaries", "atom": a, "role": role})

    def test_its_hello_supports_boundaries(self):
        # Execute
        hello = evaluator([])({"op": "hello", "protocol": 3})

        # Assert
        self.assertIn("boundaries", hello["supports"])

    def test_a_post_has_no_tree_as_it_is_no_decision(self):
        # Execute
        answer = self.boundaries(atom(["", " == ", " + 1"], [0, 1], [True, False]), "post")

        # Assert
        self.assertEqual({"tree": None}, answer)

    def test_a_leaf_comparing_the_argument_with_a_literal_has_its_points_off_flipping_it(self):
        tests = {
            "==": ("$0 == 3", ([3], [4])),
            "!=": ("$0 != 3", ([3], [4])),
            "the literal on the left": ("3 == $0", ([3], [4])),
            "<, off below": ("$0 < 3", ([3], [2])),
            "<=, off above": ("$0 <= 3", ([3], [4])),
            ">, off above": ("$0 > 3", ([3], [4])),
            ">=, off below": ("$0 >= 3", ([3], [2])),
            "< with the literal on the left, as >": ("3 < $0", ([3], [4])),
            ">= with the literal on the left, as <=": ("3 >= $0", ([3], [4])),
            "<= with the literal on the left, as >=": ("3 <= $0", ([3], [2])),
            "> with the literal on the left, as <": ("3 > $0", ([3], [2])),
            "!= with the literal on the left": ("3 != $0", ([3], [4])),
            "a negative literal": ("$0 < -1", ([-1], [-2])),
            "the argument alone, a truth": ("$0", ([True], [False])),
            "== a truth": ("$0 == False", ([False], [True])),
            "!= a truth": ("True != $0", ([True], [False])),
        }
        for name, (text, point) in tests.items():
            with self.subTest(name):
                # Setup
                a = written(text)

                # Execute
                answer = self.boundaries(a)
                truths = self.handle({"op": "guard", "atom": a, "values": list(point)})

                # Assert
                self.assertEqual({"tree": leaf(point)}, {"tree": without_atoms(answer["tree"])})
                self.assertEqual(normalised(a), normalised(answer["tree"]["leaf"]["atom"]))
                self.assertNotEqual(*truths["results"])

    def test_the_tree_of_a_guard(self):
        a_leaf = leaf((["a"], ["b"]))
        b_leaf = leaf((["b"], ["a"]))
        tests = {
            "a call alone": ("f($0)", 1, leaf()),
            "or": ("f($0) or g($0)", 1, {"or": [leaf(), leaf()]}),
            "and of three": ("f($0) and g($0) and h($0)", 1, {"and": [leaf(), leaf(), leaf()]}),
            "not": ("not f($0)", 1, {"not": leaf()}),
            "nested": ("not (f($0) or g($0)) and h($0)", 1, {"and": [{"not": {"or": [leaf(), leaf()]}}, leaf()]}),
            "a string, off at each other string the atom writes": (
                "$0 == 'a' or $0 != 'b' or 'c' == $0", 1,
                {"or": [leaf((["a"], ["b"]), (["a"], ["c"])), leaf((["b"], ["a"]), (["b"], ["c"])),
                        leaf((["c"], ["a"]), (["c"], ["b"]))]}),
            "the arguments a leaf does not read null": (
                "$0 == 3 and $1 < 'b' or $1", 2,
                {"or": [{"and": [leaf(([3, None], [4, None])), leaf()]}, leaf(([None, True], [None, False]))]}),
            "a chain, the and of its pairs": ("0 < $0 <= 3", 1, {"and": [leaf(([0], [1])), leaf(([3], [4]))]}),
            "in a tuple": ("$0 in ('a', 'b')", 1, {"or": [a_leaf, b_leaf]}),
            "in a set": ("$0 in {'a', 'b'}", 1, {"or": [a_leaf, b_leaf]}),
            "in, with a negative literal": ("$0 in (-1, 2)", 1, {"or": [leaf(([-1], [0])), leaf(([2], [3]))]}),
            "not in": ("$0 not in ('a', 'b')", 1, {"not": {"or": [a_leaf, b_leaf]}}),
            "a string compared with the argument rebound in a comprehension, not the argument's": (
                "$0 == 'a' or any($0 == 'b' for $0 in XS)", 1, {"or": [leaf(), leaf()]}),
            "a name of DEFS": ("$0 <= LIMIT", 1, leaf()),
            "a call of a function": ("f($0) == 1", 1, leaf()),
            "a quantifier": ("all(v > 0 for v in $0)", 1, leaf()),
            "None": ("$0 == None", 1, leaf()),
            "membership of a name of DEFS": ("$0 in VALUES", 1, leaf()),
            "an ordering of strings": ("$0 < 'b'", 1, leaf()),
            "the only string the atom writes": ("$0 == 'a'", 1, leaf()),
            "a comparison of two arguments": ("$0 > $1", 2, leaf()),
            "an expression of the argument": ("$0 + 1 == 2", 1, leaf()),
            "an atom not Python, which the glue does not read": ("$0 ==", 1, None),
            "an atom not of the pure subset, which the glue does not read": ("print($0)", 1, None),
            "a hole beyond the arguments, which the glue does not read": ("$1 == 1", 1, None),
        }
        for name, (text, arity, want) in tests.items():
            with self.subTest(name):
                # Execute
                answer = self.boundaries(written(text, arity))

                # Assert
                self.assertEqual({"tree": want}, {"tree": without_atoms(answer["tree"])})

    def test_each_leaf_has_its_subexpression_as_an_atom_with_the_original_holes(self):
        for name, (text, arity, want) in LEAF_ATOMS.items():
            with self.subTest(name):
                # Setup
                a = written(text, arity)

                # Execute
                found = leaves(self.boundaries(a)["tree"])

                # Assert
                self.assertEqual([normalised(written(w, arity)) for w in want], [normalised(f["atom"]) for f in found])
                self.assertEqual([a["primed"]] * len(want), [f["atom"]["primed"] for f in found])

    # The definitions the atoms of LEAF_ATOMS read.
    DEFS = "def f(x):\n    return x > 0\n\n\ndef g(x):\n    return x < 5\n\n\ndef h(x):\n    return x == 2\n\n\n" \
           "XS = ('a', 'b')\nLIMIT = 3\nVALUES = (1, 2)\n"

    # Per row of LEAF_ATOMS, the truths of the subexpression of each leaf k
    # at valuations: at its points on and off where it has them, a
    # valuation chosen by hand where it has none, each read against DEFS.
    GUARDS = {
        "a call alone": [(0, [[0], [2]], [False, True])],
        "or": [(0, [[0], [2], [7]], [False, True, True]), (1, [[0], [2], [7]], [True, True, False])],
        "and of three": [(0, [[0], [2], [7]], [False, True, True]), (1, [[0], [2], [7]], [True, True, False]), (2, [[0], [2], [7]], [False, True, False])],
        "not": [(0, [[0], [2]], [False, True])],
        "nested": [(0, [[0], [2], [7]], [False, True, True]), (1, [[0], [2], [7]], [True, True, False]), (2, [[0], [2], [7]], [False, True, False])],
        "strings": [(0, [["a"], ["b"]], [True, False]), (0, [["a"], ["c"]], [True, False]), (1, [["b"], ["a"]], [False, True]), (1, [["b"], ["c"]], [False, True]), (2, [["c"], ["a"]], [True, False]), (2, [["c"], ["b"]], [True, False])],
        "two arguments": [(0, [[3, None], [4, None]], [True, False]), (1, [[None, "a"], [None, "c"]], [True, False]), (2, [[None, True], [None, False]], [True, False])],
        "a chain, its pairs": [(0, [[0], [1]], [False, True]), (1, [[3], [4]], [True, False])],
        "in a tuple, its equalities": [(0, [["a"], ["b"]], [True, False]), (1, [["b"], ["a"]], [True, False])],
        "in a set": [(0, [["a"], ["b"]], [True, False]), (1, [["b"], ["a"]], [True, False])],
        "in, with a negative literal": [(0, [[-1], [0]], [True, False]), (1, [[2], [3]], [True, False])],
        "not in": [(0, [["a"], ["b"]], [True, False]), (1, [["b"], ["a"]], [True, False])],
        "a comprehension": [(0, [["a"]], [True]), (1, [["a"]], [True])],
        "a name of DEFS": [(0, [[3], [4]], [True, False])],
        "a call of a function": [(0, [[1], [0]], [True, False])],
        "a quantifier": [(0, [[[1, 2]], [[0]]], [True, False])],
        "None": [(0, [[None], [1]], [True, False])],
        "membership of a name of DEFS": [(0, [[1], [3]], [True, False])],
        "an ordering of strings": [(0, [["a"], ["c"]], [True, False])],
        "the only string the atom writes": [(0, [["a"], ["b"]], [True, False])],
        "a comparison of two arguments": [(0, [[2, 1], [1, 2]], [True, False])],
        "an expression of the argument": [(0, [[1], [2]], [True, False])],
        "the holes in another order": [(0, [[1, 2], [1, 3]], [True, False]), (1, [[0, None], [1, None]], [False, True])],
        "a hole beyond ten": [(0, [[None, None, None, None, None, None, None, None, None, None, 1], [None, None, None, None, None, None, None, None, None, None, 2]], [True, False]), (1, [[True, None, None, None, None, None, None, None, None, None, None], [False, None, None, None, None, None, None, None, None, None, None]], [True, False])],
    }

    def test_the_guard_of_a_leaf_is_its_subexpression_flipping_between_its_points(self):
        # Setup
        path = fixture.written(self, "defs.py", self.DEFS)
        handle = evaluator([path])
        handle({"op": "hello", "protocol": 3})
        for name, (text, arity, _) in LEAF_ATOMS.items():
            found = leaves(handle({"op": "boundaries", "atom": written(text, arity), "role": "guard"})["tree"])
            for k, values, truths in self.GUARDS[name]:
                with self.subTest(f"{name}, leaf {k} at {values}"):
                    # Execute
                    answer = handle({"op": "guard", "atom": found[k]["atom"], "values": values})

                    # Assert
                    self.assertEqual({"results": truths}, answer)


class PythonGlueChecksDataTest(unittest.TestCase):
    """The glue answers checks carrying the checks data with the types and
    the ghosts' initial values its DEFS give and what each FUNCTION of its
    DEFS reads, and then the requests about the checks (docs/GLUE_COMMANDS.md,
    Checks data and checks code)."""

    DEFS = ("from csdfbmc.values import sample\n\n"
            "def Ns():\n    return (5, 6)\n\n"
            "def Ids():\n    return sample(('a',), ('b',))\n\n"
            "def zero():\n    return 0\n\n"
            "def step(total, n):\n    return total + n\n\n"
            "def small(total):\n    return total < 3\n\n"
            "def fine(x):\n    return x > 0\n\n"
            "def half(x):\n    return x // 2\n\n"
            "def first():\n    return type_values('N')[0]\n")

    DATA = {"csdf-checks": 2, "types": {"N": "Ns", "Id": "Ids"},
            "ghosts": [{"name": "total", "initial": "zero", "updates": {"e": "step"}}],
            "invariants": [{"name": "small", "holds": "small"}],
            "environment": {"$_0 is fine": {"decide": "fine"}, "half": {"apply": "half"}, "$_0 is open": True}}

    def setUp(self):
        path = fixture.written(self, "defs.py", self.DEFS)
        self.handle = evaluator([path])
        self.hello = self.handle({"op": "hello", "protocol": 3})

    def test_its_hello_supports_checks(self):
        # Assert
        self.assertIn("checks", self.hello["supports"])

    def test_checks_answers_the_types_the_initial_values_and_what_each_function_reads(self):
        # Execute
        answer = self.handle({"op": "checks", "data": self.DATA})

        # Assert
        self.assertEqual({"types": {"N": {"values": [5, 6]}, "Id": {"sample": {"values": ["a"], "beyond": {"values": ["b"]}}}},
                          "ghosts": [{"name": "total", "initial": 0, "updates": {"e": ["n", "total"]}}],
                          "invariants": [{"name": "small", "reads": ["total"]}],
                          "environment": {"$_0 is fine": "function", "half": "function"}}, answer)

    def test_a_function_the_defs_do_not_define_or_that_gives_no_values_is_refused(self):
        tests = {
            "an invariant": (dict(self.DATA, invariants=[{"name": "big", "holds": "big"}]), "'big'.*DEFS"),
            "a type": (dict(self.DATA, types={"N": "Big"}), "'Big'.*DEFS"),
            "an initial value": (dict(self.DATA, ghosts=[{"name": "total", "initial": "one", "updates": {}}]), "'one'.*DEFS"),
            "a type of no values": (dict(self.DATA, types={"N": "zero"}), "no values of a type"),
        }
        for name, (data, want) in tests.items():
            with self.subTest(name):
                # Execute
                answer = self.handle({"op": "checks", "data": data})

                # Assert
                self.assertRegex(answer["error"], want)

    def test_the_requests_about_the_checks_are_answered_with_the_defs(self):
        # Setup
        self.handle({"op": "checks", "data": self.DATA})

        # Execute
        answers = [self.handle({"op": "ghosts", "event": "e", "envs": [{"total": 1, "n": 2}]}),
                   self.handle({"op": "invariants", "envs": [{"total": 1}, {"total": 4}]}),
                   self.handle({"op": "decide", "function": "$_0 is fine", "values": [[1], [0]]}),
                   self.handle({"op": "apply", "function": "half", "values": [[5]]})]

        # Assert
        self.assertEqual([{"results": [[3]]}, {"results": [[], ["small"]]}, {"results": [True, False]}, {"results": [2]}], answers)

    def test_a_request_about_the_checks_before_checks_is_refused(self):
        # Execute
        answer = self.handle({"op": "invariants", "envs": [{"total": 1}]})

        # Assert
        self.assertRegex(answer["error"], "checks first")

    def test_the_defs_enumerate_the_types_they_give(self):
        # Setup
        self.handle({"op": "checks", "data": self.DATA})

        # Execute
        answer = self.handle({"op": "guard", "atom": atom(["first() == 5"], [], []), "values": [[]]})

        # Assert
        self.assertEqual({"results": [True]}, answer)


if __name__ == "__main__":
    unittest.main()
