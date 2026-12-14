import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import coin_box
from customer import customer
from compose import step

SYNC = {"coin", "vend"}
s0 = (coin_box.init()[0], customer.init()[0])
first = step(coin_box, customer, SYNC, s0)
print("B", "first steps:", first)
assert first == [(("coin", 3), (("Idle", 3), "C1"))]
s1 = first[0][1]
nxt = step(coin_box, customer, SYNC, s1)
assert (("vend",), (("Done", 1), "C2")) in nxt
print("B/finite ok: coin.3 synchronises without sampling")
