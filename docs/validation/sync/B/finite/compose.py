"""Design B: the sides offer unbound patterns, and a synchronised pair is unified.

c!v with c?x: x := v, no input is asked (the value range is the channel's type;
any further restriction is the receiving edge's guard).
c?x with c?y: the input defined in the parallel composition's DEFS samples the value
(the only sampling left). There is one such input, so P || Q and Q || P agree.
c!v with c!w: they synchronise when v = w.
"""
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TICK, bind
from pattern import channel


def unify(inputs, p, q):
    """The bound events both patterns stand for."""
    if channel(p) is None or channel(p) != channel(q):
        return []
    if len(p) == 1 and len(q) == 1:
        return [p]
    pv = None if p[1] == "?" else p[2]
    qv = None if q[1] == "?" else q[2]
    if pv is None and qv is None:
        return [(p[0], v) for v in inputs[p[0]]]
    if pv is None:
        return [(q[0], qv)]
    if qv is None or pv == qv:
        return [(p[0], pv)]
    return []


def _fire(m, e, s, b):
    return m.trans(e, s, b) if m.guard(e, s, b) else []


def step(m1, m2, sync, inputs, s):
    """inputs: the composition's own inputs, for the channels both sides receive on."""
    s1, s2 = s
    out = []
    for m, side in ((m1, 0), (m2, 1)):
        st = s[side]
        for e, u in m.events(st):
            if u == TICK or channel(u) in sync:
                continue
            for b in bind(m, st, u):
                for t in _fire(m, e, st, b):
                    out.append((b, (t, s2) if side == 0 else (s1, t)))
    for e1, p in m1.events(s1):
        for e2, q in m2.events(s2):
            if channel(p) in sync:
                for b in unify(inputs, p, q):
                    out += [(b, (t1, t2)) for t1 in _fire(m1, e1, s1, b) for t2 in _fire(m2, e2, s2, b)]
    return out
