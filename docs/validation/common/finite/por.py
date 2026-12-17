"""Partial-order reduction as DRIVER_ja.md lets a bounded model checker do it: by the edges' hints alone.

At a state, when an enabled transition's edge writes nothing the monitor reads and is independent of every other
enabled edge (neither writes what the other reads or writes), the search takes that transition alone. The models here
are acyclic, so the search needs no cycle proviso.
"""
from step import step


def independent(hints, e1, e2):
    (r1, w1), (r2, w2) = hints[e1], hints[e2]
    return not (set(w1) & (set(r2) | set(w2))) and not (set(w2) & (set(r1) | set(w1)))


def reduced_step(m, s, hints, monitor_reads):
    """The transitions from s that the search takes: one invisible independent transition when there is one."""
    ts = step(m, s)
    if monitor_reads is None or any(hints.get(e) is None for e, _, _ in ts):
        return ts
    for t in ts:
        e = t[0]
        if not set(hints[e][1]) & set(monitor_reads) and all(independent(hints, e, f) for f, _, _ in ts if f != e):
            return [t]
    return ts


def reachable(m, hints=None, monitor_reads=None):
    """The states the search visits; without hints or a monitor's read declaration, every reachable state."""
    seen, todo = set(m.init()), list(m.init())
    while todo:
        s = todo.pop()
        for _, _, t in (reduced_step(m, s, hints, monitor_reads) if hints else step(m, s)):
            if t not in seen:
                seen.add(t)
                todo.append(t)
    return seen
