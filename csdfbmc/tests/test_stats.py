"""csdfirbmc --stats: per edge, how much the walk tried and enumerated, and
what nothing determined, which ranged over its type."""
import json
import unittest

from csdfbmc.tests import fixture
from csdfbmc.tests.fixture import atom, builtin, diagram, edge, eq, family, idx

# n counts to 2; inc forgets to keep q, which so ranges over its type.
FORGETFUL = diagram({"a": ["n", "q"]}, "a", init_post=[atom("$n' == 0"), atom("$q' == 0")], edges=[
    edge("a", "a", "inc", guard=[atom("$n < 2")], post=[atom("$n' == $n + 1")], drawn=[("d.puml", 7)]),
], types={"n": "N", "q": "Q"})
CHECKS = 'TYPES = {"N": [0, 1, 2], "Q": [0, 1]}\n'


def walk(test, *args):
    from csdfbmc.__main__ import main
    return fixture.run_main(test, main, FORGETFUL, "--evaluator-module", "csdfbmc.python_glue", *args, checks=CHECKS)


class StatsTest(unittest.TestCase):
    def test_each_edge_says_what_it_tried_and_what_ranged_over_its_type(self):
        # Execute
        code, out, err = walk(self, "--stats")

        # Assert
        self.assertEqual(1, code, err)
        self.assertIn("stats per edge, most valuations checked first:\n"
                      "  [0] a --> a : inc (d.puml:L7): tried 5, pruned 0, guard evaluated 5, guard held 3, valuations checked 6, successors 6; "
                      "ranged over their types: q'\n", out)

    def test_the_json_gives_them_too_with_workers_or_without(self):
        for args in ((), ("--jobs", "2")):
            with self.subTest(args=args):
                # Execute
                _, out, err = walk(self, "--stats", "--json", *args)

                # Assert
                self.assertEqual([{"edge": "a --> a : inc (d.puml:L7)", "index": 0, "tried": 5, "pruned": 0, "pruned_by": {}, "guard_evaluated": 5, "guard_held": 3, "checked": 6,
                                   "successors": 6, "ranged": ["q'"]}], json.loads(out)["stats"], err)

    def test_without_it_nothing_is_said(self):
        # Execute
        _, out, _ = walk(self)
        _, js, _ = walk(self, "--json")

        # Assert
        self.assertNotIn("stats", out)
        self.assertNotIn("stats", json.loads(js))


class PrunedByTest(unittest.TestCase):
    # c?k?x: @at(m[k], s), then $x > 5; the start state has no instance,
    # make?k makes k at s.
    INSTANCES = diagram({"q": ["m"]}, "q", init_post=[builtin("empty", "m'")], edges=[
        edge("q", "q", "c?k?x", guard=[builtin("at", idx("m", "k"), state="s"), atom("$x > 5")], post=[builtin("frame", "m'", "m")], drawn=[("d.puml", 3)]),
        edge("q", "q", "make?k", guard=[builtin("notin", "k", "m")], post=[builtin("frame", "m'", "m", "k"), builtin("at", idx("m'", "k"), state="s")], drawn=[("d.puml", 4)]),
    ], families=[family("m", "none", {"none": [], "s": []}, key="k")], channels={"c": ["K", "X"], "make": ["K"]})
    CHECKS = 'TYPES = {"K": [1, 2], "X": [0, 1, 2]}\n'

    # INSTANCES but that c?k?x draws k from the keys of m.
    DRAWN = diagram({"q": ["m"]}, "q", init_post=[builtin("empty", "m'")], edges=[
        edge("q", "q", "c?k?x", guard=[builtin("in", "k", "m"), atom("$x > 5")], post=[builtin("frame", "m'", "m")], drawn=[("d.puml", 3)]),
        edge("q", "q", "make?k", guard=[builtin("notin", "k", "m")], post=[builtin("frame", "m'", "m", "k"), builtin("at", idx("m'", "k"), state="s")], drawn=[("d.puml", 4)]),
    ], families=[family("m", "none", {"none": [], "s": []}, key="k")], channels={"c": ["K", "X"], "make": ["K"]})

    def test_each_kind_of_step_says_what_it_pruned(self):
        from csdfbmc.__main__ import main
        # Of the 4 states, c is dropped as a whole at the one with no
        # instance (6); at the two with one (3 each), @at rejects the k not
        # at s, or k's level leaves out the key m has not; $x > 5 is no step
        # of the product but the rest.
        tests = {
            "an @at step": (self.INSTANCES, {"at": 6, "edge": 6}),
            "a level drawn from a map": (self.DRAWN, {"drawn": 6, "edge": 6}),
        }
        for name, (d, want) in tests.items():
            with self.subTest(name):
                # Execute
                _, out, err = fixture.run_main(self, main, d, "--evaluator-module", "csdfbmc.python_glue", "--stats", "--json", checks=self.CHECKS)

                # Assert
                stats = {s["edge"]: (s["pruned"], s["pruned_by"]) for s in json.loads(out)["stats"]}
                self.assertEqual((12, want), stats["q --> q : c?k?x (d.puml:L3)"], err)

    def test_the_text_says_it_after_the_count(self):
        from csdfbmc.__main__ import main

        # Execute
        _, out, err = fixture.run_main(self, main, self.INSTANCES, "--evaluator-module", "csdfbmc.python_glue", "--stats", checks=self.CHECKS)

        # Assert
        self.assertIn("  [0] q --> q : c?k?x (d.puml:L3): tried 24, pruned 12 (at 6, edge 6), ", out, err)


class ShallowTest(unittest.TestCase):
    def test_a_conjunct_reading_a_field_bound_from_an_early_field_is_asked_before_a_later_field_ranges(self):
        from csdfbmc.__main__ import main

        # Setup: the equality binds k to a, a field before w, which the
        # first conjunct reads; $k > 0 rejects a = 0 before w ranges.
        d = diagram({"a": []}, "a", edges=[
            edge("a", "a", "c?a?w?k", guard=[atom("$w >= 0"), eq("k", "a"), atom("$k > 0")], drawn=[("d.puml", 3)]),
        ], channels={"c": ["N", "N", "N"]})

        # Execute
        _, out, err = fixture.run_main(self, main, d, "--evaluator-module", "csdfbmc.python_glue", "--stats", "--json", checks=CHECKS)

        # Assert
        stats = json.loads(out)["stats"][0]
        self.assertEqual((9, 3, 12), (stats["tried"], stats["pruned"], stats["guard_evaluated"]), err)
