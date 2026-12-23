"""A model extension file (MODEL_DEFS_ja.md) of the coin box. Its monitor: the box never vends, which breaks at a state
of Done; the monitor keeps no auxiliary state, and declares no state variables it reads. Its objective and
its items: the standard ones CSDF gives."""
from testgen import covers as csdf_covers, item_json as csdf_item_json, items as csdf_items, objective as csdf_objective  # noqa: F401


def csdf_monitor_init(s):
    return s[0] != "Done", None


def csdf_monitor(g, b, s):
    return s[0] != "Done", None
