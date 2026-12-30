"""5. The stable failures of a model, up to a trace length (finite mode).

For each trace and each stable state after it, the maximal refusal is the set of
events (in the given alphabet, with ✓) the state cannot take. Every subset of it is
also a refusal; the result keeps only the maximal ones. After ✓, everything is refused.
Sampled inputs can make a refusal too big (MODEL_ja.md: a false positive of the finite mode).
"""
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import TICK, internal
from step import step, terminates
from traces import after


def initials(m, s) -> set:
    out = {b for _, b, _ in step(m, s) if not internal(b)}
    if terminates(m, s):
        out.add(TICK)
    return out


def stable(m, s) -> bool:
    return all(not internal(b) for _, b, _ in step(m, s))


def failures(m, n, alphabet, tau_bound=16) -> set:
    sigma = frozenset(alphabet) | {TICK}
    out = set()
    for t, ss in after(m, n, tau_bound).items():
        for s in ss:
            if stable(m, s):
                out.add((t, sigma - initials(m, s)))
            if terminates(m, s) and len(t) < n:
                out.add((t + (TICK,), sigma))
    return out
