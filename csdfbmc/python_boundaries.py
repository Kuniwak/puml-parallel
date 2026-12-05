"""The truth structure of a guard atom of csdfglue-python, for selecting
tests (docs/GLUE_COMMANDS.md, Boundaries): or, and and not are the tree,
any other expression a leaf.
"""
from __future__ import annotations

import ast


def tree(node: ast.expr) -> dict:
    """The TREE of the guard's expression node."""
    if isinstance(node, ast.BoolOp):
        return {"or" if isinstance(node.op, ast.Or) else "and": [tree(v) for v in node.values]}
    if isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.Not):
        return {"not": tree(node.operand)}
    return {"leaf": {"points": None}}
