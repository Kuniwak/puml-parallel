"""Parallel composition as an operation on the internal representation.

compose(m1, m2, sync, inputs) builds one flat model.
A synchronised pair of edges becomes one edge, whose event pattern is the two
patterns unified. Unification needs no state, since an event carries no state variable:
  c?x with c!v: c!v (no input is asked);
  c!v with c!w: c!v when v = w, else no edge;
  c?x with c?y: c?x, bound by the composition's own input `inputs`;
  c?x with c! (the send form, whose value a model's send gives): c!, whose value the sender's send gives;
  c! with c!v or with c!: c!v, or the first c!; the step needs the other side's value to be the same.
✓ synchronises: the composition ends when both sides end.
"""
from dataclasses import replace

from model import Model, TAU, TICK, And, Leaf, Hidden


def channel(u):
    if u in (TAU, TICK) or isinstance(u, Hidden):
        return None
    return u[0]


def sends(u) -> bool:
    """Whether the plain pattern u is the send form, whose value a model's send gives."""
    return u not in (TAU, TICK) and not isinstance(u, Hidden) and len(u) == 2 and u[1] == "!"


def literal(u) -> bool:
    return u not in (TAU, TICK) and not isinstance(u, Hidden) and len(u) == 3


def unify(p, q):
    """The event pattern both patterns stand for and the side (1 or 2) whose send gives its value, or None."""
    if p == TICK and q == TICK:
        return TICK, None
    if channel(p) is None or channel(p) != channel(q):
        return None
    if len(p) == 1 and len(q) == 1:
        return p, None
    if len(p) == 1 or len(q) == 1:
        return None
    if p[1] == "?":
        return q, (2 if sends(q) else None)
    if q[1] == "?":
        return p, (1 if sends(p) else None)
    if literal(p) and literal(q):
        return (p, None) if p[2] == q[2] else None
    if literal(q):
        return q, None
    return p, (1 if sends(p) else None)


def pretty(u):
    if u in (TAU, TICK):
        return u
    if isinstance(u, Hidden):
        return "tau(" + pretty(u.event) + ")"
    return u[0] + ("" if len(u) == 1 else u[1] + ("" if len(u) == 2 else str(u[2])))


def parts(name):
    """A written form "src --> dst : event ; guard ; post" split into its guard and post."""
    label = name.split(" : ", 1)[1] if " : " in name else ""
    xs = label.split(" ; ")
    return (xs[1] if len(xs) > 1 else "true"), (xs[2] if len(xs) > 2 else "")


def state(a, b):
    return f"({a}, {b})"


def side_written(name, a, b, ta, tb):
    """The written form of an edge of one side, after composition: its states become pairs."""
    label = name.split(" : ", 1)[1] if " : " in name else ""
    dst = "[*]" if ta is None or tb is None else state(ta, tb)
    return f"{state(a, b)} --> {dst}" + (f" : {label}" if label else "")


def written(a, b, t1, t2, u, n1, n2):
    """The written form of a synchronised edge: the unified event, and the conjunctions
    of the two guards and of the two posts (a glue renders them; here they are joined by `and`)."""
    if u == TICK:
        return f"{state(a, b)} --> [*]"
    g1, p1 = parts(n1)
    g2, p2 = parts(n2)
    post = " and ".join(p for p in (p1, p2) if p)
    return f"{state(a, b)} --> {state(t1, t2)} : {pretty(u)} ; ({g1}) and ({g2}) ; {post}"


def size(t) -> int:
    """The number of leaves a guard's tree reads (its leaves are numbered from 0)."""
    if isinstance(t, Leaf):
        return t.index + 1
    return max((size(x) for x in t.operands), default=0)


def shift(t, k):
    if isinstance(t, Leaf):
        return Leaf(t.index + k)
    return replace(t, operands=tuple(shift(x, k) for x in t.operands))


def state_ids(m: Model) -> list:
    """The state IDs of m that its initial states and its edges name, in the order they first appear."""
    ids = [m.state_id(s) for s in m.init()] + [x for src, _, dst in m.edges for x in (src, dst) if x is not None]
    return list(dict.fromkeys(ids))


def compose(m1: Model, m2: Model, sync: set, inputs: dict) -> Model:
    def synced(u):
        return u == TICK or channel(u) in sync

    edges, info, senders = [], {}, {}
    for a in state_ids(m1):
        for b in state_ids(m2):
            for src, e1, t1 in m1.edges:
                if src == a and not synced(m1.pattern(e1)):
                    e = ("L", e1, b); edges.append(((a, b), e, (t1, b)))
                    info[e] = (side_written(m1.name(e1), a, b, t1, b), m1.pattern(e1))
            for src, e2, t2 in m2.edges:
                if src == b and not synced(m2.pattern(e2)):
                    e = ("R", a, e2); edges.append(((a, b), e, (a, t2)))
                    info[e] = (side_written(m2.name(e2), a, b, a, t2), m2.pattern(e2))
            for s1, e1, t1 in m1.edges:
                for s2, e2, t2 in m2.edges:
                    if s1 == a and s2 == b and synced(m1.pattern(e1)):
                        r = unify(m1.pattern(e1), m2.pattern(e2))
                        if r is not None:
                            u, sender = r
                            e = ("S", e1, e2)
                            edges.append(((a, b), e, None if u == TICK else (t1, t2)))
                            info[e] = (written(a, b, t1, t2, u, m1.name(e1), m2.name(e2)), u)
                            senders[e] = sender

    def sides(e, s, b):
        """The two sides of a synchronised edge: (model, edge, state, the event it sees)."""
        _, e1, e2 = e
        return [(m1, e1, s[0], b), (m2, e2, s[1], b)]

    def agree(e, s, b):
        """Each side that sends a value sends the value of the event."""
        ok = True
        for m, ei, si, bi in sides(e, s, b):
            u = m.pattern(ei)
            if sends(u):
                ok = ok and m.send(ei, si) == bi[1]
            elif literal(u):
                ok = ok and u[2] == bi[1]
        return ok

    def guard(e, s, b):
        if e[0] == "L":
            return m1.guard(e[1], s[0], b)
        if e[0] == "R":
            return m2.guard(e[2], s[1], b)
        return all(m.guard(ei, si, bi) for m, ei, si, bi in sides(e, s, b))

    def leaves(e, s, b):
        if e[0] == "L":
            return m1.leaves(e[1], s[0], b)
        if e[0] == "R":
            return m2.leaves(e[2], s[1], b)
        left, right = sides(e, s, b)
        on = lambda side, component: getattr(side[0], component)(*side[1:])
        # guard does not evaluate the right side where the left one does not hold.
        return on(left, "leaves") + (on(right, "leaves") if on(left, "guard") else [None] * size(m2.guard_tree(e[2])))

    def guard_tree(e):
        if e[0] == "L":
            return m1.guard_tree(e[1])
        if e[0] == "R":
            return m2.guard_tree(e[2])
        t1 = m1.guard_tree(e[1])
        return And((t1, shift(m2.guard_tree(e[2]), size(t1))))

    def leaf_texts(e):
        if e[0] == "L":
            return m1.leaf_texts(e[1])
        if e[0] == "R":
            return m2.leaf_texts(e[2])
        return m1.leaf_texts(e[1]) + m2.leaf_texts(e[2])

    def trans(e, s, b):
        """A synchronised step whose sides send different values has no post-state."""
        if e[0] == "L":
            return [(t, s[1]) for t in m1.trans(e[1], s[0], b)]
        if e[0] == "R":
            return [(s[0], t) for t in m2.trans(e[2], s[1], b)]
        if not agree(e, s, b):
            return []
        (_, e1, s1, b1), (_, e2, s2, b2) = sides(e, s, b)
        return [(t1, t2) for t1 in m1.trans(e1, s1, b1) for t2 in m2.trans(e2, s2, b2)]

    def send(e, s):
        if e[0] == "L":
            return m1.send(e[1], s[0])
        if e[0] == "R":
            return m2.send(e[2], s[1])
        return m1.send(e[1], s[0]) if senders[e] == 1 else m2.send(e[2], s[1])

    # The state variables of the two sides are told apart by the side's number, and so are their values, keys and entries.
    ms = (m1, m2)

    def var_of(s):
        return {(i, x): (i, v) for i, m in enumerate(ms) for x, v in m.var_of(s[i]).items()}

    def dict_of(v):
        d = ms[v[0]].dict_of(v[1])
        return None if d is None else {(v[0], k): (v[0], y) for k, y in d.items()}

    def put_entry(x, k, y, s):
        """An entry or a key of the other side has no place in the dictionary."""
        i, name = x
        if k[0] != i:
            return s if y is None and dict_of(var_of(s).get(x, (i, None))) is not None else None
        if y is not None and y[0] != i:
            return None
        t = ms[i].put_entry(name, k[1], None if y is None else y[1], s[i])
        return None if t is None else (s[0], t) if i else (t, s[1])

    return Model(
        init=lambda: [(s1, s2) for s1 in m1.init() for s2 in m2.init()],
        state_id=lambda s: (m1.state_id(s[0]), m2.state_id(s[1])),
        edges=edges,
        name=lambda e: f"{m1.name(e[1])} || {m2.name(e[2])}" if e[0] == "I" else info[e][0],
        pattern=lambda e: info[e][1],
        inputs=inputs,
        guard=guard, leaves=leaves, guard_tree=guard_tree, leaf_texts=leaf_texts, trans=trans, send=send,
        start_edge=("I", m1.start_edge, m2.start_edge),
        var_of=var_of,
        dict_of=dict_of,
        local_id=lambda v: ms[v[0]].local_id(v[1]),
        put_entry=put_entry,
    )
