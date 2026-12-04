"""The markers of the proof glues (csdfbmc.prover_markers): a form round-trips
through its rendering, lift reads exactly what render writes, and a
reserved csdf_ constant of the wrong shape is an error wherever it stands."""
import math
import unittest

from csdfbmc.prover_markers import MarkerError, Markers
from csdfbmc.values import FrozenMap


def atom(text: list[str], holes: list[int], primed: list[bool]) -> dict:
    return {"text": text, "holes": holes, "primed": primed}


def eq(value) -> dict:
    return {"eq": [{"arg": 0}, {"value": value}]}


class RoundTripTest(unittest.TestCase):
    def test_a_literal_lifts_from_its_rendering(self):
        tests = {
            "a non-ASCII string": "鍵",
            "a string of quotes and a backslash": "a\"b'c\\d",
            "a string of control characters": "a\nb\x7f",
            "the empty string": "",
            "a negative integer": -12345678901234567890,
            "zero": 0,
            "a float": 1.5,
            "a negative float": -0.25,
            "the smallest float": 5e-324,
            "a large float": -2.5e300,
            "a float zero": 0.0,
            "a truth value": False,
            "a tuple": (1, "a", (True,)),
            "the empty tuple": (),
            "a map": FrozenMap([("xs", (1.5, True, -3)), ("名前", "a\"b")]),
            "the empty map": FrozenMap([]),
        }
        for prover in ("isabelle", "lean"):
            markers = Markers(prover)
            for name, value in tests.items():
                with self.subTest(f"{prover}: {name}"):
                    # Execute
                    got = markers.lift(markers.render(eq(value), [True]))

                    # Assert
                    self.assertEqual(eq(value), got)
                    self.assertIs(type(value), type(got["eq"][1]["value"]))

    def test_render_refuses_a_float_of_no_literal(self):
        for prover in ("isabelle", "lean"):
            for value in (math.nan, math.inf, -math.inf):
                with self.subTest(f"{prover}: {value}"):
                    with self.assertRaises(ValueError):
                        Markers(prover).render(eq(value), [True])

    def test_a_conjunction_at_the_top_lifts_from_its_rendering(self):
        tests = {
            "of markers": {"and": [{"empty": [{"arg": 0}]}, {"empty": [{"arg": 1}]}]},
            "of a marker and an atom": {"and": [{"empty": [{"arg": 0}]}, {"atom": atom(["", " > 0"], [1], [False, False])}]},
            "of atoms": {"and": [{"atom": atom(["", " > 0"], [0], [False, False])},
                                 {"atom": atom(["", " < 3"], [1], [False, False])}]},
        }
        for prover in ("isabelle", "lean"):
            markers = Markers(prover)
            for name, form in tests.items():
                with self.subTest(f"{prover}: {name}"):
                    # Execute
                    got = markers.lift(markers.render(form, [False, False]))

                    # Assert
                    self.assertEqual(form, got)

    def test_a_conjunction_at_the_top_of_no_marker_lifts_to_its_conjuncts(self):
        tests = {
            "isabelle": (atom(["", " > 0 \\<and> ", " < 3"], [0, 1], [False, False]), "\\<and>"),
            "lean": (atom(["", " > 0 ∧ ", " < 3"], [0, 1], [False, False]), "∧"),
        }
        for prover, (a, _) in tests.items():
            with self.subTest(prover):
                # Execute
                got = Markers(prover).lift(a)

                # Assert
                self.assertEqual({"and": [{"atom": atom(["", " > 0"], [0], [False, False])},
                                          {"atom": atom(["", " < 3"], [1], [False, False])}]}, got)

    def test_text_of_no_marker_the_markers_cannot_read_is_an_opaque_atom(self):
        tests = {
            "a disjunction": atom(["", " > 0 \\<or> ", " < 3"], [0, 1], [False, False]),
            "a non-ASCII string": atom(["f ''鍵'' \\<and> ", " > 0"], [0], [False]),
            "a binder": atom(["\\<forall>x. x > ", " \\<and> x < 3"], [0], [False]),
        }
        for name, a in tests.items():
            with self.subTest(name):
                # Execute
                got = Markers("isabelle").lift(a)

                # Assert
                self.assertIsNone(got)


class ExactLiftTest(unittest.TestCase):
    def test_lift_refuses_what_render_does_not_write(self):
        tests = {
            ("lean", "an escape render does not write"): atom(["csdf_at ", ' ["a\\nb"]'], [0], [False]),
            ("lean", "a malformed hexadecimal escape"): atom(["csdf_at ", ' ["\\xZZ"]'], [0], [False]),
            ("lean", "a hexadecimal escape of a printable character"): atom(["csdf_at ", ' ["\\x41"]'], [0], [False]),
            ("isabelle", "a non-ASCII string in quotes"): atom(["csdf_at ", " [''鍵'']"], [0], [False]),
            ("isabelle", "an ASCII string as bytes"): atom(["csdf_at ", " [[CHR 0x41]]"], [0], [False]),
            ("isabelle", "a literal string as bytes"): atom(["csdf_eq ", " (ValString [CHR 0x41])"], [0], [False]),
        }
        for (prover, name), a in tests.items():
            with self.subTest(f"{prover}: {name}"):
                with self.assertRaises(MarkerError):
                    Markers(prover).lift(a)

    def test_lift_reads_a_conjunction_in_a_form_argument(self):
        # Setup
        a = atom(["csdf_exists ''T'' ", " (csdf_empty ", " \\<and> (", " > 0))"], [1, 0, 1], [False, False])

        # Execute
        got = Markers("isabelle").lift(a)

        # Assert
        self.assertEqual({"exists": {"type": "T", "bound": 1, "body": {"and": [
            {"empty": [{"arg": 0}]}, {"atom": atom(["", " > 0"], [1], [False, False])}]}}}, got)


class ShapeAnywhereTest(unittest.TestCase):
    def test_a_reserved_constant_of_the_wrong_shape_is_an_error_anywhere(self):
        tests = {
            "under a disjunction": atom(["csdf_eq ", " \\<or> ", " > 0"], [0, 1], [False, False]),
            "as an argument": atom(["f (csdf_at ", " [Busy])"], [0], [False]),
            "after an operator": atom(["", " > 0 \\<longrightarrow> csdf_empty"], [0], [False]),
        }
        for name, a in tests.items():
            with self.subTest(name):
                with self.assertRaises(MarkerError):
                    Markers("isabelle").lift(a)

    def test_a_reserved_constant_of_its_shape_elsewhere_stays_opaque(self):
        tests = {
            "under a disjunction": atom(["csdf_empty ", " \\<or> ", " > 0"], [0, 1], [False, False]),
            "as an argument": atom(["f (csdf_at ", " [''Busy''])"], [0], [False]),
        }
        for name, a in tests.items():
            with self.subTest(name):
                # Execute
                got = Markers("isabelle").lift(a)

                # Assert
                self.assertIsNone(got)


if __name__ == "__main__":
    unittest.main()
