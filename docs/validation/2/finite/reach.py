"""2. The transitive transition relation, bounded (finite mode, BMC).

check_invariant explores every state reachable in at most k steps
and returns a shortest path to a state breaking inv, or None.
A None here proves nothing beyond k steps and the sampled inputs; the proof is in ../../common/infinite/Model_Semantics.thy.
"""
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from step import step


def check_invariant(m, inv, k):
    frontier = [(s, []) for s in m.init()]
    seen = {s for s, _ in frontier}
    for depth in range(k + 1):
        nxt = []
        for s, path in frontier:
            if not inv(s):
                return path + [s]
            if depth == k:
                continue
            for _, b, s2 in step(m, s):
                if s2 not in seen:
                    seen.add(s2)
                    nxt.append((s2, path + [s, b]))
        frontier = nxt
    return None
