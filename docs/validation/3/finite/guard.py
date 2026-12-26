"""3. Guard evaluation (finite mode).

denotes_guard_tree combines the guard analyser's leaves by the tree of the guard's operators on booleans.
consistent checks that this equals the guard evaluator (the rule in MODEL_ja.md).
"""
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import Leaf


def denotes_guard_tree(tree, leaves) -> bool:
    if isinstance(tree, Leaf):
        return leaves[tree.index]
    return tree.value([denotes_guard_tree(t, leaves) for t in tree.operands])


def leaf_ids(tree) -> list:
    if isinstance(tree, Leaf):
        return [tree.index]
    return [i for t in tree.operands for i in leaf_ids(t)]


def numbered(tree, leaves) -> bool:
    """The leaves of the tree, read left to right, are Leaf 0, Leaf 1, ..., one per analysed leaf."""
    return leaf_ids(tree) == list(range(len(leaves)))


def consistent(m, e, s, b) -> bool:
    if not numbered(m.guard_tree(e), m.leaves(e, s, b)):
        return False
    return m.guard(e, s, b) == denotes_guard_tree(m.guard_tree(e), m.leaves(e, s, b))
