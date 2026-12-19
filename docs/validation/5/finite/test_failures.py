import unittest
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TICK
from examples import coin_box as m, shop
from failures import failures


class TestFailures(unittest.TestCase):
    def test_failures(self):

        A = {("coin", 1), ("coin", 2), ("vend",)}
        f = failures(m, 3, A)
        assert ((), frozenset({("vend",), TICK})) in f                      # Idle 0 only takes coins
        assert ((("coin", 2),), frozenset({("coin", 2), TICK})) in f        # Idle 2 takes coin.1 and vend
        assert ((("coin", 1), ("coin", 2)), frozenset(A | {TICK})) not in f  # Idle 3 is unstable (refund τ)
        assert ((("coin", 1), ("coin", 2)), frozenset({("vend",), TICK})) in f  # ... and after the τ, Idle 0
        fs = failures(shop, 2, A | {("coin", 3)})
        # After coin.3 the coin box may refund by τ; then the customer waits for goods forever: a deadlock.
        assert ((("coin", 3),), frozenset(A | {("coin", 3), TICK})) in fs
        assert ((), frozenset(A | {TICK})) in fs                               # only coin.3 is offered first


if __name__ == '__main__':
    unittest.main()
