import unittest
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TAU, TICK
from examples import coin_box as m, shop
from guard import consistent


class TestGuard(unittest.TestCase):
    def test_guard(self):

        for n in range(5):
            for x in (-1, 0, 1, 2, 3):
                assert consistent(m, "e_coin", ("Idle", n), ("coin", x))
            assert consistent(m, "e_vend", ("Idle", n), ("vend",))
            assert consistent(m, "e_refund", ("Idle", n), TAU)
            assert consistent(m, "e_end", ("Done", n), TICK)
        # The structural guard evaluator, on JSON values, agrees with the guard evaluator.
        for n in range(5):
            for x in (-1, 0, 1, 2, 3):
                assert m.guard_json("e_coin", [n, x]) == m.guard("e_coin", ("Idle", n), ("coin", x))
            assert m.guard_json("e_vend", [n]) == m.guard("e_vend", ("Idle", n), ("vend",))
        # The composition: a synchronised edge's guard is both sides' guards, its leaves both sides' leaves.
        for src, e, _ in shop.edges:
            for n in range(5):
                s = ((src[0], n), (src[1],))
                for b in ([("coin", 3), ("coin", 1)] if shop.label(e)[1][0:1] == ("coin",) else [shop.label(e)[1]]):
                    assert consistent(shop, e, s, b)
                    js = [n] + ([b[1]] if isinstance(b, tuple) and len(b) == 2 else [])
                    assert shop.guard_json(e, js) == shop.guard(e, s, b)


if __name__ == '__main__':
    unittest.main()
