"""The definitions the checks data members_checks.json names: the values of its types."""
from csdfbmc.values import sample


def MemberId():
    return sample(("m1", "m2", "m3"), ("m4",))


def SuspendReason():
    return ("延滞", "規約違反")
