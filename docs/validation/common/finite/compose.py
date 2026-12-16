"""Parallel composition as an operation on the internal representation.

compose(m1, m2, sync, inputs) builds one flat model with the graph API.
A synchronised pair of edges becomes one edge, whose unbound event is the two
patterns unified. Unification needs no state, since an event carries no state variable:
  c?x with c!v: c!v (no input is asked);
  c!v with c!w: c!v when v = w, else no edge;
  c?x with c?y: c?x, bound by the composition's own input `inputs`.
✓ synchronises: the composition ends when both sides end.
"""
from model import Model, TAU, TICK, And, Or, Not, Leaf


def channel(u):
    return None if u in (TAU, TICK) else u[0]


def unify(p, q):
    """The unbound event both patterns stand for, or None."""
    if p == TICK and q == TICK:
        return TICK
    if channel(p) is None or channel(p) != channel(q):
        return None
    if len(p) == 1 and len(q) == 1:
        return p
    if len(p) == 1 or len(q) == 1:
        return None
    if p[1] == "?":
        return q
    if q[1] == "?" or p[2] == q[2]:
        return p
    return None


def pretty(u):
    if u in (TAU, TICK):
        return u
    return u[0] + ("" if len(u) == 1 else u[1] + ("" if u[1] == "?" else str(u[2])))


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
    """The number of leaves a connective tree reads (its leaves are numbered from 0)."""
    if isinstance(t, Leaf):
        return t.index + 1
    if isinstance(t, Not):
        return size(t.operand)
    return max((size(x) for x in t.operands), default=0)


def shift(t, k):
    if isinstance(t, Leaf):
        return Leaf(t.index + k)
    if isinstance(t, Not):
        return Not(shift(t.operand, k))
    return type(t)(tuple(shift(x, k) for x in t.operands))


def compose(m1: Model, m2: Model, sync: set, inputs: dict) -> Model:
    def synced(u):
        return u == TICK or channel(u) in sync

    edges, info = [], {}
    for a in m1.states:
        for b in m2.states:
            for src, e1, t1 in m1.edges:
                if src == a and not synced(m1.label(e1)[1]):
                    e = ("L", e1, b); edges.append(((a, b), e, (t1, b)))
                    info[e] = (side_written(m1.label(e1)[0], a, b, t1, b), m1.label(e1)[1])
            for src, e2, t2 in m2.edges:
                if src == b and not synced(m2.label(e2)[1]):
                    e = ("R", a, e2); edges.append(((a, b), e, (a, t2)))
                    info[e] = (side_written(m2.label(e2)[0], a, b, a, t2), m2.label(e2)[1])
            for s1, e1, t1 in m1.edges:
                for s2, e2, t2 in m2.edges:
                    if s1 == a and s2 == b and synced(m1.label(e1)[1]):
                        u = unify(m1.label(e1)[1], m2.label(e2)[1])
                        if u is not None:
                            e = ("S", e1, e2)
                            edges.append(((a, b), e, None if u == TICK else (t1, t2)))
                            info[e] = (written(a, b, t1, t2, u, m1.label(e1)[0], m2.label(e2)[0]), u)

    def guard(e, s, b):
        if e[0] == "L":
            return m1.guard(e[1], s[0], b)
        if e[0] == "R":
            return m2.guard(e[2], s[1], b)
        return m1.guard(e[1], s[0], b) and m2.guard(e[2], s[1], b)

    def leaves(e, s, b):
        if e[0] == "L":
            return m1.leaves(e[1], s[0], b)
        if e[0] == "R":
            return m2.leaves(e[2], s[1], b)
        return m1.leaves(e[1], s[0], b) + m2.leaves(e[2], s[1], b)

    def guard_tree(e):
        if e[0] == "L":
            return m1.guard_tree(e[1])
        if e[0] == "R":
            return m2.guard_tree(e[2])
        t1 = m1.guard_tree(e[1])
        return And((t1, shift(m2.guard_tree(e[2]), size(t1))))

    def src(e):
        return next(a for a, x, _ in edges if x == e)

    def guard_json(e, js):
        a, b = src(e)
        k1, k2 = len(m1.decl(a)), len(m2.decl(b))
        v1, v2, rest = js[:k1], js[k1:k1 + k2], js[k1 + k2:]
        if e[0] == "L":
            return m1.guard_json(e[1], v1 + rest)
        if e[0] == "R":
            return m2.guard_json(e[2], v2 + rest)
        return m1.guard_json(e[1], v1 + rest) and m2.guard_json(e[2], v2 + rest)

    def trans(e, s, b):
        if e[0] == "L":
            return [(t, s[1]) for t in m1.trans(e[1], s[0], b)]
        if e[0] == "R":
            return [(s[0], t) for t in m2.trans(e[2], s[1], b)]
        return [(t1, t2) for t1 in m1.trans(e[1], s[0], b) for t2 in m2.trans(e[2], s[1], b)]

    return Model(
        init=lambda: [(s1, s2) for s1 in m1.init() for s2 in m2.init()],
        states=[(a, b) for a in m1.states for b in m2.states],
        decl=lambda sid: m1.decl(sid[0]) + m2.decl(sid[1]),
        state_id=lambda s: (m1.state_id(s[0]), m2.state_id(s[1])),
        edges=edges,
        label=lambda e: info[e],
        inputs=inputs,
        guard=guard, leaves=leaves, guard_tree=guard_tree, guard_json=guard_json, trans=trans,
    )
