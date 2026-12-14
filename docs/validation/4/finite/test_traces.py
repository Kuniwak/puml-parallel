import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TICK, coin_box as m
from traces import traces

t = traces(m, 3)
assert () in t
assert (("coin", 2), ("vend",), TICK) in t
assert (("coin", 1), ("coin", 2), ("vend",)) in t
assert (("coin", 2), ("coin", 2)) not in t   # the guard n + x <= 3 refuses it
assert all(u[:-1] in t for u in t if u)       # prefix closed
print("4/finite ok")
