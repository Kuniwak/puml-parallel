"""The checks module of examples/bmc/candidates/CANDIDATES.puml, for its
expansion (csdfparse examples/bmc/candidates/CANDIDATES.puml | csdfcstinclude |
csdfpromote -format json), and the definitions of its input function Pairs.
"""

TYPES = {"B": [f"b{n}" for n in range(5)], "I": [f"i{n}" for n in range(5)]}


def Pairs(boxes, items):
    """One candidate per empty box and item made."""
    return [(b, i) for b in boxes if at(boxes[b], "empty") for i in items]
