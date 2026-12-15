import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from examples import coin_box as m
from reach import check_invariant

assert check_invariant(m, lambda s: 0 <= s[1] <= 3, 10) is None
cex = check_invariant(m, lambda s: s[1] <= 2, 10)
assert cex == [("Idle", 0), ("coin", 1), ("Idle", 1), ("coin", 2), ("Idle", 3)], cex
from examples import shop
assert check_invariant(shop, lambda s: s[0][1] <= 3, 10) is None
print("2/finite ok")
