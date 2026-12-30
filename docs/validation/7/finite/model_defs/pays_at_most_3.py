"""A model extension file (MODEL_DEFS_ja.md) of the coin box. Its monitor: the coins paid in all are at most 3. The
total is no state variable of the box: the monitor keeps it as its auxiliary state, counted up to 4 so that it takes
finitely many values. The box refunds, by an internal event, when it holds 3, and takes coins again, so that the
property breaks.

Its objective, a tuple compared in lexicographic order: how many of the two sides of the box's limit, n + x <= 3, are
tried for certain, the on point (n + x = 3) and the off point (n + x = 4), then how many may be. Its items: the sides."""

SIDES = {"on": 3, "off": 4}


def csdf_monitor_init(s):
    return True, 0


def csdf_monitor(g, b, s):
    paid = min(g + (b[1] if isinstance(b, tuple) and b[0] == "coin" else 0), 4)
    return paid <= 3, paid


def csdf_items(edges, guard_tree, explored):
    return SIDES


def csdf_covers(guard_tree, r, side):
    return any(e == "e_coin" and s[1] + b[1] == SIDES[side] for e, s, b in r.points)


def csdf_item_json(edge_name, leaf_texts, event_json, side):
    return {"side": side}


def csdf_objective(guard_tree, certain, possible):
    return tuple(sum(csdf_covers(guard_tree, r, side) for side in SIDES) for r in (certain, possible))
