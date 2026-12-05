"""Every example whose checks module is split into checks data and DEFS
walks to the same results with either (docs/GLUE_COMMANDS.md, Checks data
and checks code)."""
import io
import os
import unittest
from contextlib import redirect_stderr, redirect_stdout

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
TESTDATA = "csdf/bmc/explore/testdata"
REDUCED = ("--symmetry", "--por", "--cone")

# Each example: its diagram, its checks module, its checks data, its DEFS
# (none to give the glue nothing), and the flags it is walked with besides.
EXAMPLES = {
    "printer_retry": (f"{TESTDATA}/printer_retry_formal.json", "examples/bmc/printer_retry_formal_checks.py",
                      "examples/bmc/printer_retry_formal_checks.json", "examples/bmc/printer_retry_formal_defs.py",
                      ("--avoid", "完了", "--within", "printing")),
    "attempts": (f"{TESTDATA}/ATTEMPTS.json", "examples/bmc/attempts/checks.py", "examples/bmc/attempts/checks.json",
                 "examples/bmc/attempts/defs.py", REDUCED),
    "members": (f"{TESTDATA}/MEMBERS.json", "examples/bmc/promote/members_checks.py", "examples/bmc/promote/members_checks.json",
                None, REDUCED),
    "modes": (f"{TESTDATA}/MODES.json", "examples/bmc/promote/modes_checks.py", "examples/bmc/promote/modes_checks.json", None, ()),
    "receipts": (f"{TESTDATA}/RECEIPTS.json", "examples/bmc/promote/receipts_checks.py", "examples/bmc/promote/receipts_checks.json",
                 "examples/bmc/promote/receipts_defs.py", ()),
    "inputs": (f"{TESTDATA}/INPUTS.json", "examples/bmc/inputs/checks.py", "examples/bmc/inputs/checks.json",
               "examples/bmc/inputs/defs.py", ()),
    "candidates": (f"{TESTDATA}/CANDIDATES.json", "examples/bmc/candidates/checks.py", "examples/bmc/candidates/checks.json",
                   "examples/bmc/candidates/defs.py", ()),
}

MAX_STATES = "400"


def walk(diagram: str, checks: str, defs: str | None, *flags) -> tuple:
    from csdfbmc.__main__ import main
    glue = "csdfbmc.python_glue" if defs is None else f"csdfbmc.python_glue {defs}"
    out, err = io.StringIO(), io.StringIO()
    with redirect_stdout(out), redirect_stderr(err):
        code = main([diagram, checks, "--evaluator-module", glue, "--json", "--max-states", MAX_STATES, *flags])
    return code, out.getvalue(), err.getvalue()


class SplitExamplesTest(unittest.TestCase):
    def setUp(self):
        cwd = os.getcwd()
        os.chdir(REPO)
        self.addCleanup(os.chdir, cwd)

    def test_every_split_example_walks_to_the_results_of_its_checks_module(self):
        for name, (diagram, module, data, defs, flags) in EXAMPLES.items():
            for walked in ((), flags) if flags else ((),):
                with self.subTest(name, flags=walked):
                    # Execute
                    got = walk(diagram, data, defs, *walked)

                    # Assert
                    want = walk(diagram, module, module, *walked)
                    self.assertNotEqual(2, got[0], got[2])
                    self.assertEqual(want, got)

    def test_the_openclose_data_reads_as_its_checks_module(self):
        # Setup
        from csdfbmc import checks_data
        from csdfbmc.checks import load_checks

        # Execute
        got = checks_data.checks_of(checks_data.load("examples/bmc/openclose_checks.json"), checks_data.NO_FUNCTIONS, [])

        # Assert
        want = load_checks("examples/bmc/openclose_checks.py")
        self.assertEqual((want.symmetric, {t: (list(v), v.beyond) for t, v in want.types.items()}),
                         (got.symmetric, {t: (list(v), v.beyond) for t, v in got.types.items()}))


if __name__ == "__main__":
    unittest.main()
