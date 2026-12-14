import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import coin_box
from customer import customer
from compose import step

SYNC = {"coin", "vend"}
s0 = (coin_box.init()[0], customer.init()[0])
first = step(coin_box, customer, SYNC, s0)
print("A", "first steps:", first)
assert first == [], "A: coin.3 is not in the box's sampled input [1, 2], so the pair deadlocks (a false deadlock)"
print("A/finite ok: false deadlock reproduced")
