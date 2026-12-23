"""A model extension file (MODEL_DEFS_ja.md) of the coin box. Its monitor: the box never holds more than 3, which
holds; the monitor keeps no auxiliary state, reads the state variable n alone and declares it. Its objective, a
number: the edge coverage CSDF gives, of what the runs may take. Its items: the edges alone."""
from testgen import covers as csdf_covers, edge_coverage, item_json as csdf_item_json, items  # noqa: F401

csdf_monitor_reads = ["n"]


def csdf_monitor_init(s):
    return s[1] <= 3, None


def csdf_monitor(g, b, s):
    return s[1] <= 3, None


def csdf_objective(guard_tree, certain, possible):
    return edge_coverage(guard_tree, possible)


def csdf_items(edges, guard_tree):
    return (item for item in items(edges, guard_tree) if item[1] is None)
