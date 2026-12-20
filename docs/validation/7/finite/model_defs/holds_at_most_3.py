"""A model extension file (MODEL_DEFS_ja.md) of the coin box. Its monitor: the box never holds more than 3, which
holds; the monitor keeps no auxiliary state, reads the state variable n alone and declares it. Its objective: the
edge coverage CSDF gives."""
from testgen import edge_coverage as csdf_objective  # noqa: F401

csdf_monitor_reads = ["n"]


def csdf_monitor_init(s):
    return s[1] <= 3, None


def csdf_monitor(g, b, s):
    return s[1] <= 3, None
