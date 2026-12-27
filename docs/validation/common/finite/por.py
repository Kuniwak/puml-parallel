"""The reductions DRIVER_ja.md lets a bounded model checker make of the edges' hints, for a monitor that declares the state
variables it reads.

Partial order: at a state, when an enabled edge stays in its state, writes nothing the monitor reads and is independent of
every other edge that may run before it (neither writes what the other reads or writes), the search takes the transitions
of that edge alone. It does so only when they all lead to states the search has not met yet: otherwise it could go round a
cycle of such edges for ever, and never take the other edges.

Relevant variables: of the states with one state ID that differ only in variables outside relevant, the search visits one.

../infinite/Reduction_Proofs.thy proves that a search of this form keeps the verdict of the unreduced one, when
the monitor's declaration holds of every sequence of states and events, and not of the runs of the model alone.
"""
from step import step


def independent(hints, e1, e2):
    (r1, w1), (r2, w2) = hints[e1], hints[e2]
    return not (set(w1) & (set(r2) | set(w2))) and not (set(w2) & (set(r1) | set(w1)))


def relevant(m, hints, monitor_reads):
    """The state variables that may decide what the monitor sees: those it reads, and those read by an edge that goes to
    another state or writes one of them. An edge outside these leaves the state ID and the relevant variables alone."""
    out, grown = set(monitor_reads), True
    while grown:
        new = {x for src, e, dst in m.edges if src != dst or out & set(hints[e][1]) for x in hints[e][0]}
        grown = not new <= out
        out |= new
    return out


def representatives(m, key):
    """The states visited by the search that visits one state for each value of key."""
    seen, todo = {}, list(m.init())
    while todo:
        s = todo.pop()
        if key(s) not in seen:
            seen[key(s)] = s
            todo += [t for _, _, t in step(m, s)]
    return set(seen.values())


def may_run_before(m, s, enabled, e, hints):
    """The edges that may run from s before e does: the enabled ones, and those that these may enable, by moving to the
    source of an edge or by writing a variable it reads. None when one of them has no hints."""
    out, todo = set(), [f for f in enabled if f != e]
    while todo:
        f = todo.pop()
        if hints.get(f) is None:
            return None
        if f in out:
            continue
        out.add(f)
        targets = {dst for src, g, dst in m.edges if g == f and src != dst}
        here = {m.state_id(s)} | {dst for _, g, dst in m.edges if g in out}
        todo += [g for src, g, _ in m.edges if g != e and g not in out and src in here
                 and (src in targets or hints.get(g) is None or set(hints[f][1]) & set(hints[g][0]))]
    return out


def reduced_step(m, s, hints, monitor_reads, met):
    """The transitions from s that the search takes, having met the states met: those of one invisible edge that leads to
    states not met yet and is independent of every edge that may run before it, when there is one."""
    ts = step(m, s)
    enabled = list(dict.fromkeys(e for e, _, _ in ts))
    if monitor_reads is None or any(hints.get(e) is None for e in enabled):
        return ts
    for e in enabled:
        own = [t for t in ts if t[0] == e]
        if any(q in met or m.state_id(q) != m.state_id(s) for _, _, q in own) or set(hints[e][1]) & set(monitor_reads):
            continue
        before = may_run_before(m, s, enabled, e, hints)
        if before is not None and all(independent(hints, e, f) for f in before):
            return own
    return ts


def reachable(m, hints=None, monitor_reads=None):
    """The states the search visits; without hints or a monitor's read declaration, every reachable state."""
    seen, todo = set(m.init()), list(m.init())
    while todo:
        s = todo.pop()
        for _, _, t in (reduced_step(m, s, hints, monitor_reads, seen) if hints else step(m, s)):
            if t not in seen:
                seen.add(t)
                todo.append(t)
    return seen
