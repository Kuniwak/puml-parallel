"""The statistics and the bound of the bounded model checker (DRIVER_ja.md#探索の統計).

Counterexamples: a driver that counts a transition once per edge, one that ends with 0 at the bound, and one whose search
stops early, whose counts depend on the order of the search."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from step import step
from symmetry import canonical
from test_symmetry import SAME, lock
from typed import Defs, Typed
from typed_examples import COIN_BOX, NEVER_LINKED, UNBOUND_COIN_BOX

BACKWARDS = lambda ts: list(reversed(ts))


def never(holds=lambda g, b, s: True, init=0, count=lambda g: g):
    """The definitions with a monitor that counts by count and asks holds of each transition."""
    return Defs({**NEVER_LINKED, "csdf_monitor_init": lambda s: (True, init),
                 "csdf_monitor": lambda g, b, s: (holds(g, b, s), count(g))})


def stats(*args, **options):
    status, _, err = drivers.bmc_run(*args, **options)
    return status, json.loads(err[-1])


def reachable(m):
    """The states, the transitions and the greatest distance, computed from the model alone."""
    level, seen, ts, depth = set(m.init()), set(m.init()), set(), 0
    while level:
        new = set()
        for s in level:
            for _, b, s2 in step(m, s):
                ts.add((s, b, s2))
                new.add(s2)
        level = new - seen
        seen |= level
        depth += bool(level)
    return {"version": 1, "states": len(seen), "transitions": len(ts), "depth": depth, "reductions": []}


class StatisticsTest(unittest.TestCase):
    def test_a_finished_search_counts_what_the_model_has(self):
        self.assertEqual(stats(COIN_BOX, never()), (0, reachable(COIN_BOX.model)))

    def test_a_finished_search_counts_the_same_in_any_order(self):
        self.assertEqual(stats(COIN_BOX, never()), stats(COIN_BOX, never(), order=BACKWARDS))

    def test_counterexample_a_search_stopped_by_a_counterexample_counts_by_its_order(self):
        unsold = never(lambda g, b, s: s[0] != "Done")
        a, b = stats(COIN_BOX, unsold), stats(COIN_BOX, unsold, order=BACKWARDS)
        self.assertEqual((a[0], b[0]), (6, 6))
        self.assertNotEqual(a[1], b[1])

    def test_the_auxiliary_state_of_the_monitor_tells_states_apart(self):
        parity = stats(COIN_BOX, never(count=lambda g: 1 - g))
        self.assertGreater(parity[1]["states"], stats(COIN_BOX, never())[1]["states"])

    def test_two_edges_with_one_event_and_one_post_state_are_one_transition(self):
        twice = lambda ts: ts + ts
        self.assertEqual(stats(COIN_BOX, never(), order=twice), stats(COIN_BOX, never()))

    def test_every_search_that_ends_for_a_verdict_writes_the_statistics_last(self):
        for want, t, defs, options in ((0, COIN_BOX, never(), {}), (5, UNBOUND_COIN_BOX, never(), {"check_unbound": True}),
                                       (6, COIN_BOX, never(lambda g, b, s: False), {}), (9, COIN_BOX, never(), {"max_states": 1})):
            with self.subTest(want):
                status, _, err = drivers.bmc_run(t, defs, **options)
                self.assertEqual((status, len(err)), (want, 1 if want == 0 else 2))
                self.assertEqual(set(json.loads(err[-1])), {"version", "states", "transitions", "depth", "reductions"})


class BoundTest(unittest.TestCase):
    N = reachable(COIN_BOX.model)["states"]

    def test_the_bound_is_met_only_when_a_state_is_left(self):
        self.assertEqual(stats(COIN_BOX, never(), max_states=self.N), stats(COIN_BOX, never()))
        status, s = stats(COIN_BOX, never(), max_states=self.N - 1)
        self.assertEqual((status, s["states"]), (9, self.N - 1))

    def test_counterexample_ending_with_0_at_the_bound_hides_a_counterexample(self):
        vends = never(lambda g, b, s: s[0] != "Done")
        self.assertEqual(drivers.bmc_run(COIN_BOX, vends)[0], 6)
        self.assertEqual(drivers.bmc_run(COIN_BOX, vends, max_states=1)[0], 9)


class ReductionTest(unittest.TestCase):
    def test_a_reduction_is_named_and_may_lower_the_count(self):
        # take?x of the values a and b, which the model does not tell apart
        t = Typed(model=lock(), channel_types={"take": "Coin"}, var_types={"Free": {}, "Held": {"x": "Coin"}}, make_state=None)
        self.assertEqual(stats(t, never()), (0, {"version": 1, "states": 3, "transitions": 4, "depth": 1, "reductions": []}))
        self.assertEqual(stats(t, never(), visited=lambda s, g: (canonical(s, [f for f, _ in SAME(s)]), g), reductions=("SYMMETRY",)),
                         (0, {"version": 1, "states": 2, "transitions": 3, "depth": 1, "reductions": ["SYMMETRY"]}))


if __name__ == "__main__":
    unittest.main()
