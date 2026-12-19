"""A DEFS of the coin box. Its monitor: the box never holds more than 3, which holds; the monitor keeps no auxiliary
state, reads the state variable n alone and declares it. Its objective: the edge coverage CSDF gives."""
from coin_types import *  # noqa: F401,F403
from testgen import edge_coverage as objective  # noqa: F401

monitor_reads = ["n"]


def monitor_init(s):
    return s[1] <= 3, None


def monitor(g, b, s):
    return s[1] <= 3, None
