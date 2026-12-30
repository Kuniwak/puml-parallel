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
(INTERNAL_REPRESENTATION_ja.md#合成): every edge receives into k the global value, the pair (key, local value) on
arrive and accept, and the key on the channel rs of the local tau.
"""
from model import Model, TAU, TICK, And, Leaf, Hidden
from compose import compose


_CB_EDGES = [("Idle", "e_coin", "Idle"), ("Idle", "e_vend", "Done"),
             ("Idle", "e_refund", "Idle"), ("Done", "e_end", None)]
_CB_LABELS = {
    "e_start": ("[*] --> Idle : n' = 0", None),
    "e_coin": ("Idle --> Idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x", ("coin", "?")),
    "e_vend": ("Idle --> Done : vend ; n >= 2 ; n' = n - 2", ("vend",)),
    "e_refund": ("Idle --> Idle : tau ; n == 3 ; n' = 0", TAU),
    "e_end": ("Done --> [*]", TICK),
}


# The per-edge guards a glue would generate; their names are the glue's.
def _g_coin(n, x):
    return [x > 0, n + x <= 3 if x > 0 else None]  # python evaluates no second operand after a false one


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
    state_id=lambda s: s[0],
    edges=_CB_EDGES,
    name=lambda e: _CB_LABELS[e][0], pattern=lambda e: _CB_LABELS[e][1],
    inputs={"coin": [1, 2]},
    guard=_cb_guard,
    leaves=_cb_leaves,
    guard_tree=lambda e: _CB_TREES[e],
    leaf_texts=lambda e: {"e_coin": ["x > 0", "n + x <= 3"], "e_vend": ["n >= 2"], "e_refund": ["n == 3"], "e_end": []}[e],
    trans=_cb_trans,
    start_edge="e_start",
    var_of=lambda s: {} if s[1] is None else {"n": s[1]},
)

_CU_LABELS = {"k_start": ("[*] --> C0", None),
              "k_coin": ("C0 --> C1 : coin!3", ("coin", "!", 3)),
              "k_vend": ("C1 --> C2 : vend", ("vend",)),
              "k_end": ("C2 --> [*]", TICK)}

customer = Model(
    init=lambda: [("C0",)],
    state_id=lambda s: s[0],
    edges=[("C0", "k_coin", "C1"), ("C1", "k_vend", "C2"), ("C2", "k_end", None)],
    name=lambda e: _CU_LABELS[e][0], pattern=lambda e: _CU_LABELS[e][1],
    inputs={},
    guard=lambda e, s, b: True,
    leaves=lambda e, s, b: [],
    guard_tree=lambda e: And(()),
    leaf_texts=lambda e: [],
    trans=lambda e, s, b: [({"k_coin": "C1", "k_vend": "C2"}[e],)] if e != "k_end" else [],
    start_edge="k_start",
    var_of=lambda s: {},
)

# The composition has no channel both sides receive on, so it needs no input.
shop = compose(coin_box, customer, {"coin", "vend"}, {})


class Rows(tuple):
    """The value of the state variable rs: the pairs of a key and an entry, in the order of the keys."""


def _rc_instance(b):
    """The key and the local value of an event of the receipts, hidden or not; the key alone has no local value."""
    v = (b.event if isinstance(b, Hidden) else b)[1]
    return v if isinstance(v, tuple) else (v, None)


def _rc_moves(e, rs, k) -> bool:
    if e == "r_arrive":
        return k not in rs
    return k in rs and rs[k][0] == {"r_accept": "pending", "r_done": "accepted"}[e]


def _rc_guard(e, s, b) -> bool:
    """The instance of the key moves, and an accept sends the instance's own n."""
    rs = dict(s[1])
    k, v = _rc_instance(b)
    return _rc_moves(e, rs, k) and (e != "r_accept" or v == rs[k][1])


def _rc_with(rs, k, x):
    d = dict(rs)
    if x is None:
        d.pop(k, None)
    else:
        d[k] = x
    return ("G", tuple(sorted(d.items())))


def _rc_trans(e, s, b):
    k, v = _rc_instance(b)
    rs = dict(s[1])
    if not _rc_guard(e, s, b):
        return []
    if e == "r_arrive":
        return [_rc_with(rs, k, ("pending", v))]
    if e == "r_accept":
        return [_rc_with(rs, k, ("accepted", rs[k][1]))]
    return [_rc_with(rs, k, None)]


_RC_START = ("r_start", "[*] --> G")
_RC_LABELS = {"r_arrive": ("G --> G : arrive?k", ("arrive", "?")),
              "r_accept": ("G --> G : accept?k", ("accept", "?")),
              "r_done": ("G --> G : tau(rs?k)", Hidden(("rs", "?")))}

_RC_PAIRS = [(k, v) for k in (1, 2) for v in (10, 20)]

receipts = Model(
    init=lambda: [("G", ())],
    state_id=lambda s: s[0],
    edges=[("G", e, "G") for e in _RC_LABELS],
    name=lambda e: _RC_START[1] if e == _RC_START[0] else _RC_LABELS[e][0], pattern=lambda e: _RC_LABELS[e][1],
    inputs={"arrive": _RC_PAIRS, "accept": _RC_PAIRS, "rs": [1, 2]},
    guard=_rc_guard,
    leaves=lambda e, s, b: [_rc_guard(e, s, b)],
    guard_tree=lambda e: Leaf(0),
    leaf_texts=lambda e: [{"r_arrive": "k not in rs", "r_accept": "k in rs and rs[k] == ('pending', v)", "r_done": "k in rs and rs[k][0] == 'accepted'"}[e]],
    trans=_rc_trans,
    start_edge=_RC_START[0],
    var_of=lambda s: {"rs": Rows(s[1])},
    dict_of=lambda v: dict(v) if isinstance(v, Rows) else None,
    local_id=lambda v: v[0] if isinstance(v, tuple) and v[0] in ("pending", "accepted") else None,
    put_entry=lambda x, k, y, s: _rc_with(dict(s[1]), k, y) if x == "rs" else None,
)
