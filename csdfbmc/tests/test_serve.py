"""csdfbmc.serve runs a glue a module's evaluator(args) gives as a command,
so that a glue written as a module answers over standard input and output."""
import io
import json
import os
import tempfile
import unittest

from csdfbmc.serve import main


class ServeTest(unittest.TestCase):
    def test_a_module_glue_answers_over_lines(self):
        # Setup
        lines = [{"op": "hello", "protocol": 3},
                 {"op": "lint", "atom": {"text": ["", " > LIMIT"], "holes": [0], "primed": [False]}, "role": "guard"}]
        stdin = io.StringIO("".join(json.dumps(r) + "\n" for r in lines))
        stdout = io.StringIO()

        # Execute
        main(["csdfbmc.python_glue"], stdin, stdout)

        # Assert
        answers = [json.loads(line) for line in stdout.getvalue().splitlines()]
        self.assertEqual("python", answers[0]["language"])
        self.assertFalse(answers[1]["ok"])
        self.assertIn("LIMIT", answers[1]["why"])

    def write_checks(self) -> str:
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        path = os.path.join(d.name, "checks.py")
        with open(path, "w", encoding="utf-8") as f:
            f.write("TYPES = {'T': [1, 2]}\n")
        return path

    def test_a_checks_module_answers_with_a_glue_or_alone(self):
        tests = {
            "beside a glue": (["csdfbmc.python_glue"], "python"),
            "alone": ([], None),
        }
        for name, (module, language) in tests.items():
            with self.subTest(name):
                # Setup
                lines = [{"op": "hello", "protocol": 3}, {"op": "checks"}]
                stdin = io.StringIO("".join(json.dumps(r) + "\n" for r in lines))
                stdout = io.StringIO()

                # Execute
                main(["--checks", self.write_checks()] + module, stdin, stdout)

                # Assert
                answers = [json.loads(line) for line in stdout.getvalue().splitlines()]
                self.assertEqual((language, True), (answers[0].get("language"), "checks" in answers[0]["supports"]))
                self.assertEqual({"T": {"domain": {"values": [1, 2]}}}, answers[1]["types"])

    def test_checks_without_a_path_is_a_usage_error(self):
        # Execute, Assert
        with self.assertRaises(SystemExit):
            main(["--checks"], io.StringIO(), io.StringIO())

    def test_no_module_is_a_usage_error(self):
        # Execute, Assert
        with self.assertRaises(SystemExit):
            main([], io.StringIO(), io.StringIO())


if __name__ == "__main__":
    unittest.main()
