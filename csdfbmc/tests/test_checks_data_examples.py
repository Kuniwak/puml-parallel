"""Every example whose checks module is split into checks data and DEFS
walks to the same results with either (docs/GLUE_PROTOCOL.md, Checks data
and checks code)."""
import io
import os
import unittest
from contextlib import redirect_stderr, redirect_stdout

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
TESTDATA = "csdf/bmc/explore/testdata"
REDUCED = ("--symmetry", "--por", "--cone")

# Each example: its diagram, its checks module, its checks data, its DEFS,
# and the flags it is walked with besides.
EXAMPLES = {
    "printer_retry": (f"{TESTDATA}/printer_retry_formal.json", "examples/csdfirbmc/printer_retry_formal_checks.py",
                      "examples/csdfirbmc/printer_retry_formal_checks.json", "examples/csdfirbmc/printer_retry_formal_defs.py",
                      ("--avoid", "完了", "--within", "printing")),
    "attempts": (f"{TESTDATA}/ATTEMPTS.json", "examples/csdfirbmc/attempts/checks.py", "examples/csdfirbmc/attempts/checks.json",
                 "examples/csdfirbmc/attempts/defs.py", REDUCED),
    "members": (f"{TESTDATA}/MEMBERS.json", "csdf/bmc/explore/testdata/promote/members_checks.py", "csdf/bmc/explore/testdata/promote/members_checks.json",
                "csdf/bmc/explore/testdata/promote/members_defs.py", REDUCED),
    "modes": (f"{TESTDATA}/MODES.json", "csdf/bmc/explore/testdata/promote/modes_checks.py", "csdf/bmc/explore/testdata/promote/modes_checks.json",
              "csdf/bmc/explore/testdata/promote/modes_defs.py", ()),
    "receipts": (f"{TESTDATA}/RECEIPTS.json", "examples/csdfirbmc/promote/receipts_checks.py", "examples/csdfirbmc/promote/receipts_checks.json",
                 "examples/csdfirbmc/promote/receipts_defs.py", ()),
    "inputs": (f"{TESTDATA}/INPUTS.json", "csdf/bmc/explore/testdata/inputs/checks.py", "csdf/bmc/explore/testdata/inputs/checks.json",
               "csdf/bmc/explore/testdata/inputs/defs.py", ()),
    "openclose": (f"{TESTDATA}/OPENCLOSE.json", "examples/csdfirbmc/openclose_checks.py", "examples/csdfirbmc/openclose_checks.json",
                  "examples/csdfirbmc/openclose_defs.py", REDUCED),
    "candidates": (f"{TESTDATA}/CANDIDATES.json", "csdf/bmc/explore/testdata/candidates/checks.py", "csdf/bmc/explore/testdata/candidates/checks.json",
                   "csdf/bmc/explore/testdata/candidates/defs.py", ()),
}

# The bound on the states of each walk: the checks module and the data it
# splits into are asked of every state walked, so a few dozen states
# compare them as well as hundreds do.
MAX_STATES = "50"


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
                    # Setup: the walk of the checks module the data splits.
                    want = walk(diagram, module, module, *walked)

                    # Execute
                    got = walk(diagram, data, defs, *walked)

                    # Assert
                    self.assertNotEqual(2, got[0], got[2])
                    self.assertEqual(want, got)

    def test_a_symmetric_example_asks_its_code_of_the_glue_whether_it_tells_ids_apart(self):
        # Setup
        from csdfbmc import checks_data, environment, lifting
        from csdfbmc.cli import reductions
        from csdfbmc.protocol import NO_CLOSE, Client, checked
        from csdfbmc.python_glue import evaluator
        handle = evaluator(["examples/csdfirbmc/attempts/defs.py"])
        ops = []

        def counting(request):
            ops.append(request.get("op"))
            return handle(request)
        client = Client(counting, NO_CLOSE)
        d = lifting.load(f"{TESTDATA}/ATTEMPTS.json", client)
        checks = checks_data.load_checks_file("examples/csdfirbmc/attempts/checks.json", client)

        # Execute
        reductions(d, checks, checked(client), environment.NONE, cone=False, por=False, avoid=None, symmetry=True)

        # Assert
        self.assertEqual(1, ops.count("checks"))
        self.assertEqual(1, ops.count("module_symmetric"))


if __name__ == "__main__":
    unittest.main()
