"""1. The transition function for animation and BMC (finite mode).

step(m, s) gives every (edge, event, post-state) the model allows from s.
The driver assembles it from the parts: state_id, edges and label,
the built-in binding with the send values, the key lists and the inputs, guard and trans.
✓ is left out (it has no post-state); see terminates.
"""
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TICK, pattern_events_finite, out_edges


def step(m, s) -> list:
    out = []
    for e in out_edges(m, s):
        u = m.label(e)[1]
        if u == TICK:
            continue
        for b in pattern_events_finite(m, u, lambda ks: m.send(e, s, ks)):
            if m.guard(e, s, b):
                out += [(e, b, s2) for s2 in m.trans(e, s, b)]
    return out


def terminates(m, s) -> bool:
    return any(u == TICK and m.guard(e, s, TICK) for e in out_edges(m, s) for u in [m.label(e)[1]])
