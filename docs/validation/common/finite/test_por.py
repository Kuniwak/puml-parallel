"""por.py keeps DRIVER_ja.md's promise: with true hints and a monitor that reads only what it declares, the reduced
search finds a bad state exactly when the full one does. The counterexamples break each premise."""
import unittest

import load  # noqa: F401  (the import path)
from model import Model, And
from por import reachable, reduced_step, relevant, representatives
from step import step

# Two counters x and y, each raised once by its own edge, in either order; a state is ("S", x, y).
LABELS = {"incx": ("S --> S : incx", ("incx",)), "incy": ("S --> S : incy", ("incy",))}
HINTS = {"incx": (["x"], ["x"]), "incy": (["y"], ["y"])}


def counters():
    def trans(e, s, b):
        return [("S", 1, s[2])] if e == "incx" else [("S", s[1], 1)]

    return Model(init=lambda: [("S", 0, 0)], state_id=lambda s: s[0],
                 edges=[("S", "incx", "S"), ("S", "incy", "S")], name=lambda e: LABELS[e][0], pattern=lambda e: LABELS[e][1], inputs={},
                 guard=lambda e, s, b: s[1 if e == "incx" else 2] == 0, leaves=lambda e, s, b: [],
                 guard_tree=lambda e: And(()), trans=trans)


def bad(states):
    """The monitor: x is raised while y is not."""
    return any(s[1] == 1 and s[2] == 0 for s in states)


class PorTest(unittest.TestCase):
    def test_true_hints_and_a_declared_monitor_keep_the_verdict(self):
        m = counters()
        full, reduced = reachable(m), reachable(m, HINTS, ["x", "y"])
        self.assertEqual(bad(reduced), bad(full))

    def test_without_the_monitors_declaration_the_search_is_not_reduced(self):
        m = counters()
        self.assertEqual(reachable(m, HINTS, None), reachable(m))

    def test_counterexample_a_monitor_that_reads_more_than_it_declares_misses_the_bad_state(self):
        m = counters()
        self.assertTrue(bad(reachable(m)))
        self.assertFalse(bad(reachable(m, HINTS, ["x"])))

    def test_counterexample_a_writes_hint_that_leaves_out_a_written_variable_misses_the_bad_state(self):
        m = counters()
        wrong = {"incx": (["x"], ["x"]), "incy": (["y"], [])}
        self.assertFalse(bad(reachable(m, wrong, ["x", "y"])))

    def test_counterexample_a_monitor_that_counts_the_steps_misses_the_run_the_reduction_leaves_out(self):
        """The monitor finds x raised by the first step: the values of x decide it, but not once equal neighbours are one."""
        def found(hints):
            m = counters()
            return any(t[1] == 1 for s in m.init() for _, _, t in reduced_step(m, s, hints, ["x"], {s}))
        self.assertTrue(found({"incx": (["x"], ["x"]), "incy": (["y"], ["x", "y"])}))
        self.assertFalse(found({"incy": HINTS["incy"], "incx": HINTS["incx"]}))


def machine(init, edges):
    """The model whose edge e is edges[e] = (source, guard, the values after it, target, hints), over the values of a state."""
    return Model(init=lambda: [init], state_id=lambda s: s[0],
                 edges=[(src, e, dst) for e, (src, _, _, dst, _) in edges.items()], name=lambda e: e, pattern=lambda e: (e,), inputs={},
                 guard=lambda e, s, b: edges[e][1](*s[1:]), leaves=lambda e, s, b: [], guard_tree=lambda e: And(()),
                 trans=lambda e, s, b: [(edges[e][3], *vs) for vs in edges[e][2](*s[1:])], hints=lambda e: edges[e][4])


BOUND = 4


class LaterEdgesTest(unittest.TestCase):
    """The hints are true and the monitor, whether the state is Bad, reads no state variable."""
    def visited(self, edges):
        m = machine(("S", 0, 0), edges)
        return reachable(m), reachable(m, {e: m.hints(e) for e in edges}, [])

    def test_the_reduced_search_finds_the_bad_state(self):
        incx = ("S", lambda x, y: x == 0, lambda x, y: [(1, y)], "S", (["x"], ["x"]))
        for name, edges in (
            ("incx blocks bad, which sety enables", {
                "incx": incx,
                "sety": ("S", lambda x, y: y == 0, lambda x, y: [(x, 1)], "S", (["y"], ["y"])),
                "bad": ("S", lambda x, y: (x, y) == (0, 1), lambda x, y: [(x, y)], "Bad", (["x", "y"], []))}),
            ("incx blocks bad, an edge of the state go enters", {
                "incx": incx,
                "go": ("S", lambda x, y: True, lambda x, y: [(x, y)], "T", ([], [])),
                "bad": ("T", lambda x, y: x == 0, lambda x, y: [(x, y)], "Bad", (["x"], []))}),
            ("the second post-state of setx enables bad", {
                "setx": ("S", lambda x, y: x == 0, lambda x, y: [(1, y), (2, y)], "S", (["x"], ["x"])),
                "bad": ("S", lambda x, y: x == 2, lambda x, y: [(x, y)], "Bad", (["x"], []))}),
        ):
            with self.subTest(name):
                full, reduced = self.visited(edges)
                self.assertIn("Bad", {s[0] for s in full})
                self.assertIn("Bad", {s[0] for s in reduced})

    def test_the_reduced_search_finds_the_bad_state_beside_a_cycle(self):
        """The edges alone on the cycle must not be taken alone in every state of it: bad would never run."""
        bad = ("S", lambda x, y: True, lambda x, y: [(x, y)], "Bad", ([], []))
        for name, edges in (
            ("an edge back to its own state", {
                "stay": ("S", lambda x, y: True, lambda x, y: [(x, y)], "S", ([], [])), "bad": bad}),
            ("an edge back to a state met before", {
                "flip": ("S", lambda x, y: True, lambda x, y: [(1 - x, y)], "S", (["x"], ["x"])), "bad": bad}),
        ):
            with self.subTest(name):
                full, reduced = self.visited(edges)
                self.assertIn("Bad", {s[0] for s in full})
                self.assertIn("Bad", {s[0] for s in reduced})

    def test_an_edge_that_no_edge_enables_leaves_the_reduction_as_it_is(self):
        """never writes x and y, but its guard is false and no edge writes the z it reads."""
        full, reduced = self.visited({
            "incx": ("S", lambda x, y: x < BOUND, lambda x, y: [(x + 1, y)], "S", (["x"], ["x"])),
            "incy": ("S", lambda x, y: y < BOUND, lambda x, y: [(x, y + 1)], "S", (["y"], ["y"])),
            "never": ("S", lambda x, y: False, lambda x, y: [(0, 0)], "S", (["z"], ["x", "y"]))})
        self.assertEqual((len(full), len(reduced)), ((BOUND + 1) ** 2, 2 * BOUND + 1))


def noisy(jump=False):
    """x is raised while y holds; y is set once; z only grows. With jump, z at its bound moves to another state."""
    return machine(("S", 0, 0, 0), {
        "incx": ("S", lambda x, y, z: y == 1 and x < 2, lambda x, y, z: [(x + 1, y, z)], "S", (["x", "y"], ["x"])),
        "sety": ("S", lambda x, y, z: y == 0, lambda x, y, z: [(x, 1, z)], "S", (["y"], ["y"])),
        "incz": ("S", lambda x, y, z: z < BOUND, lambda x, y, z: [(x, y, z + 1)], "S", (["z"], ["z"])),
        **({"jump": ("S", lambda x, y, z: z == BOUND, lambda x, y, z: [(x, y, z)], "E", (["z"], []))} if jump else {})})


class RelevantTest(unittest.TestCase):
    def visited(self, m, reads):
        hints = {e: m.hints(e) for _, e, _ in m.edges}
        vs = relevant(m, hints, reads)
        return vs, representatives(m, lambda s: (s[0], *(v for x, v in zip("xyz", s[1:]) if x in vs)))

    def test_the_states_visited_show_the_monitor_every_value_it_may_see(self):
        for jump, vs in ((False, {"x", "y"}), (True, {"x", "y", "z"})):
            m = noisy(jump)
            relevant_ones, visited = self.visited(m, ["x"])
            self.assertEqual(relevant_ones, vs)
            self.assertEqual({(s[0], s[1]) for s in visited}, {(s[0], s[1]) for s in reachable(m)})

    def test_a_variable_that_decides_nothing_the_monitor_sees_multiplies_no_state(self):
        m = noisy()
        self.assertEqual((len(self.visited(m, ["x"])[1]), len(reachable(m))), (4, 4 * (BOUND + 1)))

    def test_counterexample_the_monitors_variables_alone_miss_a_value_of_them(self):
        m = noisy()
        alone = representatives(m, lambda s: s[:2])
        self.assertLess(max(s[1] for s in alone), max(s[1] for s in reachable(m)))

    def test_counterexample_a_monitor_that_reads_an_undeclared_variable_misses_the_bad_state_though_the_runs_hide_it(self):
        """y tells which of a and b ran last, as the values of x before do: over the runs of the model alone, the values of
        the declared x decide the monitor, which reads y."""
        m = machine(("S", 0, 0), {
            "a": ("S", lambda x, y: x == 0, lambda x, y: [(1, 0)], "S", (["x"], ["x", "y"])),
            "b": ("S", lambda x, y: x == 0, lambda x, y: [(2, 1)], "S", (["x"], ["x", "y"])),
            "reset": ("S", lambda x, y: x in (1, 2), lambda x, y: [(0, y)], "S", (["x"], ["x"])),
            "stop": ("S", lambda x, y: x == 0, lambda x, y: [(3, y)], "S", (["x"], ["x"]))})
        vs, visited = self.visited(m, ["x"])
        self.assertEqual(vs, {"x"})
        self.assertIn(("S", 3, 1), reachable(m))
        self.assertNotIn(("S", 3, 1), {t for s in visited for _, _, t in step(m, s)})


if __name__ == "__main__":
    unittest.main()
