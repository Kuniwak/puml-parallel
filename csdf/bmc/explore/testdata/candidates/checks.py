"""The checks module of csdf/bmc/explore/testdata/candidates/CANDIDATES.puml, for its
expansion (csdfpromote -format json csdf/bmc/explore/testdata/candidates/CANDIDATES.puml), and the definitions of its input function Pairs.
"""

TYPES = {"B": [f"b{n}" for n in range(5)], "I": [f"i{n}" for n in range(5)]}


def Pairs(boxes, items):
    """One candidate per empty box and item made."""
    return [(b, i) for b in boxes if at(boxes[b], "empty") for i in items]
