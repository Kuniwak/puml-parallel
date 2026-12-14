import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TAU, coin_box as m
from step import step, terminates

assert step(m, ("Idle", 0)) == [("e_coin", ("coin", 1), ("Idle", 1)), ("e_coin", ("coin", 2), ("Idle", 2))]
assert step(m, ("Idle", 3)) == [("e_vend", ("vend",), ("Done", 1)), ("e_refund", TAU, ("Idle", 0))]
assert step(m, ("Done", 1)) == [] and terminates(m, ("Done", 1))
print("1/finite ok")
