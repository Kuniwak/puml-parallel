"""A customer to put beside the coin box: it inserts a 3-coin, then takes the goods.

C0 --coin!3--> C1 --vend--> C2 --tick-->
Its own input is never used (it does not receive).
"""
from model import Model, TICK, And


def _events(s):
    return {"C0": [("k_coin", ("coin", "!", 3))], "C1": [("k_vend", ("vend",))], "C2": [("k_end", TICK)]}[s]


def _trans(e, s, b):
    return {"k_coin": ["C1"], "k_vend": ["C2"]}.get(e, [])


customer = Model(
    init=lambda: ["C0"],
    events=_events,
    inputs={},
    guard=lambda e, s, b: True,
    leaves=lambda e, s, b: [],
    guard_tree=lambda e: And(()),
    trans=_trans,
)
