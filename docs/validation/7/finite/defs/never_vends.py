"""A DEFS of the coin box. Its monitor: the box never vends, which breaks at a state of Done; the monitor keeps no
auxiliary state, and declares no state variables it reads. Its objective: the guard MC/DC CSDF gives."""
from coin_types import *  # noqa: F401,F403
from testgen import mcdc as objective  # noqa: F401


def monitor_init(s):
    return s[0] != "Done", None


def monitor(g, b, s):
    return s[0] != "Done", None
