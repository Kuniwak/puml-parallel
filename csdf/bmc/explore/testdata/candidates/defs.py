"""The definitions of csdf/bmc/explore/testdata/candidates/CANDIDATES.puml, given to the
reference glue as DEFS: its input function Pairs."""


def Pairs(boxes, items):
    """One candidate per empty box and item made."""
    return [(b, i) for b in boxes if at(boxes[b], "empty") for i in items]


# The types the checks data names.
def B():
    return ("b0", "b1", "b2", "b3", "b4")


def I():
    return ("i0", "i1", "i2", "i3", "i4")
