import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TAU, TICK, coin_box as m
from guard import consistent

for n in range(5):
    for x in (-1, 0, 1, 2, 3):
        assert consistent(m, "e_coin", ("Idle", n), ("coin", x))
    assert consistent(m, "e_vend", ("Idle", n), ("vend",))
    assert consistent(m, "e_refund", ("Idle", n), TAU)
    assert consistent(m, "e_end", ("Done", n), TICK)
print("3/finite ok")
