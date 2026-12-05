"""The truth structure of a guard atom of csdfglue-python, for selecting
tests (docs/GLUE_COMMANDS.md, Boundaries): or, and and not are the tree,
any other expression a leaf. A leaf has points when it compares the atom's
only argument with a literal; it has none otherwise, as the glue cannot
tell them.
"""
from __future__ import annotations

import ast


def tree(node: ast.expr, names: list[str]) -> dict:
    """The TREE of the guard's expression node, whose arguments are read as
    names."""
    if isinstance(node, ast.BoolOp):
        return {"or" if isinstance(node.op, ast.Or) else "and": [tree(v, names) for v in node.values]}
    if isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.Not):
        return {"not": tree(node.operand, names)}
    return {"leaf": {"points": _points(node, names)}}


def _points(node: ast.expr, names: list[str]) -> list[dict] | None:
    """The points of the leaf node, None when the glue cannot tell them."""
    if len(names) != 1:
        return None
    if _is_name(node, names[0]):
        return [{"on": [True], "off": [False]}]
    if not (isinstance(node, ast.Compare) and len(node.ops) == 1):
        return None
    op, left, right = node.ops[0], node.left, node.comparators[0]
    if _is_name(right, names[0]) and isinstance(left, ast.Constant):
        left, right, op = right, left, _FLIPPED.get(type(op), type(op))()
    if not (_is_name(left, names[0]) and isinstance(right, ast.Constant)):
        return None
    c = right.value
    if type(op) in _OFF and _is_int(c):
        return [{"on": [c], "off": [c + _OFF[type(op)]]}]
    if isinstance(op, (ast.Eq, ast.NotEq)) and isinstance(c, bool):
        return [{"on": [c], "off": [not c]}]
    return None


# The comparison an operator is with its operands swapped.
_FLIPPED = {ast.Lt: ast.Gt, ast.Gt: ast.Lt, ast.LtE: ast.GtE, ast.GtE: ast.LtE}

# Per operator comparing an argument with an integer c, the step from c, on
# the boundary, to the integer just off it, on the other side.
_OFF = {ast.Eq: 1, ast.NotEq: 1, ast.Lt: -1, ast.LtE: 1, ast.Gt: 1, ast.GtE: -1}


def _is_name(node: ast.expr, name: str) -> bool:
    return isinstance(node, ast.Name) and node.id == name


def _is_int(c) -> bool:
    return isinstance(c, int) and not isinstance(c, bool)
