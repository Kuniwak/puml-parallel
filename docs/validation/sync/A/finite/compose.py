"""Design A: each side binds its events by itself (its inputs sampled),
then two bound events synchronise when they are equal (what join_input does).
"""
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TICK, TAU, bind
from pattern import channel


def _side(m, s):
    """(edge, bound event, post-state) a side can take alone, ✓ left out."""
    out = []
    for e, u in m.events(s):
        if u == TICK:
            continue
        for b in bind(m, s, u):
            if m.guard(e, s, b):
                out += [(e, b, s2) for s2 in m.trans(e, s, b)]
    return out


def step(m1, m2, sync, s):
    s1, s2 = s
    l, r = _side(m1, s1), _side(m2, s2)
    out = [(b, (t1, s2)) for _, b, t1 in l if channel(b) not in sync]
    out += [(b, (s1, t2)) for _, b, t2 in r if channel(b) not in sync]
    out += [(b, (t1, t2)) for _, b, t1 in l for _, c, t2 in r if b == c and channel(b) in sync]
    return out
