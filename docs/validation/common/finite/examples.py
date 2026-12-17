"""Three example models, and the parallel composition of the first two.

The coin box:
  Idle(n) --coin?x ; x > 0 and n + x <= 3 ; n' = n + x--> Idle
  Idle(n) --vend ; n >= 2 ; n' = n - 2--> Done
  Idle(n) --tau ; n == 3 ; n' = 0--> Idle          (an internal refund)
  Done(n) --> [*]
The customer: it inserts a 3-coin, then takes the goods.
  C0 --coin!3--> C1 --vend--> C2 --> [*]
The receipts: a Promotion of the local diagram
  [*] --arrive?v ; ; n' = v--> pending --accept!n--> accepted --tau--> [*]
into the dictionary rs of the global state G, written as its finite mode gives it
(INTERNAL_REPRESENTATION_ja.md#promotion): every edge is an instance event.
"""
from model import Model, TAU, TICK, And, Leaf, Hidden, Inst
from compose import compose

DESERIALIZE = {"nat": int}  # DEFS: deserialize per type

_CB_EDGES = [("Idle", "e_coin", "Idle"), ("Idle", "e_vend", "Done"),
             ("Idle", "e_refund", "Idle"), ("Done", "e_end", None)]
_CB_LABELS = {
    "e_coin": ("Idle --> Idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x", ("coin", "?")),
    "e_vend": ("Idle --> Done : vend ; n >= 2 ; n' = n - 2", ("vend",)),
    "e_refund": ("Idle --> Idle : tau ; n == 3 ; n' = 0", TAU),
    "e_end": ("Done --> [*]", TICK),
}


# The per-edge guards a glue would generate; their names are the glue's.
def _g_coin(n, x):
    return [x > 0, n + x <= 3]


def _g_vend(n):
    return [n >= 2]


def _g_refund(n):
    return [n == 3]


def _cb_leaves(e, s, b):
    _, n = s
    if e == "e_coin":
        return _g_coin(n, b[1])
    if e == "e_vend":
        return _g_vend(n)
    if e == "e_refund":
        return _g_refund(n)
    return []


_CB_TREES = {"e_coin": And((Leaf(0), Leaf(1))), "e_vend": Leaf(0),
             "e_refund": Leaf(0), "e_end": And(())}


def _cb_guard(e, s, b):
    return all(_cb_leaves(e, s, b))


def _cb_guard_json(e, js):
    n = DESERIALIZE["nat"](js[0])
    if e == "e_coin":
        return all(_g_coin(n, DESERIALIZE["nat"](js[1])))
    return all({"e_vend": _g_vend, "e_refund": _g_refund}.get(e, lambda n: [])(n))


def _cb_trans(e, s, b):
    _, n = s
    if e == "e_coin":
        return [("Idle", n + b[1])]
    if e == "e_vend":
        return [("Done", n - 2)]
    if e == "e_refund":
        return [("Idle", 0)]
    return []  # ✓ has no post-state


coin_box = Model(
    init=lambda: [("Idle", 0)],
    states=["Idle", "Done"],
    decl=lambda sid: [("n", "nat")],
    state_id=lambda s: s[0],
    edges=_CB_EDGES,
    label=lambda e: _CB_LABELS[e],
    inputs={"coin": [1, 2]},
    guard=_cb_guard,
    leaves=_cb_leaves,
    guard_tree=lambda e: _CB_TREES[e],
    guard_json=_cb_guard_json,
    trans=_cb_trans,
)

_CU_LABELS = {"k_coin": ("C0 --> C1 : coin!3", ("coin", "!", 3)),
              "k_vend": ("C1 --> C2 : vend", ("vend",)),
              "k_end": ("C2 --> [*]", TICK)}

customer = Model(
    init=lambda: [("C0",)],
    states=["C0", "C1", "C2"],
    decl=lambda sid: [],
    state_id=lambda s: s[0],
    edges=[("C0", "k_coin", "C1"), ("C1", "k_vend", "C2"), ("C2", "k_end", None)],
    label=lambda e: _CU_LABELS[e],
    inputs={},
    guard=lambda e, s, b: True,
    leaves=lambda e, s, b: [],
    guard_tree=lambda e: And(()),
    guard_json=lambda e, js: True,
    trans=lambda e, s, b: [({"k_coin": "C1", "k_vend": "C2"}[e],)] if e != "k_end" else [],
)

# The composition has no channel both sides receive on, so it needs no input.
shop = compose(coin_box, customer, {"coin", "vend"}, {})


def _rc_instance(b):
    """The key and the local bound event of an instance event, hidden or not."""
    b = b.event if isinstance(b, Hidden) else b
    return b.key, b.event


def _rc_moves(e, rs, k) -> bool:
    if e == "r_arrive":
        return k not in rs
    return k in rs and rs[k][0] == {"r_accept": "pending", "r_done": "accepted"}[e]


def _rc_with(rs, k, x):
    d = dict(rs)
    if x is None:
        del d[k]
    else:
        d[k] = x
    return ("G", tuple(sorted(d.items())))


def _rc_trans(e, s, b):
    k, lb = _rc_instance(b)
    rs = dict(s[1])
    if not _rc_moves(e, rs, k):
        return []
    if e == "r_arrive":
        return [_rc_with(rs, k, ("pending", lb[1]))]
    if e == "r_accept":
        return [_rc_with(rs, k, ("accepted", rs[k][1]))]
    return [_rc_with(rs, k, None)]


_RC_LABELS = {"r_arrive": ("G --> G : arrive?v", Inst("rs", ("arrive", "?"))),
              "r_accept": ("G --> G : accept!n", Inst("rs", ("accept", "!"))),
              "r_done": ("G --> G : tau", Hidden(Inst("rs", TAU)))}

receipts = Model(
    init=lambda: [("G", ())],
    states=["G"],
    decl=lambda sid: [("rs", "dict")],
    state_id=lambda s: s[0],
    edges=[("G", e, "G") for e in _RC_LABELS],
    label=lambda e: _RC_LABELS[e],
    inputs={"arrive": [10, 20]},
    guard=lambda e, s, b: _rc_moves(e, dict(s[1]), _rc_instance(b)[0]),
    leaves=lambda e, s, b: [_rc_moves(e, dict(s[1]), _rc_instance(b)[0])],
    guard_tree=lambda e: Leaf(0),
    # The JSON is the state's rs as [[k, [local state, n]], ...], then the key, then the local value if any.
    guard_json=lambda e, js: _rc_moves(e, {k: tuple(x) for k, x in js[0]}, js[1]),
    trans=_rc_trans,
    # The driver binds before it evaluates the guard, so the send value is total: 0 for a key not in rs.
    send=lambda e, s, ks: dict(s[1]).get(ks[0], ("", 0))[1],
    keys={"rs": [1, 2]},
)
