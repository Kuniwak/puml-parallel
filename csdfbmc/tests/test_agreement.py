"""Every example walked through the Python glue gives the same diagram and the
same results with its builtins spelled as the glue's markers
(docs/NO_BUILTIN_SYNTAX.md, Analyses): each builtin and ∃ of its JSON is
rendered by the glue as a marker atom, and csdfbmc lifts it back."""
import dataclasses
import io
import json
import os
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout

from csdfbmc.lifting import lifted
from csdfbmc.model import Diagram
from csdfbmc.protocol import NO_CLOSE, Client
from csdfbmc.python_glue import evaluator
from csdfbmc.values import freeze

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
TESTDATA = os.path.join("csdf", "bmc", "explore", "testdata")

# Each example csdf/bmc/explore walks with the Python glue (its
# python_test.go): its diagram JSON, its checks module, the bound on its
# states, and the flags it is walked with besides.
EXAMPLES = {
    "printer": ("printer_formal", "examples/bmc/printer_formal_defs.py", ()),
    "printer_retry": ("printer_retry_formal", "examples/bmc/printer_retry_formal_checks.py", ("--avoid", "完了", "--within", "printing")),
    "client_server": ("client_server_formal", "examples/bmc/client_server_formal_defs.py", ()),
    "vending_machine": ("vending_machine_formal", "examples/bmc/vending_machine_formal_defs.py", ()),
    "vending_stock": ("vending_stock_formal", "examples/bmc/vending_stock_formal_defs.py", ()),
    "vending_stock_ja": ("vending_stock_ja_formal", "examples/bmc/vending_stock_ja_formal_defs.py", ()),
    "user": ("user_formal", "examples/bmc/vending_machine_formal_defs.py", ()),
    "user_vending_machine": ("user_vending_machine_formal", "examples/bmc/vending_machine_formal_defs.py", ()),
    "attempts": ("ATTEMPTS", "examples/bmc/attempts/checks.py", ("--symmetry", "--por", "--cone")),
    "fields": ("FIELDS", "csdf/bmc/explore/testdata/fields/fields_checks.py", ()),
    "members": ("MEMBERS", "examples/bmc/promote/members_checks.py", ("--symmetry", "--por", "--cone")),
    "modes": ("MODES", "examples/bmc/promote/modes_checks.py", ()),
    "receipts": ("RECEIPTS", "examples/bmc/promote/receipts_checks.py", ()),
    "waits": ("WAITS", "csdf/bmc/explore/testdata/waits/waits_checks.py", ()),
    "tickets": ("TICKETS", "csdf/bmc/explore/testdata/tickets/tickets_checks.py", ()),
    "bound": ("BOUND", "csdf/bmc/explore/testdata/bound/bound_checks.py", ()),
}

# The bound on the states of each walk: enough to reach the findings of the
# small examples, and to compare the large ones as far as it goes.
MAX_STATES = "400"

PYTHON = {"name": "python", "version": "1"}


def spelled_with_markers(doc: dict, client: Client) -> dict:
    """doc with every builtin and ∃ of its clauses rendered by client as a
    marker atom, recording client's language."""
    m = _Marking(client)
    out = dict(doc, init_post=m.clause(doc["init_post"], "post"), language=PYTHON)
    out["edges"] = [dict(e, guard=m.clause(e["guard"], "guard"), post=m.clause(e["post"], "post")) for e in doc["edges"]]
    out["ends"] = [dict(x, guard=m.clause(x["guard"], "guard")) for x in doc["ends"]]
    return out


class _Marking:
    def __init__(self, client: Client):
        self.client = client
        self.fresh = 0

    def clause(self, conjuncts: list, role: str) -> list:
        return [c if c["kind"] == "atom" else self.marker(c, role) for c in conjuncts]

    def marker(self, conjunct: dict, role: str) -> dict:
        args: list = []
        form = self.form(conjunct, args, [])
        primed = [_primed(a) for a in args]
        form = _fill_primed(form, primed)
        a = self.client.render(form, role, primed)
        function = a["text"][0] + "".join(f"$_{h}" + t for h, t in zip(a["holes"], a["text"][1:]))
        return {"kind": "atom", "pieces": a["text"], "holes": a["holes"], "args": args, "text": a["text"], "primed": primed,
                "function": function}

    def form(self, c: dict, args: list, names: list) -> dict:
        """The FORM of the conjunct c, its terms the arguments args gathers,
        names the names given the bound variables, innermost first."""
        if c["kind"] == "atom":
            holes = [_arg(_free(c["args"][h], names), args) for h in c["holes"]]
            return {"atom": {"text": c["text"], "holes": holes, "primed": None}}
        if c["kind"] == "exists":
            self.fresh += 1
            name = f"csdf_bound_{self.fresh}"
            body = [self.form(b, args, [name] + names) for b in c["body"]]
            return {"exists": {"type": c["type"], "bound": _arg({"kind": "free", "name": name}, args),
                               "body": body[0] if len(body) == 1 else {"and": body}}}
        op = c["op"]
        if op == "inputs":
            ins = [_arg(_free(t, names), args) for t in c["args"]]
            return {"inputs": {"function": c["function"], "in": ins[:c["inputs"]], "fields": ins[c["inputs"]:]}}
        terms = [self.term(t, args, names) for t in c["args"]]
        if op == "at":
            return {"at": terms + list(c.get("states") or [c["state"]])}
        return {op: terms}

    def term(self, t: dict, args: list, names: list) -> dict:
        if t["kind"] == "lit":
            return {"value": freeze(t["value"])}
        return {"arg": _arg(_free(t, names), args)}


def _free(t, names: list):
    """t with each bound variable the name names gives it."""
    if isinstance(t, list):
        return [_free(e, names) for e in t]
    if not isinstance(t, dict):
        return t
    if t.get("kind") == "bound":
        return {"kind": "free", "name": names[t["index"]]}
    return {k: _free(v, names) for k, v in t.items()}


def _arg(t: dict, args: list) -> int:
    if t not in args:
        args.append(t)
    return args.index(t)


def _primed(t: dict) -> bool:
    while t["kind"] in ("index", "field"):
        t = t["map"] if t["kind"] == "index" else t["of"]
    return t["kind"] == "free" and t.get("primed", False)


def _fill_primed(form, primed):
    """form with the primed of each atom in it the arguments' own."""
    if isinstance(form, dict):
        if "atom" in form and isinstance(form["atom"], dict) and "text" in form["atom"]:
            return {"atom": dict(form["atom"], primed=primed)}
        return {k: _fill_primed(v, primed) for k, v in form.items()}
    if isinstance(form, list):
        return [_fill_primed(v, primed) for v in form]
    return form


def walk(doc: dict, checks: str, *flags) -> tuple:
    from csdfbmc.__main__ import main
    with tempfile.TemporaryDirectory() as d:
        path = os.path.join(d, "diagram.json")
        with open(path, "w", encoding="utf-8") as f:
            json.dump(doc, f, ensure_ascii=False)
        out, err = io.StringIO(), io.StringIO()
        with redirect_stdout(out), redirect_stderr(err):
            code = main([path, checks, "--evaluator-module", f"csdfbmc.python_glue {checks}", "--json", "--max-states", MAX_STATES, *flags])
    return code, out.getvalue(), err.getvalue()


class AgreementTest(unittest.TestCase):
    def setUp(self):
        self.cwd = os.getcwd()
        os.chdir(REPO)
        self.addCleanup(os.chdir, self.cwd)
        self.client = Client(evaluator([]), NO_CLOSE)

    def examples(self):
        for name, (diagram, checks, flags) in EXAMPLES.items():
            with open(os.path.join(TESTDATA, diagram + ".json"), encoding="utf-8") as f:
                yield name, json.load(f), checks, flags

    def test_every_example_spelled_with_markers_holds_no_builtin(self):
        for name, doc, _, _ in self.examples():
            with self.subTest(name):
                # Execute
                marked = spelled_with_markers(doc, self.client)

                # Assert
                clauses = [marked["init_post"], *(e[k] for e in marked["edges"] for k in ("guard", "post")), *(x["guard"] for x in marked["ends"])]
                self.assertTrue(all(c["kind"] == "atom" for clause in clauses for c in clause))
                self.assertIn("csdfbuiltin.", json.dumps(marked, ensure_ascii=False))

    def test_every_example_spelled_with_markers_reads_as_the_same_diagram(self):
        for name, doc, _, _ in self.examples():
            with self.subTest(name):
                # Setup
                marked = spelled_with_markers(doc, self.client)

                # Execute
                got = Diagram.from_json(lifted(marked, self.client))

                # Assert
                self.assertEqual(Diagram.from_json(doc), got)

    def test_every_example_spelled_with_markers_walks_to_the_same_results(self):
        for name, doc, checks, flags in self.examples():
            for walked in ((), flags) if flags else ((),):
                with self.subTest(name, flags=walked):
                    # Setup
                    marked = spelled_with_markers(doc, self.client)

                    # Execute
                    want = walk(doc, checks, *walked)
                    got = walk(marked, checks, *walked)

                    # Assert
                    self.assertIn(want[0], (0, 1), want[2])
                    self.assertEqual(want, got)


class WrittenWithMarkersTest(unittest.TestCase):
    """An example an author wrote with markers, read by csdfparse,
    csdfinclude and csdfpromote -format json (examples/bmc/markers), gives
    what its @ spelling gives."""

    WRITTEN = {
        "printer": ("examples/bmc/markers/printer_formal.json", "examples/bmc/printer_formal.json", "examples/bmc/printer_formal_defs.py", ()),
        "attempts": ("examples/bmc/markers/attempts/attempts.json", "examples/bmc/attempts/attempts.json", "examples/bmc/attempts/checks.py",
                     ("--symmetry", "--por", "--cone")),
    }

    def setUp(self):
        self.cwd = os.getcwd()
        os.chdir(REPO)
        self.addCleanup(os.chdir, self.cwd)

    def test_an_example_written_with_markers_reads_as_its_at_spelling(self):
        for name, (marked, builtins, _, _) in self.WRITTEN.items():
            with self.subTest(name):
                # Setup
                with open(marked, encoding="utf-8") as f:
                    doc = json.load(f)
                with open(builtins, encoding="utf-8") as f:
                    want = Diagram.from_json(json.load(f))

                # Execute
                got = Diagram.from_json(lifted(doc, Client(evaluator([]), NO_CLOSE)))

                # Assert
                self.assertTrue(doc["language"])
                self.assertEqual(want, dataclasses.replace(got, name=want.name))

    def test_an_example_written_with_markers_walks_as_its_at_spelling(self):
        for name, (marked, builtins, checks, flags) in self.WRITTEN.items():
            for walked in ((), flags):
                with self.subTest(name, flags=walked):
                    # Setup
                    with open(marked, encoding="utf-8") as f:
                        doc = json.load(f)
                    with open(builtins, encoding="utf-8") as f:
                        at_spelling = json.load(f)

                    # Execute
                    want = walk(at_spelling, checks, *walked)
                    got = walk(doc, checks, *walked)

                    # Assert
                    self.assertIn(want[0], (0, 1), want[2])
                    self.assertEqual(want, got)


if __name__ == "__main__":
    unittest.main()
