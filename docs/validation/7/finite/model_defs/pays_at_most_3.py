"""A model extension file (MODEL_DEFS_ja.md) of the coin box. Its monitor: the coins paid in all are at most 3. The
total is no state variable of the box: the monitor keeps it as its auxiliary state, counted up to 4 so that it takes
finitely many values. The box refunds, by an internal event, when it holds 3, and takes coins again, so that the
property breaks.

Its objective, written with the two objectives CSDF gives and the language's arithmetic: the guard MC/DC first, the
edge coverage breaking its ties (the edge coverage is at most the number of edges, 4, less than 10)."""
from testgen import edge_coverage, mcdc


def csdf_monitor_init(s):
    return True, 0


def csdf_monitor(g, b, s):
    paid = min(g + (b[1] if isinstance(b, tuple) and b[0] == "coin" else 0), 4)
    return paid <= 3, paid


def csdf_objective(guard_tree, r):
    return 10 * mcdc(guard_tree, r) + edge_coverage(guard_tree, r)
