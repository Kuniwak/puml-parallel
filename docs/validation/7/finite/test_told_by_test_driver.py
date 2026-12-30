"""What the test generation driver counts as told apart (testgen.Tell) is what the test driver tells, on the coin box: an
implementation is driven that after a trace goes on as the box does after another one. The test driver sees its answers
alone."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
import testgen
from typed import Defs
from typed_examples import ALPHABET, COIN_BOX, LINKED

DEFS = Defs(LINKED)
M = COIN_BOX.model


class Swapped(drivers.ModelAdapter):
    """The box, which after its n-th event is in the state given, whatever it did."""

    def __init__(self, n, state):
        super().__init__(COIN_BOX, DEFS, ALPHABET)
        self.n, self.state = n, state

    def reset(self):
        super().reset()
        self.fired = 0
        self.swap()

    def swap(self):
        if self.fired == self.n:
            self.s = self.state

    def fire(self, event):
        done = super().fire(event)
        if done:
            self.fired += 1
            self.swap()
        return done


def line(steps):
    return json.dumps({"version": 1, "steps": [drivers.OBSERVED if c == testgen.OBSERVE else
                                               drivers.perform(drivers.event_json(COIN_BOX, DEFS, c.event))
                                               for c in testgen.observed(steps)]})


def drive(n, state, steps):
    """Whether the test driver finds the implementation wrong; None when the implementation, by its own choices, never
    fires the n events before the state given."""
    adapter = Swapped(n, state)
    status, _ = drivers.test_driver(COIN_BOX, DEFS, adapter, [line(steps)], ALPHABET)
    return status == drivers.NO if adapter.fired >= n else None


class ToldByTestDriverTest(unittest.TestCase):
    def test_a_pair_told_for_certain_is_always_told_and_a_pair_not_told_never_is(self):
        x = testgen.explore(M, 100)
        walker = testgen.Walker(M, x)
        tell = walker.tell

        def after(steps):
            here = x.first
            for c in steps:
                here = walker.out[here][c][0]
            return here

        place = {name: p for p, name in tell.names.items()}
        seqs, checked = [()], {"sure": 0, "maybe": 0, "never": 0}
        for steps in seqs:
            here = after(steps)
            if len(steps) < 4 and here is not None:
                seqs += [steps + (c,) for c, _, _ in x.steps[here]]
            sure, maybe = (r.told for r in walker.records(steps))
            arrivals = {}  # trace -> the numbers of the events after which the sequence is at its end
            for n in range(len(steps) + 1):
                at = after(steps[:n])
                if at is not None:
                    trace = tell.names[after(steps[:n - 1])] + (steps[n - 1].event,) if n else ()
                    arrivals.setdefault(trace, []).append((n, at))
            for trace, ns in arrivals.items():
                for other, states in place.items():
                    if states == ns[0][1]:
                        continue
                    pair = testgen.Pair(trace, other)
                    found = [{drive(n, s, steps) for s in states} for n, _ in ns]  # for each arrival
                    kind = "sure" if pair in sure else "maybe" if pair in maybe else "never"
                    checked[kind] += found != [{None}] * len(found)
                    with self.subTest(steps=steps, pair=pair):
                        if kind == "sure":
                            self.assertTrue(any(False not in at for at in found))
                        elif kind == "never":
                            self.assertFalse(any(True in at for at in found))
        self.assertTrue(all(checked.values()), checked)


if __name__ == "__main__":
    unittest.main()
