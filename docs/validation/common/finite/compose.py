"""Parallel composition as an operation on the internal representation.

compose(m1, m2, sync, inputs) builds one flat model with the graph API.
A synchronised pair of edges becomes one edge, whose unbound event is the two
patterns unified. Unification needs no state, since an event carries no state variable:
  c?x with c!v: c!v (no input is asked);
  c!v with c!w: c!v when v = w, else no edge;
  c?x with c?y: c?x, bound by the composition's own input `inputs`;
  c?x with c! (the send form, whose value a model's send gives): c!, whose value the sender's send gives;
  c! with c!v or with c!: c!v, or the first c!; the step needs the other side's value to be the same;
  an instance event of d with an instance event of d': the instance event of d of the two local events
    unified, bound with one key that both sides see;
  an instance event with c?x: the instance event; the plain side receives the key and the value as one
    value (key, value), or the key alone when the local event has no value (IR_Ops_Spec.thy's ev_value);
  an instance event with c!v or c!: the plain send; the instance side takes its key and its value from the
    sent value, and the step needs its own sent value, if any, to be that part.
✓ synchronises: the composition ends when both sides end.
"""
from model import Model, TAU, TICK, And, Or, Not, Leaf, Hidden, Inst, BInst


def channel(u):
    if isinstance(u, Inst):
        return channel(u.event)
    if u in (TAU, TICK) or isinstance(u, Hidden):
        return None
    return u[0]


def local(u):
    """The plain pattern inside the instance patterns u."""
    return local(u.event) if isinstance(u, Inst) else u


def sends(u) -> bool:
    """Whether the plain pattern u is the send form, whose value a model's send gives."""
    return u not in (TAU, TICK) and not isinstance(u, Hidden) and len(u) == 2 and u[1] == "!"


def literal(u) -> bool:
    return u not in (TAU, TICK) and not isinstance(u, Hidden) and len(u) == 3


def has_value(u) -> bool:
    """Whether the bound events of the pattern u have a value (IR_Ops_Spec.thy's ev_value is Some)."""
    return isinstance(u, Inst) or (u not in (TAU, TICK) and not isinstance(u, Hidden) and len(u) > 1)


def value(b):
    """The value of the bound event b: an instance's key paired with its local event's value, if any."""
    if isinstance(b, BInst):
        return (b.key, value(b.event)) if has_value_bound(b.event) else b.key
    return b[1]


def has_value_bound(b) -> bool:
    return isinstance(b, BInst) or (b not in (TAU, TICK) and not isinstance(b, Hidden) and len(b) > 1)


def as_pattern(u, b):
    """The bound event of the pattern u that the bound event b of the composition stands for."""
    if isinstance(u, Inst) and not isinstance(b, BInst):
        return unflat(u, b[1])
    if not isinstance(u, Inst) and isinstance(b, BInst):
        return local_channel(b), value(b)
    return b


def local_channel(b):
    return local_channel(b.event) if isinstance(b, BInst) else b[0]


def unflat(u, w):
    """The bound instance event of the pattern u whose value is w."""
    if not isinstance(u, Inst):
        return (u[0], w) if has_value(u) else (u[0],)
    if has_value(u.event):
        return BInst(w[0], unflat(u.event, w[1]))
    return BInst(w, unflat(u.event, None))


def flat_params(u, w):
    """The JSON parameters, the outer key first, of the bound event of the instance pattern u whose value is the JSON w."""
    if isinstance(u, Inst):
        return [w[0]] + flat_params(u.event, w[1]) if has_value(u.event) else [w]
    return [w] if has_value(u) else []


def nested_value(u, ps):
    """The JSON value of the bound event of the instance pattern u whose JSON parameters are ps (flat_params' inverse)."""
    if isinstance(u, Inst):
        return [ps[0], nested_value(u.event, ps[1:])] if has_value(u.event) else ps[0]
    return ps[0]


def side_params(side, u, ps):
    """The JSON parameters that a side whose pattern is side sees of a synchronised edge whose pattern is u and whose
    JSON parameters are ps, as as_pattern gives the bound event it sees."""
    if isinstance(side, Inst) == isinstance(u, Inst):
        return ps
    if isinstance(u, Inst):
        return [nested_value(u, ps)]
    return flat_params(side, ps[0])


def unify(p, q):
    """The unbound event both patterns stand for and the side (1 or 2) whose send gives its value, or None."""
    if p == TICK and q == TICK:
        return TICK, None
    if channel(p) is None or channel(p) != channel(q):
        return None
    if isinstance(p, Inst) and isinstance(q, Inst):
        r = unify(p.event, q.event)
        return None if r is None else (Inst(p.dict, r[0]), r[1])
    if isinstance(p, Inst) or isinstance(q, Inst):
        i, o, side = (p, q, 1) if isinstance(p, Inst) else (q, p, 2)
        if len(o) == 1:
            return None
        if o[1] == "?":
            return i, (side if sends(local(i)) else None)
        return o, (3 - side if sends(o) else None)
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
    if isinstance(u, Inst):
        return u.dict + "[" + pretty(u.event) + "]"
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

    edges, info, senders = [], {}, {}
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
                        r = unify(m1.label(e1)[1], m2.label(e2)[1])
                        if r is not None:
                            u, sender = r
                            e = ("S", e1, e2)
                            edges.append(((a, b), e, None if u == TICK else (t1, t2)))
                            info[e] = (written(a, b, t1, t2, u, m1.label(e1)[0], m2.label(e2)[0]), u)
                            senders[e] = sender

    def sides(e, s, b):
        """The two sides of a synchronised edge: (model, edge, state, the bound event it sees)."""
        _, e1, e2 = e
        return [(m1, e1, s[0], as_pattern(m1.label(e1)[1], b)), (m2, e2, s[1], as_pattern(m2.label(e2)[1], b))]

    def agree(e, s, b):
        """Each side that sends a value sends the value of the bound event it sees."""
        def keys(x):
            return (x.key,) + keys(x.event) if isinstance(x, BInst) else ()

        def inner(x):
            return inner(x.event) if isinstance(x, BInst) else x
        ok = True
        for m, ei, si, bi in sides(e, s, b):
            u = local(m.label(ei)[1])
            if sends(u):
                ok = ok and m.send(ei, si, keys(bi)) == inner(bi)[1]
            elif literal(u):
                ok = ok and u[2] == inner(bi)[1]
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
        return [x for m, ei, si, bi in sides(e, s, b) for x in m.leaves(ei, si, bi)]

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
        """Each side reads its own state variables and the parameters of the bound event it sees (side_params)."""
        a, b = src(e)
        k1, k2 = len(m1.decl(a)), len(m2.decl(b))
        v1, v2, rest = js[:k1], js[k1:k1 + k2], js[k1 + k2:]
        if e[0] == "L":
            return m1.guard_json(e[1], v1 + rest)
        if e[0] == "R":
            return m2.guard_json(e[2], v2 + rest)
        u = info[e][1]
        return (m1.guard_json(e[1], v1 + side_params(m1.label(e[1])[1], u, rest)) and
                m2.guard_json(e[2], v2 + side_params(m2.label(e[2])[1], u, rest)))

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

    def send(e, s, ks):
        if e[0] == "L":
            return m1.send(e[1], s[0], ks)
        if e[0] == "R":
            return m2.send(e[2], s[1], ks)
        return m1.send(e[1], s[0], ks) if senders[e] == 1 else m2.send(e[2], s[1], ks)

    return Model(
        init=lambda: [(s1, s2) for s1 in m1.init() for s2 in m2.init()],
        states=[(a, b) for a in m1.states for b in m2.states],
        decl=lambda sid: m1.decl(sid[0]) + m2.decl(sid[1]),
        state_id=lambda s: (m1.state_id(s[0]), m2.state_id(s[1])),
        edges=edges,
        label=lambda e: info[e],
        inputs=inputs,
        guard=guard, leaves=leaves, guard_tree=guard_tree, guard_json=guard_json, trans=trans, send=send,
        keys={**m2.keys, **m1.keys},
    )
