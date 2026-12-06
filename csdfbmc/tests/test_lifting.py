"""csdfirbmc reads a diagram whose clauses spell the constructs as markers
through its glue's lift, into the tree the builtins give, and refuses a
marker it cannot read so (docs/NO_BUILTIN_SYNTAX.md)."""
import unittest

from csdfbmc.lifting import lifted, marked, with_clauses
from csdfbmc.protocol import NO_CLOSE, Client
from csdfbmc.python_glue import evaluator
from csdfbmc.tests import fixture
from csdfbmc.tests.fixture import atom, bound, diagram, edge, eq, exists, lit

PYTHON = {"name": "python", "version": "2"}


def python_client() -> Client:
    """A client of the reference glue, loaded in-process."""
    return Client(evaluator([]), NO_CLOSE)


def clauses(doc: dict) -> list:
    """Every clause of doc, a list of its conjuncts."""
    found = []
    with_clauses(doc, lambda clause, role: found.append(clause) or clause)
    return found

# A counter down to zero, whose builtins are written by the tools' syntax.
BUILTINS = diagram({"a": ["n"], "b": ["n"]}, "a", init_post=[eq("n'", lit(2))], edges=[
    edge("a", "a", "dec", guard=[atom("$n > 0")], post=[atom("$n' == $n - 1")]),
    edge("a", "b", "stop", guard=[eq("n", lit(0))], post=[eq("n'", "n")]),
], types={"n": "N"})

# BUILTINS with its builtins spelled as markers of the Python glue.
MARKERS = dict(diagram({"a": ["n"], "b": ["n"]}, "a", init_post=[atom("csdfbuiltin.eq($n', 2)")], edges=[
    edge("a", "a", "dec", guard=[atom("$n > 0")], post=[atom("$n' == $n - 1")]),
    edge("a", "b", "stop", guard=[atom("csdfbuiltin.eq($n, 0)")], post=[atom("csdfbuiltin.eq($n', $n)")]),
], types={"n": "N"}), language=PYTHON)

CHECKS = "TYPES = {'N': range(3)}\n"


def walk(test, d, *args):
    from csdfbmc.__main__ import main
    return fixture.run_main(test, main, d, "--evaluator-module", "csdfbmc.python_glue", *args, checks=CHECKS)


def with_init(d, *init_post):
    return dict(d, init_post=list(init_post))


def with_stop_guard(d, *guard):
    return dict(d, edges=[d["edges"][0], dict(d["edges"][1], guard=list(guard))])


class LiftedTest(unittest.TestCase):
    def test_a_marker_binding_a_name_reads_it_as_a_bound_variable(self):
        tests = {
            "one binder": ('csdfbuiltin.exists("N", ?k, csdfbuiltin.eq($n\', ?k))', [exists("N", eq("n'", bound(0)))]),
            "a binder in a binder": ('csdfbuiltin.exists("N", ?k, csdfbuiltin.exists("N", ?j, csdfbuiltin.eq(?k, ?j)))',
                                     [exists("N", exists("N", eq(bound(1), bound(0))))]),
            "a bound name in an index": ('csdfbuiltin.exists("K", ?k, csdfbuiltin.eq($n\', csdfbuiltin.index($m, ?k)))',
                                         [exists("K", eq("n'", fixture.idx("m", bound(0))))]),
            "a question mark bound by no exists stays text": ("$n' == len(\"CLOSE?会員ID\")", [atom("$n' == len(\"CLOSE?会員ID\")")]),
        }
        for name, (text, want) in tests.items():
            with self.subTest(name):
                # Setup
                terms = [fixture.idx("m", "k")] if "${}" in text else []
                doc = dict(MARKERS, init_post=[atom(text, *terms)])

                # Execute
                got = lifted(doc, python_client())

                # Assert
                self.assertEqual(want, got["init_post"])


    def test_an_index_and_a_field_are_read_as_the_accesses_of_the_tree(self):
        tests = {
            "an index": ("csdfbuiltin.eq($n', csdfbuiltin.index($m, $k))", [eq("n'", fixture.idx("m", "k"))]),
            "a field of an index": ('csdfbuiltin.eq($n\', csdfbuiltin.field(csdfbuiltin.index($m, $k), "f"))',
                                    [eq("n'", fixture.fld(fixture.idx("m", "k"), "f"))]),
            "an index by a field": ('csdfbuiltin.eq($n\', csdfbuiltin.index($m, csdfbuiltin.field($r, "k")))',
                                    [eq("n'", fixture.idx("m", fixture.fld("r", "k")))]),
        }
        for name, (text, want) in tests.items():
            with self.subTest(name):
                # Setup
                doc = dict(MARKERS, init_post=[atom(text)])

                # Execute
                got = lifted(doc, python_client())

                # Assert
                self.assertEqual(want, got["init_post"])

    def test_a_let_is_read_as_its_body_with_each_bound_hole_replaced_by_its_term(self):
        tests = {
            "a hole of an atom": ("csdfbuiltin.let($x > 0, $x, csdfbuiltin.index($m, $k))",
                                  [atom("${} > 0", fixture.idx("m", "k"))]),
            "a hole and its value after the step": ("csdfbuiltin.let($x' > $x, $x', csdfbuiltin.index($m', $k), $x, csdfbuiltin.index($m, $k))",
                                                    [atom("${} > ${}", fixture.idx("m'", "k"), fixture.idx("m", "k"))]),
            "a free hole beside a bound one": ("csdfbuiltin.let($x > $n, $x, $n)", [atom("$n > $n")]),
            "a hole of a construct": ("csdfbuiltin.let(csdfbuiltin.eq($x', 0), $x', csdfbuiltin.index($m', $k))",
                                      [eq(fixture.idx("m'", "k"), lit(0))]),
        }
        for name, (text, want) in tests.items():
            with self.subTest(name):
                # Setup
                doc = dict(MARKERS, init_post=[atom(text)])

                # Execute
                got = lifted(doc, python_client())

                # Assert
                self.assertEqual(want, got["init_post"])

    def test_an_any_is_read_as_the_variable_after_the_step_ranging_over_its_type(self):
        # Setup
        doc = dict(MARKERS, edges=[edge("a", "a", "dec", post=[atom('csdfbuiltin.any_value($n\', "N")')])])

        # Execute
        got = lifted(doc, python_client())

        # Assert
        self.assertEqual([{"kind": "any_value", "var": {"kind": "free", "name": "n", "primed": True}, "type": "N"}], got["edges"][0]["post"])

    def test_an_any_of_a_variable_before_the_step_is_refused(self):
        # Setup
        doc = dict(MARKERS, edges=[edge("a", "a", "dec", post=[atom('csdfbuiltin.any_value($n, "N")')])])

        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "not a variable after the step"):
            lifted(doc, python_client())

    def test_a_let_under_or_over_an_exists_captures_no_variable(self):
        tests = {
            "a let inside an exists whose term reads its variable": (
                'csdfbuiltin.exists("N", ?k, csdfbuiltin.let($x > 0, $x, csdfbuiltin.index($m, ?k)))',
                [exists("N", atom("${} > 0", fixture.idx("m", bound(0))))]),
            "a let whose body holds an exists": (
                'csdfbuiltin.let(csdfbuiltin.exists("N", ?j, $x > ?j), $x, csdfbuiltin.index($m, $k))',
                [exists("N", atom("${} > ${}", fixture.idx("m", "k"), bound(0)))]),
            "a let whose term reads a variable an exists of its body binds, which stays free": (
                'csdfbuiltin.let(csdfbuiltin.exists("N", ?k, $x > ?k), $x, csdfbuiltin.index($m, $k))',
                [exists("N", atom("${} > ${}", fixture.idx("m", "k"), bound(0)))]),
            "a let inside two exists whose term reads the outer one's variable": (
                'csdfbuiltin.exists("N", ?i, csdfbuiltin.exists("N", ?j, csdfbuiltin.let($x > ?j, $x, csdfbuiltin.index($m, ?i))))',
                [exists("N", exists("N", atom("${} > ${}", fixture.idx("m", bound(1)), bound(0))))]),
        }
        for name, (text, want) in tests.items():
            with self.subTest(name):
                # Setup
                doc = dict(MARKERS, init_post=[atom(text)])

                # Execute
                got = lifted(doc, python_client())

                # Assert
                self.assertEqual(want, got["init_post"])

    def test_a_lets_term_is_shifted_past_each_binder_it_goes_under(self):
        from csdfbmc.lifting import _let_in

        # Setup
        body = exists("N", atom("$x > ${}", bound(0)))

        # Execute
        got = _let_in(body, {("x", False): fixture.idx("m", bound(0))})

        # Assert
        self.assertEqual(exists("N", atom("${} > ${}", fixture.idx("m", bound(1)), bound(0))), got)

    def test_a_conjunction_of_no_marker_is_read_as_its_conjuncts_where_a_language_is_recorded(self):
        tests = {
            "a language recorded": (dict(BUILTINS, language=PYTHON), [atom("$n' >= 0"), atom("$n' < 3")]),
            "no language recorded": (BUILTINS, [atom("$n' >= 0 and $n' < 3")]),
        }
        for name, (d, want) in tests.items():
            with self.subTest(name):
                # Setup
                doc = with_init(d, atom("$n' >= 0 and $n' < 3"))

                # Execute
                got = lifted(doc, python_client())

                # Assert
                self.assertEqual(want, got["init_post"])

    def test_a_conjunction_of_markers_is_read_as_the_conjuncts_the_split_gives(self):
        # Setup
        doc = dict(MARKERS, init_post=[atom("csdfbuiltin.eq($n', 2) and $n' >= 0"), atom("$n' < 3")])

        # Execute
        got = lifted(doc, python_client())

        # Assert
        self.assertEqual([eq("n'", lit(2)), atom("$n' >= 0"), atom("$n' < 3")], got["init_post"])

class LiftedAtTest(unittest.TestCase):
    def test_an_at_marker_reads_as_the_at_of_its_states(self):
        tests = {
            "one state": ('csdfbuiltin.at(${}, "busy")', {"kind": "builtin", "op": "at", "args": [fixture.idx("m", "k")], "state": "busy"}),
            "two states": ('csdfbuiltin.at(${}, "busy", "done")',
                           {"kind": "builtin", "op": "at", "args": [fixture.idx("m", "k")], "states": ["busy", "done"]}),
        }
        for name, (text, want) in tests.items():
            with self.subTest(name):
                # Setup
                doc = dict(MARKERS, init_post=[atom(text, fixture.idx("m", "k"))])

                # Execute
                got = lifted(doc, python_client())

                # Assert
                self.assertEqual([want], got["init_post"])


class MarkedTest(unittest.TestCase):
    def setUp(self):
        self.client = python_client()

    def test_marked_spells_every_builtin_and_binder_as_a_marker_that_lifts_back(self):
        tests = {
            "builtins": BUILTINS,
            "a binder in a binder": with_init(BUILTINS, exists("N", exists("N", eq("n'", bound(1)), eq(bound(0), bound(1))))),
            "an atom under a binder": with_init(BUILTINS, exists("N", atom("$n' == ${}", bound(0)))),
        }
        for name, d in tests.items():
            with self.subTest(name):
                # Execute
                got = marked(d, self.client)

                # Assert
                self.assertEqual(PYTHON, got["language"])
                self.assertTrue(all(c["kind"] == "atom" for clause in clauses(got) for c in clause))
                self.assertEqual(fixture.load(d), fixture.load(lifted(got, self.client)))

    def test_marked_writes_a_binder_as_a_bound_hole_fresh_against_the_words_of_its_clause(self):
        tests = {
            "a binder named by the rule of the tools (representative value)": (
                exists("N", atom("$n' == ${}", bound(0))), 'csdfbuiltin.exists("N", ?csdf_bound, $n\' == ?csdf_bound)'),
            "a binder whose name the text writes, renamed": (
                exists("N", atom("$n' == len(\"?csdf_bound\") + ${}", bound(0))),
                'csdfbuiltin.exists("N", ?csdf_bound2, $n\' == len("?csdf_bound") + ?csdf_bound2)'),
        }
        for name, (conjunct, want) in tests.items():
            with self.subTest(name):
                # Execute
                got = marked(with_init(BUILTINS, conjunct), self.client)

                # Assert
                self.assertEqual(want,
                                 _spelled(got["init_post"][0]))


def _spelled(a: dict) -> str:
    """The atom a as written, each hole $name or ?name of its argument."""
    out = a["text"][0]
    for h, t in zip(a["holes"], a["text"][1:]):
        arg = a["args"][h]
        out += ("" if arg["name"].startswith("?") else "$") + arg["name"] + ("'" if arg.get("primed") else "") + t
    return out


class RoundTripTest(unittest.TestCase):
    def test_a_marker_spelled_otherwise_than_the_glue_renders_it_is_read_alike(self):
        # Setup
        client = python_client()
        canonical = lifted(dict(MARKERS, init_post=[atom("csdfbuiltin.eq($n', 2)")]), client)

        # Execute
        got = lifted(dict(MARKERS, init_post=[atom("csdfbuiltin.eq( $n' ,2 )")]), client)

        # Assert
        self.assertEqual(canonical["init_post"], got["init_post"])

    def test_a_lift_the_glue_does_not_lift_back_from_its_rendering_is_refused(self):
        # Setup: a glue whose render spells eq as ne.
        inner = evaluator([])

        def wrong(request):
            if request.get("op") == "render":
                f = request["form"]
                request = dict(request, form={"ne": f["eq"]} if "eq" in f else f)
            return inner(request)
        doc = dict(MARKERS, init_post=[atom("csdfbuiltin.eq($n', 2)")])

        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "the python glue lifts the atom 'csdfbuiltin.eq\\(\\$0, 2\\)' as .*, but lifts "
                                                "its own rendering of that, 'csdfbuiltin.ne\\(\\$0, 2\\)', as"):
            lifted(doc, Client(wrong, NO_CLOSE))


    def test_a_glue_binding_otherwise_once_only_the_bound_holes_are_cut_is_refused(self):
        # Setup: a glue lifting every atom after its first as an atom of its
        # language, binding nothing.
        inner, lifts = evaluator([]), []

        def forgetful(request):
            if request.get("op") == "lift":
                lifts.append(request)
                if len(lifts) > 1:
                    return {"lifted": {"atom": {"text": ["x"], "holes": [], "primed": []}}}
            return inner(request)
        doc = dict(MARKERS, init_post=[atom('csdfbuiltin.exists("N", ?k, csdfbuiltin.eq($n\', ?k))')])

        # Execute, Assert
        with self.assertRaisesRegex(ValueError, "the glue is wrong"):
            lifted(doc, Client(forgetful, NO_CLOSE))


class LiftingTest(unittest.TestCase):
    def test_a_diagram_spelling_its_builtins_as_markers_walks_as_with_the_builtins(self):
        tests = {
            "eq": (BUILTINS, MARKERS),
            "exists": (with_init(BUILTINS, exists("N", eq("n'", bound(0)))),
                       with_init(MARKERS, atom('csdfbuiltin.exists("N", ?k, csdfbuiltin.eq($n\', ?k))'))),
            "a conjunction of a marker and an atom": (
                with_stop_guard(BUILTINS, eq("n", lit(0)), atom("$n >= 0")),
                with_stop_guard(MARKERS, atom("csdfbuiltin.eq($n, 0) and $n >= 0"))),
        }
        for name, (builtins, markers) in tests.items():
            with self.subTest(name):
                # Execute
                want = walk(self, builtins, "--json")
                got = walk(self, markers, "--json")

                # Assert
                self.assertEqual(1, want[0], want[2])
                self.assertEqual(want, got)

    def test_a_marker_it_cannot_read_is_refused(self):
        tests = {
            "a marker without a language recorded": (
                {k: v for k, v in MARKERS.items() if k != "language"},
                "the atom 'csdfbuiltin.eq($0, 2)' holds a marker, but the diagram records no language; record ' CSDF-LANGUAGE python 2"),
            "another language": (dict(MARKERS, language={"name": "go", "version": "2"}),
                                 "the diagram records the language go 2, but the glue reads python, marker version 2"),
            "another marker version": (dict(MARKERS, language={"name": "python", "version": "1"}),
                                       "the diagram records the language python 1, but the glue reads python, marker version 2"),
            "a construct csdfirbmc does not evaluate yet": (
                with_init(MARKERS, atom("csdfbuiltin.remove($n, $n)")), "csdfirbmc does not read the construct remove yet"),
            "a term of the glue's language": (
                with_init(MARKERS, atom("csdfbuiltin.eq($n', 1 + 1)")), "csdfirbmc does not read a term of the glue's language in a construct yet"),
            "a call of the marker package of no marker's shape": (
                with_init(MARKERS, atom("csdfbuiltin.eq($n')")), "which is no marker of the Python glue: want csdfbuiltin.eq(TERM, TERM)"),
        }
        for name, (d, said) in tests.items():
            with self.subTest(name):
                # Execute
                code, _, err = walk(self, d)

                # Assert
                self.assertEqual(2, code)
                self.assertIn(said, err)

    def test_a_diagram_recording_its_language_without_markers_walks_as_without_it(self):
        # Execute
        want = walk(self, BUILTINS, "--json")
        got = walk(self, dict(BUILTINS, language=PYTHON), "--json")

        # Assert
        self.assertEqual(want, got)


if __name__ == "__main__":
    unittest.main()
