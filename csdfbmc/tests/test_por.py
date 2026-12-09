"""Partial-order reduction: the transitions of one instance that moves
independently of everything else are taken alone, and the walk finds what
it found without."""
import unittest

from csdfbmc.checks import NO_CODE, Checks
from csdfbmc.tests import fixture
from csdfbmc.tests.fixture import atom, bound, builtin, diagram, edge, end, eq, exists, family, fld, idx
from csdfbmc.tests.test_explore import MEMBERS
from csdfbmc.values import sample

IDS = {"k": ["a", "b", "c"]}
OPEN, CLOSE, DROP = MEMBERS["edges"]

# MEMBERS without DROP: an instance never returns to where it was, so the
# cycle proviso does not expand every state in full.
ONE_WAY = dict(MEMBERS, edges=[OPEN, CLOSE])


def with_guard(e, *more):
    return dict(e, guard=e["guard"] + list(more))


def with_post(e, *more):
    return dict(e, post=e["post"] + list(more))


class IndependenceTest(unittest.TestCase):
    def test_independent_instances_are_walked_one_at_a_time(self):
        # Execute
        full = fixture.explorer(ONE_WAY, Checks(code=NO_CODE, types=IDS)).run()
        reduced = fixture.explorer(ONE_WAY, Checks(code=NO_CODE, types=IDS), por=True).run()

        # Assert
        self.assertEqual(27, len(full.states))
        self.assertLess(len(reduced.states), len(full.states))
        self.assertEqual(fixture.findings(full), fixture.findings(reduced))
        self.assertEqual(set(full.deadlocks), set(reduced.deadlocks))

    def test_an_instance_moves_alone_when_the_other_variables_are_framed(self):
        # Setup
        d = dict(ONE_WAY, vars=fixture.typed_vars({"r": ["m", "n"]}), init_post=ONE_WAY["init_post"] + [atom("$n' == 0")],
                 edges=[with_post(OPEN, eq("n'", "n")), with_post(CLOSE, eq("n'", "n"))])
        checks = fixture.local_checks(types=dict(IDS, n=[0, 1, 2]), invariants={"small": lambda n: n < 1})

        # Execute
        full = fixture.explorer(d, checks).run()
        reduced = fixture.explorer(d, checks, por=True).run()

        # Assert
        self.assertLess(len(reduced.states), len(full.states))
        self.assertEqual(fixture.findings(full), fixture.findings(reduced))
        self.assertEqual(set(full.deadlocks), set(reduced.deadlocks))

    def test_what_ties_the_instances_together_keeps_every_transition(self):
        others = {"count": [0]}
        tests = {
            "a guard reading the whole map": (dict(ONE_WAY, edges=[with_guard(OPEN, atom("len($m) < 2")), CLOSE]), Checks(code=NO_CODE, types=IDS)),
            "a guard reading another instance": (fixture.redeclared(dict(ONE_WAY, edges=[with_guard(edge("r", "r", "OPEN?k?j", guard=OPEN["guard"], post=OPEN["post"]), builtin("notin", "j", "m")), CLOSE])),
                                                 Checks(code=NO_CODE, types=dict(IDS, j=IDS["k"]))),
            # ∃ k binds its own k, an index, not the field k it shadows.
            "a guard reading another instance under an ∃ that shadows the field": (
                dict(ONE_WAY, edges=[with_guard(OPEN, exists("k", builtin("notin", bound(0), "m"))), CLOSE]), Checks(code=NO_CODE, types=IDS)),
            "an invariant reading the map": (ONE_WAY, fixture.local_checks(types=IDS, invariants={"few": lambda m: len(m) < 3})),
            "a ghost update on its event": (ONE_WAY, fixture.local_checks(types=IDS, ghosts={"opened": (0, {"OPEN": lambda opened: opened + 1})})),
            "a ghost update reading the map": (ONE_WAY, fixture.local_checks(types=IDS, ghosts={"size": (0, {"CLOSE": lambda m: len(m)})})),
            "a tau edge out of the state": (dict(ONE_WAY, edges=[OPEN, dict(CLOSE, channel="tau", label="tau?k")], channels=dict(ONE_WAY["channels"], tau=["k"])),
                                            Checks(code=NO_CODE, types=IDS)),
            "an edge to another state": (dict(ONE_WAY, states=["r", "s"], vars=fixture.typed_vars({"r": ["m"], "s": []}), edges=[OPEN, CLOSE, edge("r", "s", "STOP")]),
                                         Checks(code=NO_CODE, types=IDS)),
            "an edge that moves the map and a variable": (
                dict(ONE_WAY, vars=fixture.typed_vars({"r": ["m", "n"]}), init_post=ONE_WAY["init_post"] + [atom("$n' == 0")],
                     edges=[with_post(OPEN, eq("n'", "n")), with_post(CLOSE, atom("$n' == $n"))]), Checks(code=NO_CODE, types=dict(IDS, **others))),
            "an edge whose post leaves another variable to range over its type": (
                dict(ONE_WAY, vars=fixture.typed_vars({"r": ["m", "n"]}), init_post=ONE_WAY["init_post"] + [atom("$n' == 0")]),
                fixture.local_checks(types=dict(IDS, n=[0, 1, 2]), invariants={"small": lambda n: n < 1})),
        }
        for name, (d, checks) in tests.items():
            with self.subTest(name):
                # Execute
                full = fixture.explorer(d, checks).run()
                reduced = fixture.explorer(d, checks, por=True).run()

                # Assert
                self.assertEqual(len(full.states), len(reduced.states))
                self.assertEqual(fixture.findings(full), fixture.findings(reduced))


class SameFindingsTest(unittest.TestCase):
    """The findings with and without the reduction: deadlocks, broken
    invariants, cycles, empty posts and the bound reached."""

    def test_the_examples_find_the_same_with_partial_order_reduction(self):
        tests = {"printer": ({}, False),
                 "attempts": ({"avoid": "DONE"}, False)}
        # No example moves an instance alone: RESUBMIT reads the instance it
        # replaces, which ties the attempts together.
        for name, (options, fewer) in tests.items():
            with self.subTest(name):
                # Execute
                full, reduced = fixture.example(name, **options).run(), fixture.example(name, por=True, **options).run()

                # Assert
                self.assertTrue(fixture.findings(full))
                self.assertEqual(fixture.findings(full), fixture.findings(reduced))
                self.assertEqual(fewer, len(reduced.states) < len(full.states))

    def test_small_diagrams_find_the_same_with_partial_order_reduction(self):
        stuck = dict(CLOSE, guard=CLOSE["guard"] + [atom("${} > 0", fld(idx("m", "k"), "cnt"))])
        tests = {
            "deadlocks with the map closed": (ONE_WAY, Checks(code=NO_CODE, types=IDS), {}),
            "a cycle through every instance": (MEMBERS, Checks(code=NO_CODE, types=IDS), {"avoid": "OPEN"}),
            "a cycle within the states named": (MEMBERS, Checks(code=NO_CODE, types=IDS), {"avoid": "OPEN", "within": ["r"]}),
            "a broken invariant over another variable": (
                dict(ONE_WAY, vars=fixture.typed_vars({"r": ["m", "n"]}), init_post=ONE_WAY["init_post"] + [atom("$n' == 0")],
                     edges=[with_post(OPEN, eq("n'", "n")), with_post(CLOSE, eq("n'", "n")),
                            edge("r", "r", "INC", guard=[atom("$n < 2")], post=[atom("$n' == $n + 1"), eq("m'", "m")])]),
                fixture.local_checks(types=IDS, invariants={"small": lambda n: n < 2}), {}),
            "an empty post": (dict(ONE_WAY, edges=[OPEN, with_post(CLOSE, atom("${} in ()", fld(idx("m'", "k"), "cnt")))]), Checks(code=NO_CODE, types=IDS), {}),
            "a guard that never holds": (dict(ONE_WAY, edges=[OPEN, stuck]), Checks(code=NO_CODE, types=IDS), {}),
            "the bound reached": (ONE_WAY, Checks(code=NO_CODE, types={"k": sample(["a", "b"], beyond=["c"])}), {}),
            "an end edge": (
                dict(ONE_WAY, states=["r", "r_done"], vars=dict(ONE_WAY["vars"], r_done=[]),
                     edges=[OPEN, CLOSE, edge("r", "r_done", "tau", guard=[builtin("empty", "m")])], ends=[end("r_done")]),
                Checks(code=NO_CODE, types=IDS), {}),
        }
        for name, (d, checks, options) in tests.items():
            with self.subTest(name):
                # Execute
                full = fixture.explorer(d, checks, **options).run()
                reduced = fixture.explorer(d, checks, por=True, **options).run()

                # Assert
                self.assertEqual(fixture.findings(full), fixture.findings(reduced))
                self.assertEqual(set(full.deadlocks), set(reduced.deadlocks))
