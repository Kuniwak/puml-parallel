"""3. Guard evaluation (finite mode).

denotes_guard_tree combines the guard analyser's leaves by the tree of the guard's operators on booleans.
consistent checks that this equals the guard evaluator (the rule in MODEL_ja.md). A leaf is None where the analyser does
not know its truth value, as python does not evaluate the second operand of a false conjunction.
"""
from itertools import product
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import Leaf


def denotes_guard_tree(tree, leaves) -> bool:
    """The value of the guard. A leaf not known counts as false: by sound, the value would be the same were it true."""
    if isinstance(tree, Leaf):
        return leaves[tree.index] or False
    return tree.value([denotes_guard_tree(t, leaves) for t in tree.operands])


def leaf_ids(tree) -> list:
    if isinstance(tree, Leaf):
        return [tree.index]
    return [i for t in tree.operands for i in leaf_ids(t)]


def numbered(tree, leaves) -> bool:
    """The leaves of the tree, read left to right, are Leaf 0, Leaf 1, ..., one per analysed leaf."""
    return leaf_ids(tree) == list(range(len(leaves)))


def sound(tree, leaves, value) -> bool:
    """The guard has the value whatever the leaves not known are."""
    return all(denotes_guard_tree(tree, known) == value
               for known in product(*((False, True) if x is None else (x,) for x in leaves)))


def consistent(m, e, s, b) -> bool:
    if not numbered(m.guard_tree(e), m.leaves(e, s, b)):
        return False
    return sound(m.guard_tree(e), m.leaves(e, s, b), m.guard(e, s, b))
