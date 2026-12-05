"""The truth structure of a guard atom of csdfglue-python, for selecting
tests (docs/GLUE_COMMANDS.md, Boundaries): or, and and not are the tree,
with a chained comparison the and of its pairs and a membership of
literals the or of its equalities, any other expression a leaf. A leaf has points when it is an argument or
compares one with a literal, the arguments it does not read null; it has
none otherwise, as the glue cannot tell them. Every leaf has its source
as an atom whose holes are the guard's.
"""
from __future__ import annotations

import ast
from typing import Callable

from csdfbmc.formal import free_names


def tree(node: ast.expr, names: list[str], atom_of: Callable[[str], dict]) -> dict:
    """The TREE of the guard's expression node, whose arguments are read as
    names; atom_of is the atom of a leaf's source, which reads them so."""
    node = _Membership().visit(_Pairwise().visit(node))
    return _tree(node, names, {name: _strings(node, name) for name in names}, atom_of)


class _Pairwise(ast.NodeTransformer):
    """Rewrites a chained comparison a < b < c as a < b and b < c, which it
    equals in the pure subset."""

    def visit_Compare(self, node: ast.Compare) -> ast.expr:
        self.generic_visit(node)
        if len(node.ops) == 1:
            return node
        operands = [node.left, *node.comparators]
        return ast.BoolOp(op=ast.And(), values=[ast.Compare(left=operands[k], ops=[op], comparators=[operands[k + 1]])
                                                for k, op in enumerate(node.ops)])


class _Membership(ast.NodeTransformer):
    """Rewrites x in (c, d), a tuple or a set of literals, as x == c or
    x == d, and x not in it as not that."""

    def visit_Compare(self, node: ast.Compare) -> ast.expr:
        self.generic_visit(node)
        op, right = node.ops[0], node.comparators[0]
        if not (len(node.ops) == 1 and isinstance(op, (ast.In, ast.NotIn)) and isinstance(right, (ast.Tuple, ast.Set))
                and all(_is_literal(e) for e in right.elts)):
            return node
        either = ast.BoolOp(op=ast.Or(), values=[ast.Compare(left=node.left, ops=[ast.Eq()], comparators=[e]) for e in right.elts])
        return either if isinstance(op, ast.In) else ast.UnaryOp(op=ast.Not(), operand=either)


def _tree(node: ast.expr, names: list[str], strings: dict[str, list[str]], atom_of: Callable[[str], dict]) -> dict:
    if isinstance(node, ast.BoolOp):
        return {"or" if isinstance(node.op, ast.Or) else "and": [_tree(v, names, strings, atom_of) for v in node.values]}
    if isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.Not):
        return {"not": _tree(node.operand, names, strings, atom_of)}
    return {"leaf": {"atom": atom_of(ast.unparse(node)), "points": _points(node, names, strings)}}


def _points(node: ast.expr, names: list[str], strings: dict[str, list[str]]) -> list[dict] | None:
    """The points of the leaf node, None when the glue cannot tell them.
    strings are, per argument, the strings the atom compares it with, the
    only values of an enumeration the glue knows."""
    for i, name in enumerate(names):
        found = _values(node, name, strings[name])
        if found is not None:
            return [{"on": _valuation(len(names), i, on), "off": _valuation(len(names), i, off)} for on, off in found]
    return None


def _values(node: ast.expr, name: str, strings: list[str]) -> list[tuple] | None:
    """The pairs of values of name on and off the boundary of node, None
    when node is no condition of name the glue can tell."""
    if _is_name(node, name):
        return [(True, False)]
    compared = _comparison(node, name)
    if compared is None:
        return None
    op, c = compared
    if type(op) in _OFF and _is_int(c):
        return [(c, c + _OFF[type(op)])]
    if isinstance(op, (ast.Eq, ast.NotEq)) and isinstance(c, bool):
        return [(c, not c)]
    if isinstance(op, (ast.Eq, ast.NotEq)) and isinstance(c, str):
        return [(c, s) for s in strings if s != c] or None
    return None


def _valuation(size: int, i: int, value) -> list:
    """The valuation of size arguments giving argument i value, the others
    null, constrained by no leaf."""
    return [value if j == i else None for j in range(size)]


def _comparison(node: ast.expr, name: str) -> tuple[ast.cmpop, object] | None:
    """The operator and the literal of node comparing name with a literal,
    name on the left, or None when node is no such comparison."""
    if not (isinstance(node, ast.Compare) and len(node.ops) == 1):
        return None
    op, left, right = node.ops[0], node.left, node.comparators[0]
    if _is_name(right, name) and _is_literal(left):
        left, right, op = right, left, _FLIPPED.get(type(op), type(op))()
    if not (_is_name(left, name) and _is_literal(right)):
        return None
    return op, ast.literal_eval(right)


def _is_literal(node: ast.expr) -> bool:
    """Whether node is a literal: a constant, or the negation of an integer."""
    return isinstance(node, ast.Constant) or (isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.USub)
                                              and isinstance(node.operand, ast.Constant) and _is_int(node.operand.value))


def _strings(node: ast.expr, name: str) -> list[str]:
    """The strings node compares name with by == or !=, in the order it
    writes them; none when node rebinds name, in a comprehension or a
    lambda, where a string compared with name may be compared with another
    value."""
    if name not in free_names(node) and any(_is_name(n, name) for n in ast.walk(node)):
        return []
    found = []
    for n in ast.walk(node):
        compared = _comparison(n, name)
        if compared is not None and isinstance(compared[0], (ast.Eq, ast.NotEq)) and isinstance(compared[1], str) \
                and compared[1] not in found:
            found.append(compared[1])
    return found


def _is_name(node: ast.expr, name: str) -> bool:
    return isinstance(node, ast.Name) and node.id == name


def _is_int(c) -> bool:
    return isinstance(c, int) and not isinstance(c, bool)


# The comparison an operator is with its operands swapped.
_FLIPPED = {ast.Lt: ast.Gt, ast.Gt: ast.Lt, ast.LtE: ast.GtE, ast.GtE: ast.LtE}

# Per operator comparing an argument with an integer c, the step from c, on
# the boundary, to the integer just off it, on the other side.
_OFF = {ast.Eq: 1, ast.NotEq: 1, ast.Lt: -1, ast.LtE: 1, ast.Gt: 1, ast.GtE: -1}
