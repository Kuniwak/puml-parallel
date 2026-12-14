"""Helpers shared by A and B: the channel of a pattern or a bound event."""
from model import TAU, TICK


def channel(x):
    return None if x in (TAU, TICK) else x[0]
