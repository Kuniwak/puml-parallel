"""The definitions the checks data openclose_checks.json names: the values of its types."""
from csdfbmc.values import sample


def UserId():
    return sample(("u1", "u2", "u3"), ("u4",))
