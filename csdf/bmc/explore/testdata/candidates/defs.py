"""The definitions of csdf/bmc/explore/testdata/candidates/CANDIDATES.puml, given to the
reference glue as DEFS: its input function Pairs."""


def Pairs(boxes, items):
    """One candidate per empty box and item made."""
    return [(b, i) for b in boxes if at(boxes[b], "empty") for i in items]
