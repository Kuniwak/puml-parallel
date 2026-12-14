import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import coin_box
from customer import customer
from compose import step

SYNC = {"coin", "vend"}
s0 = (coin_box.init()[0], customer.init()[0])
first = step(coin_box, customer, SYNC, {}, s0)
print("B", "first steps:", first)
assert first == [(("coin", 3), (("Idle", 3), "C1"))]
s1 = first[0][1]
nxt = step(coin_box, customer, SYNC, {}, s1)
assert (("vend",), (("Done", 1), "C2")) in nxt
# Both receive: the composition's input alone decides the values, whichever side is left.
from model import Model, And
def receiver(name):
    return Model(init=lambda: [0], events=lambda s: [(name, ("coin", "?"))] if s == 0 else [],
                 inputs={"coin": [7]}, guard=lambda e, s, b: True, leaves=lambda e, s, b: [],
                 guard_tree=lambda e: And(()), trans=lambda e, s, b: [1])
l, r = receiver("l"), receiver("r")
assert step(l, r, {"coin"}, {"coin": [5, 6]}, (0, 0)) == [(("coin", 5), (1, 1)), (("coin", 6), (1, 1))]
assert step(r, l, {"coin"}, {"coin": [5, 6]}, (0, 0)) == step(l, r, {"coin"}, {"coin": [5, 6]}, (0, 0))
print("B/finite ok: coin.3 synchronises without sampling")
