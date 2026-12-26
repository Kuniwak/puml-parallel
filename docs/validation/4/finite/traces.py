"""4. The traces of a model, up to a length (finite mode).

A trace lists the visible events (τ is left out); ✓ may end it.
τ steps are followed up to tau_bound times in a row, so a τ loop stays finite.
"""
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TICK, internal
from step import step, terminates


def tau_closure(m, ss, tau_bound=16):
    out, frontier = set(ss), set(ss)
    for _ in range(tau_bound):
        frontier = {s2 for s in frontier for _, b, s2 in step(m, s) if internal(b)} - out
        out |= frontier
    return out


def after(m, n, tau_bound=16):
    """Pairs (trace, states reached after it) for traces of at most n events, ✓ left out."""
    level = {(): frozenset(tau_closure(m, m.init(), tau_bound))}
    result = dict(level)
    for _ in range(n):
        nxt = {}
        for t, ss in level.items():
            for s in ss:
                for _, b, s2 in step(m, s):
                    if not internal(b):
                        nxt.setdefault(t + (b,), set()).add(s2)
        level = {t: frozenset(tau_closure(m, ss, tau_bound)) for t, ss in nxt.items()}
        result.update(level)
    return result


def traces(m, n, tau_bound=16) -> set:
    a = after(m, n, tau_bound)
    out = set(a)
    out |= {t + (TICK,) for t, ss in a.items() if len(t) < n and any(terminates(m, s) for s in ss)}
    return out
