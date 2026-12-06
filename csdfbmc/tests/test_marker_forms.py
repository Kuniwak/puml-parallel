"""The forms of marker_forms.json, which the Go glue's markers
(csdf/bmc/gomarkers) round-trip too, round-trip through the Python glue's
markers, and render to the skeleton the file gives, the constructs called
and the holes read in order, which the Go glue's rendering gives too: each
glue renders and lifts the same FORMs (docs/NO_BUILTIN_SYNTAX.md,
Constructs)."""
import json
import os
import re
import unittest

from csdfbmc import prover_markers, python_markers

FORMS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "marker_forms.json")


class SharedFormsTest(unittest.TestCase):
    def test_every_shared_form_lifts_from_its_rendering(self):
        with open(FORMS, encoding="utf-8") as f:
            cases = json.load(f)
        for case in cases:
            with self.subTest(case["name"]):
                # Execute
                got = python_markers.lift(python_markers.render(case["form"]), case["primed"])

                # Assert
                self.assertEqual(case["form"], got)

    def test_every_shared_form_lifts_from_its_rendering_in_each_prover(self):
        with open(FORMS, encoding="utf-8") as f:
            cases = json.load(f)
        for prover in prover_markers.PROVERS:
            markers = prover_markers.Markers(prover)
            for case in cases:
                with self.subTest(f"{prover}: {case['name']}"):
                    # Execute
                    got = markers.lift(markers.render(case["form"], case["primed"]))

                    # Assert
                    self.assertEqual(case["form"], got)

    def test_every_shared_form_renders_to_its_skeleton(self):
        with open(FORMS, encoding="utf-8") as f:
            cases = json.load(f)
        by_spelling = {python_markers.spelling(c): c.name for c in python_markers.CONSTRUCTS.values()}
        for case in cases:
            with self.subTest(case["name"]):
                # Execute
                source = python_markers.render(case["form"])
                got = [by_spelling[call] if call else int(hole)
                       for call, hole in re.findall(rf"{python_markers.PACKAGE}\.(\w+)\(|{python_markers.HOLE}(\d+)", source)]

                # Assert
                self.assertEqual(case["skeleton"], got)

    def test_the_shared_forms_hold_every_construct(self):
        with open(FORMS, encoding="utf-8") as f:
            cases = json.load(f)

        # Execute
        names = set()
        for case in cases:
            names.update(_construct_names(case["form"]))

        # Assert
        self.assertEqual(set(python_markers.CONSTRUCTS), names - {"and", "atom"})


def _construct_names(form) -> set:
    if isinstance(form, list):
        return set().union(*(_construct_names(f) for f in form)) if form else set()
    if not isinstance(form, dict):
        return set()
    (name, args), = form.items() if len(form) == 1 else ((None, form),)
    found = {name} if name not in (None, "arg", "value", "term") else set()
    if isinstance(args, dict):
        return found.union(*(_construct_names(v) for v in args.values()))
    return found | _construct_names(args)


class TermConstructTest(unittest.TestCase):
    def test_a_term_construct_rendered_as_a_conjunct_is_an_error_saying_so_in_every_glue(self):
        from csdfbmc import nl_glue
        form = {"index": {"map": {"arg": 0}, "key": {"arg": 1}}}
        renders = {
            "python": lambda: python_markers.render(form),
            "isabelle": lambda: prover_markers.Markers("isabelle").render(form, [False, False]),
            "lean": lambda: prover_markers.Markers("lean").render(form, [False, False]),
            "ja": lambda: nl_glue.Glue("ja").render(form, "guard", [False, False]),
            "en": lambda: nl_glue.Glue("en").render(form, "guard", [False, False]),
        }
        for glue, render in renders.items():
            with self.subTest(glue):
                # Execute, Assert
                with self.assertRaisesRegex(ValueError, "the construct index is a TERM, which does not stand as a conjunct"):
                    render()


if __name__ == "__main__":
    unittest.main()
