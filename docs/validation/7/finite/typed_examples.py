"""The coin box of ../../common/finite/examples.py with its declared types, its DEFS, and a variant whose post-state
can be unbound.

The channel coin carries a Coin and the state variable n is a Count; both are JSON numbers.
The variant's vend leaves n without a value when it fires with n = 2: Done(n) declares n, so that post-state is
unbound.
"""
from dataclasses import replace

import load  # noqa: F401  (the import path)
import testgen
from examples import coin_box
from typed import Typed


def _vars_of(s):
    return {} if s[1] is None else {"n": s[1]}


def _typed(m):
    return Typed(model=m, channel_types={"coin": "Coin"}, var_types={"Idle": {"n": "Count"}, "Done": {"n": "Count"}},
                 vars_of=_vars_of, make_state=lambda sid, vs: (sid, vs["n"]))


COIN_BOX = _typed(coin_box)


def _unbound_trans(e, s, b):
    if e == "e_vend" and s[1] == 2:
        return [("Done", None)]
    return coin_box.trans(e, s, b)


UNBOUND_COIN_BOX = _typed(replace(coin_box, trans=_unbound_trans))

# A variant whose refund leaves n without a value: the internal transition after coin.2 to Idle(3) gives the unbound
# post-state.
UNBOUND_REFUND_COIN_BOX = _typed(replace(coin_box, trans=lambda e, s, b: [("Idle", None)] if e == "e_refund"
                                         else coin_box.trans(e, s, b)))

# An implementation of the coin box that takes any coin, whatever it holds.
LAX_COIN_BOX = _typed(replace(coin_box, guard=lambda e, s, b: e == "e_coin" or coin_box.guard(e, s, b)))

# The DEFS of the coin box: the definitions of its type names.
DEFS = {
    "to_json_Coin": lambda v: v, "from_json_Coin": lambda j: j,
    "to_json_Count": lambda v: v, "from_json_Count": lambda j: j,
    "is_symmetric_Coin": lambda v, w: v == w, "is_symmetric_Count": lambda v, w: v == w,
}

# The model extension file of the coin box. The monitor: the box never vends.
MODEL_DEFS = {
    "csdf_monitor_init": lambda s: (s[0] != "Done", None), "csdf_monitor": lambda g, b, s: (s[0] != "Done", None),
    "csdf_monitor_reads": [],
    "csdf_objective": testgen.objective, "csdf_items": testgen.items, "csdf_covers": testgen.covers,
    "csdf_item_json": testgen.item_json,
}

# Every definition a driver may ask for, for the coin box.
LINKED = {**DEFS, **MODEL_DEFS}

# The definitions whose monitor finds every trace to hold.
NEVER_LINKED = {**LINKED, "csdf_monitor_init": lambda s: (True, None), "csdf_monitor": lambda g, b, s: (True, None)}

ALPHABET = [("coin", 1), ("coin", 2), ("vend",), "tick"]
