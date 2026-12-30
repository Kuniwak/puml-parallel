"""The theory that checks the expressions of the diagrams of the documents is the one of the diagrams as they are."""
import unittest

import diagrams


class DiagramsTest(unittest.TestCase):
    def test_the_theory_holds_the_expressions_of_the_documents(self):
        with open(diagrams.THEORY, encoding="utf-8") as f:
            self.assertEqual(f.read(), diagrams.theory(diagrams.shown()))

    def test_every_diagram_of_a_locale_is_shown(self):
        self.assertEqual(set(diagrams.shown()), set(diagrams.LOCALES))

    def test_an_edge_without_a_post_to_a_state_with_variables_is_an_error(self):
        m = diagrams.shown()["animcmd"]
        [e] = [e for e in m["edges"] if e["pattern"].get("name") == "disconnected"]
        with self.assertRaises(ValueError):
            diagrams.of_edge("animcmd", "e", m, {**e, "post": [""]})


if __name__ == "__main__":
    unittest.main()
