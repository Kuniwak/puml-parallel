"""The checks module of examples/bmc/candidates/CANDIDATES.puml, for its
expansion (csdfparse examples/bmc/candidates/CANDIDATES.puml | csdfinclude |
csdfpromote -format json), and the definitions of its input function Pairs.
"""

TYPES = {"N": [0, 1, 2], "B": [f"b{n}" for n in range(5)], "I": [f"i{n}" for n in range(5)]}


def Pairs(boxes, items):
    """One candidate per box with room and item made."""
    return [(b, i) for b in boxes if boxes[b].n < 2 for i in items]
