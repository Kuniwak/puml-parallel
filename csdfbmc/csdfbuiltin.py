"""The marker package of the Python glue (docs/NO_BUILTIN_SYNTAX.md,
Markers): the functions the markers call, so that an atom holding a marker
is Python the glue evaluates. An atom reads this module as csdfbuiltin.

The tools evaluate every lifted construct themselves; these functions are
what an atom means where the glue evaluates it. A construct the glue can
evaluate means what the builtin of its name means (docs/CLAUSE_DESIGN.md);
one only the tools can evaluate, which ranges over a type or rewrites a
clause, raises.
"""
from __future__ import annotations

from csdfbmc.formula import builtin
from csdfbmc.model import Builtin
from csdfbmc.values import at as _at


def _means(op: str, *args) -> bool:
    return builtin(Builtin(op, ()), list(args))


def eq(a, b) -> bool:
    return _means("eq", a, b)


def ne(a, b) -> bool:
    return _means("ne", a, b)


def in_(key, of) -> bool:
    return key in of


def notin(key, of) -> bool:
    return key not in of


def at(r, *views) -> bool:
    return _at(r, *views)


def update(after, before, key, value) -> bool:
    return _means("update", after, before, key, value)


def frame(after, before, *keys) -> bool:
    return _means("frame", after, before, *keys)


def empty(m) -> bool:
    return _means("empty", m)


def index(m, key):
    """The entry of the map m at key."""
    return m[key]


def field(r, name: str):
    """The field name of the record or instance r, a map of its fields as a
    glue sees it."""
    return r[name]


def _by_the_tools(name: str):
    def raising(*args):
        raise ValueError(f"csdfbuiltin.{name} is evaluated by the tools, not by the glue")
    raising.__name__ = name
    return raising


exists = _by_the_tools("exists")
apply = _by_the_tools("apply")
inputs = _by_the_tools("inputs")
promote_inputs = _by_the_tools("promote_inputs")
join = _by_the_tools("join")
hide = _by_the_tools("hide")
promote = _by_the_tools("promote")
create = _by_the_tools("create")
remove = _by_the_tools("remove")
let = _by_the_tools("let")
any_value = _by_the_tools("any_value")
