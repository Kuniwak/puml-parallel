"""The definitions the checks data modes_checks.json names: the values of its types."""
from csdfbmc.values import sample


def MemberId():
    return sample(("m1", "m2"), ("m3",))


def ReviewId():
    return sample(("r1", "r2"), ("r3",))


def SuspendReason():
    return ("延滞", "規約違反")
