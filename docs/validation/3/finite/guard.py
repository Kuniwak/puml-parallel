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


def consistent(m, e, s, b) -> bool:
    return m.guard(e, s, b) == evaluate(m.guard_tree(e), m.leaves(e, s, b))
