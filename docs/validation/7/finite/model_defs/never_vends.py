"""A model extension file (MODEL_DEFS_ja.md) of the coin box. Its monitor: the box never vends, which breaks at a state
of Done; the monitor keeps no auxiliary state, and declares no state variables it reads. Its objective: the guard
MC/DC CSDF gives."""
from testgen import mcdc as csdf_objective  # noqa: F401


def csdf_monitor_init(s):
    return s[0] != "Done", None


def csdf_monitor(g, b, s):
    return s[0] != "Done", None
