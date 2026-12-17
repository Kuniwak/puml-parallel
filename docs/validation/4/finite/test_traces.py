import unittest
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TICK
from examples import coin_box as m, shop, receipts
from model import BInst
from traces import traces


class TestTraces(unittest.TestCase):
    def test_traces(self):

        t = traces(m, 3)
        assert () in t
        assert (("coin", 2), ("vend",), TICK) in t
        assert (("coin", 1), ("coin", 2), ("vend",)) in t
        assert (("coin", 2), ("coin", 2)) not in t   # the guard n + x <= 3 refuses it
        assert all(u[:-1] in t for u in t if u)       # prefix closed
        ts = traces(shop, 3)
        assert (("coin", 3), ("vend",), TICK) in ts
        assert (("coin", 1),) not in ts               # the customer sends coin.3 only
        tr = traces(receipts, 4)
        # The instance's tau is left out: the key 1 can arrive again after it is accepted.
        assert (BInst(1, ("arrive", 10)), BInst(1, ("accept", 10)), BInst(1, ("arrive", 20))) in tr
        assert (BInst(1, ("arrive", 10)), BInst(1, ("arrive", 20))) not in tr


if __name__ == '__main__':
    unittest.main()
