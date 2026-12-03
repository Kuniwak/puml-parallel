"""Every example walked through the Python glue gives the same diagram and the
same results with its builtins spelled as the glue's markers
(docs/NO_BUILTIN_SYNTAX.md, Analyses): spelled by csdfbmc.lifting.marked
from its JSON, or written so by hand (examples/bmc/markers) and read by
csdfparse, csdfinclude and csdfpromote -format json."""
import dataclasses
import io
import json
import os
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout

from csdfbmc.lifting import lifted, marked, with_clauses
from csdfbmc.model import Diagram
from csdfbmc.protocol import NO_CLOSE, Client
from csdfbmc.python_glue import evaluator

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
TESTDATA = "csdf/bmc/explore/testdata"
REDUCED = ("--symmetry", "--por", "--cone")

# Each example csdf/bmc/explore walks with the Python glue (its
# python_test.go): its JSON with builtins, its JSON with markers (None to
# spell them by marked), its checks module, and the flags it is walked
# with besides.
EXAMPLES = {
    "printer": (f"{TESTDATA}/printer_formal.json", None, "examples/bmc/printer_formal_defs.py", ()),
    "printer_retry": (f"{TESTDATA}/printer_retry_formal.json", None, "examples/bmc/printer_retry_formal_checks.py",
                      ("--avoid", "完了", "--within", "printing")),
    "client_server": (f"{TESTDATA}/client_server_formal.json", None, "examples/bmc/client_server_formal_defs.py", ()),
    "vending_machine": (f"{TESTDATA}/vending_machine_formal.json", None, "examples/bmc/vending_machine_formal_defs.py", ()),
    "vending_stock": (f"{TESTDATA}/vending_stock_formal.json", None, "examples/bmc/vending_stock_formal_defs.py", ()),
    "vending_stock_ja": (f"{TESTDATA}/vending_stock_ja_formal.json", None, "examples/bmc/vending_stock_ja_formal_defs.py", ()),
    "user": (f"{TESTDATA}/user_formal.json", None, "examples/bmc/vending_machine_formal_defs.py", ()),
    "user_vending_machine": (f"{TESTDATA}/user_vending_machine_formal.json", None, "examples/bmc/vending_machine_formal_defs.py", ()),
    "attempts": (f"{TESTDATA}/ATTEMPTS.json", None, "examples/bmc/attempts/checks.py", REDUCED),
    "fields": (f"{TESTDATA}/FIELDS.json", None, "csdf/bmc/explore/testdata/fields/fields_checks.py", ()),
    "members": (f"{TESTDATA}/MEMBERS.json", None, "examples/bmc/promote/members_checks.py", REDUCED),
    "modes": (f"{TESTDATA}/MODES.json", None, "examples/bmc/promote/modes_checks.py", ()),
    "receipts": (f"{TESTDATA}/RECEIPTS.json", None, "examples/bmc/promote/receipts_checks.py", ()),
    "waits": (f"{TESTDATA}/WAITS.json", None, "csdf/bmc/explore/testdata/waits/waits_checks.py", ()),
    "tickets": (f"{TESTDATA}/TICKETS.json", None, "csdf/bmc/explore/testdata/tickets/tickets_checks.py", ()),
    "bound": (f"{TESTDATA}/BOUND.json", None, "csdf/bmc/explore/testdata/bound/bound_checks.py", ()),
    "printer written with markers": ("examples/bmc/printer_formal.json", "examples/bmc/markers/printer_formal.json",
                                     "examples/bmc/printer_formal_defs.py", ()),
    "attempts written with markers": ("examples/bmc/attempts/attempts.json", "examples/bmc/markers/attempts/attempts.json",
                                      "examples/bmc/attempts/checks.py", REDUCED),
}

# The bound on the states of each walk: enough to reach the findings of the
# small examples, and to compare the large ones as far as it goes.
MAX_STATES = "400"


def read(path: str) -> dict:
    with open(path, encoding="utf-8") as f:
        return json.load(f)


def walk(doc: dict, checks: str, *flags) -> tuple:
    """csdfbmc's exit code, standard output and standard error on doc."""
    from csdfbmc.__main__ import main
    with tempfile.TemporaryDirectory() as d:
        path = os.path.join(d, "diagram.json")
        with open(path, "w", encoding="utf-8") as f:
            json.dump(doc, f, ensure_ascii=False)
        out, err = io.StringIO(), io.StringIO()
        with redirect_stdout(out), redirect_stderr(err):
            code = main([path, checks, "--evaluator-module", f"csdfbmc.python_glue {checks}", "--json", "--max-states", MAX_STATES, *flags])
    return code, out.getvalue(), err.getvalue()


def conjuncts(doc: dict) -> list:
    found = []
    with_clauses(doc, lambda clause, role: found.extend(clause) or clause)
    return found


class AgreementTest(unittest.TestCase):
    def setUp(self):
        cwd = os.getcwd()
        os.chdir(REPO)
        self.addCleanup(os.chdir, cwd)
        self.client = Client(evaluator([]), NO_CLOSE)

    def examples(self):
        """Each example: its name, its JSON with builtins, with markers, its
        checks module and its flags."""
        for name, (builtins, markers, checks, flags) in EXAMPLES.items():
            doc = read(builtins)
            yield name, doc, marked(doc, self.client) if markers is None else read(markers), checks, flags

    def test_every_example_with_markers_holds_markers(self):
        for name, _, with_markers, _, _ in self.examples():
            with self.subTest(name):
                # Execute
                kinds = {c["kind"] for c in conjuncts(with_markers)}
                spelled = json.dumps(with_markers, ensure_ascii=False)

                # Assert: marked leaves no builtin; a promotion written by
                # hand keeps those csdfpromote writes.
                if EXAMPLES[name][1] is None:
                    self.assertEqual({"atom"}, kinds)
                self.assertIn("csdfbuiltin.", spelled)

    def test_every_example_with_markers_reads_as_the_same_diagram(self):
        for name, with_builtins, with_markers, _, _ in self.examples():
            with self.subTest(name):
                # Execute
                got = Diagram.from_json(lifted(with_markers, self.client))

                # Assert
                want = Diagram.from_json(lifted(with_builtins, self.client))
                self.assertEqual(want, dataclasses.replace(got, name=want.name))

    def test_every_example_with_markers_walks_to_the_same_results(self):
        for name, with_builtins, with_markers, checks, flags in self.examples():
            for walked in ((), flags) if flags else ((),):
                with self.subTest(name, flags=walked):
                    # Execute
                    want = walk(with_builtins, checks, *walked)
                    got = walk(with_markers, checks, *walked)

                    # Assert
                    self.assertIn(want[0], (0, 1), want[2])
                    self.assertEqual(want, got)


if __name__ == "__main__":
    unittest.main()
