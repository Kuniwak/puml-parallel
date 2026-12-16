"""3. Guard evaluation (finite mode).

evaluate combines the guard analyser's leaves by the guard's connective tree.
consistent checks that this equals the guard evaluator (the rule in MODEL_ja.md).
"""
import os, sys; sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "common", "finite")); import load  # noqa: E401,F401
from model import And, Leaf, Not, Or


def evaluate(tree, leaves) -> bool:
    if isinstance(tree, Leaf):
        return leaves[tree.index]
    if isinstance(tree, And):
        return all(evaluate(t, leaves) for t in tree.operands)
    if isinstance(tree, Or):
        return any(evaluate(t, leaves) for t in tree.operands)
    if isinstance(tree, Not):
        return not evaluate(tree.operand, leaves)
    raise TypeError(tree)


def leaf_ids(tree) -> list:
    if isinstance(tree, Leaf):
        return [tree.index]
    if isinstance(tree, (And, Or)):
        return [i for t in tree.operands for i in leaf_ids(t)]
    if isinstance(tree, Not):
        return leaf_ids(tree.operand)
    raise TypeError(tree)


def numbered(tree, leaves) -> bool:
    """The leaves of the tree, read left to right, are Leaf 0, Leaf 1, ..., one per analysed leaf."""
    return leaf_ids(tree) == list(range(len(leaves)))


def consistent(m, e, s, b) -> bool:
    if not numbered(m.guard_tree(e), m.leaves(e, s, b)):
        return False
    return m.guard(e, s, b) == evaluate(m.guard_tree(e), m.leaves(e, s, b))
