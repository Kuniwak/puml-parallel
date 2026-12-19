"""por.py keeps DRIVER_ja.md's promise: with true hints and a monitor that reads only what it declares, the reduced
search finds a bad state exactly when the full one does. The counterexamples break each premise."""
import unittest

import load  # noqa: F401  (the import path)
from model import Model, And
from por import reachable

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


if __name__ == "__main__":
    unittest.main()
