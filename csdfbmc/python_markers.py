"""The markers of the Python glue, version 2 (docs/NO_BUILTIN_SYNTAX.md): each
construct is spelled as a call of the marker package, csdfbuiltin.NAME(...),
its arguments in the order of the construct.

| Construct | Spelling |
|---|---|
| eq, ne, in, notin | csdfbuiltin.eq(T, T), .ne, .in_, .notin |
| at | csdfbuiltin.at(T, "STATE", ...) |
| update | csdfbuiltin.update(T after, T before, T key, T value) |
| frame | csdfbuiltin.frame(T after, T before, T key, ...) |
| empty | csdfbuiltin.empty(T) |
| exists | csdfbuiltin.exists("TYPE", ?bound, FORM) |
| inputs | csdfbuiltin.inputs("FUNCTION", ($in, ...), ($field, ...)) |
| promote_inputs | csdfbuiltin.promote_inputs(FORM, T map, T key) |
| promote, create | csdfbuiltin.promote(T map, T key, source, target[, FORM]), .create(T map, T key, target[, FORM]) |
| remove | csdfbuiltin.remove(T map, T key, source) |
| join | csdfbuiltin.join(FORM, FORM) |
| hide | csdfbuiltin.hide(FORM, $field) |
| index (a TERM) | csdfbuiltin.index(T map, T key) |
| field (a TERM) | csdfbuiltin.field(T, "NAME") |
| let | csdfbuiltin.let(FORM, $hole, T, ...) |

The bound name of an exists is a bound hole ?name, which the tools cut
and the glue reads as any hole; version 1, which only csdflint -rewrite
lifts, spells it as a hole $name, and spells the rest alike.

A conjunction of markers and other atoms is joined by and; lift reads a
top-level and as a conjunction whether or not it holds a marker. A TERM T is a
hole, an index or a field, a literal (an integer, a string in double quotes, True or False, a
tuple or a dict of literals) or any other expression; a FORM is a marker, a
conjunction, or any other expression, an atom. A tuple of one is written
(x,), and the parts are separated by ", ", as render writes them.

The sources here are atoms with each hole a name, HOLE followed by the
index of the argument it reads (csdfbmc.python_glue).
"""
from __future__ import annotations

import ast
import json
import re
from collections.abc import Mapping

from csdfbmc.construct_table import (ARG_FORM, ARG_HOLE, ARG_HOLES, ARG_PAIRS, ARG_STRING, ARG_TERM, CONSTRUCTS,
                                     Construct, arguments_of, bindings_at, shapes as _table_shapes)
from csdfbmc.values import FrozenMap

# The version of the spellings render writes, and those lift reads.
MARKERS = "2"
READS = ("1", "2")

# The language whose spellings of the table these are.
LANGUAGE = "python"

# The marker package, the one name a marker calls through.
PACKAGE = "csdfbuiltin"

# The name an atom's argument i is read as; an atom's own text may not use it.
HOLE = "_csdf_hole_"

def spelling(c: Construct) -> str:
    """The function of the marker package spelling c."""
    return c.spellings[LANGUAGE]


_BY_SPELLING = {spelling(c): c for c in CONSTRUCTS.values()}


class _NotAMarker(Exception):
    """A call of the marker package that is no marker: of no construct, or
    with arguments not of its construct's shape."""


def binds_package(tree: ast.AST) -> bool:
    """Whether tree binds the marker package's name to anything: a
    comprehension's or a lambda's variable, or an assignment expression."""
    for node in ast.walk(tree):
        if isinstance(node, ast.Name) and node.id == PACKAGE and not isinstance(node.ctx, ast.Load):
            return True
        if isinstance(node, ast.arg) and node.arg == PACKAGE:
            return True
    return False


# -- lift ---------------------------------------------------------------------


class MarkerError(ValueError):
    """A call of the marker package whose arguments are not of the shape of
    the construct it spells, or of no construct."""


def signature(c: Construct) -> str:
    """The shape of a marker of c, as an error names it."""
    words = [s.upper() for s in c.shapes]
    if c.optional:
        words = words[:-c.optional] + [f"{w}?" for w in words[-c.optional:]]
    if c.rest is not None:
        words.append(f"{c.rest.upper()}..." + (f" (at least {c.least})" if c.least else ""))
    return f"{PACKAGE}.{spelling(c)}({', '.join(words)})"


def _shapes(c: Construct, n: int) -> tuple[str, ...] | None:
    """The shapes of n arguments of a call of c, its bindings a hole and a
    TERM for each; None when c takes no n arguments."""
    fixed = bindings_at(c)
    if fixed is None:
        return _table_shapes(c, n)
    if n - fixed < 2 or (n - fixed) % 2:
        return None
    return c.shapes[:fixed] + (ARG_HOLE, ARG_TERM) * ((n - fixed) // 2)


def lift(source: str, primed: list[bool]) -> dict | None:
    """The FORM source spells: a marker, or a conjunction of markers and
    other atoms, holding a marker or not; None for any other source, an
    opaque atom. A call of the
    marker package anywhere in source whose arguments are not of the shape
    of its construct raises MarkerError: the package is reserved for
    markers (docs/NO_BUILTIN_SYNTAX.md, Soundness)."""
    try:
        body = ast.parse(source, mode="eval").body
    except SyntaxError:
        return None
    _check_calls(source, body)
    if not (_is_marker(body) or isinstance(body, ast.BoolOp) and isinstance(body.op, ast.And)):
        return None
    try:
        return _Lifter(source, primed).form(body)
    except _NotAMarker:
        return None


def _check_calls(source: str, tree: ast.AST) -> None:
    """Raise MarkerError for the first call of the marker package in tree,
    of the atom source, whose arguments are not of its construct's shape."""
    read = {ARG_STRING: _string, ARG_HOLE: _a_hole, ARG_HOLES: _holes, ARG_PAIRS: _pairs}
    for node in ast.walk(tree):
        if not _is_marker(node):
            continue
        c = _BY_SPELLING.get(node.func.attr)
        want = "a construct of the marker package" if c is None else signature(c)
        try:
            if c is None or node.keywords or any(isinstance(a, ast.Starred) for a in node.args):
                raise _NotAMarker()
            shapes = _shapes(c, len(node.args))
            if shapes is None:
                raise _NotAMarker()
            for s, a in zip(shapes, node.args):
                if s in read:
                    read[s](a)
            fixed = bindings_at(c)
            if fixed is not None:
                holes = [_hole(a) for a in node.args[fixed::2]]
                if len(set(holes)) != len(holes):
                    want = f"{signature(c)}, each hole bound once"
                    raise _NotAMarker()
        except _NotAMarker:
            raise MarkerError(f"the atom {source!r} calls {ast.get_source_segment(source, node)}, "
                              f"which is no marker of the Python glue: want {want}") from None


def _is_marker(node: ast.AST) -> bool:
    return (isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute)
            and isinstance(node.func.value, ast.Name) and node.func.value.id == PACKAGE)


_NO_VALUE = object()


class _Lifter:
    def __init__(self, source: str, primed: list[bool]):
        self.source = source
        self.primed = list(primed)

    def form(self, node: ast.AST) -> dict:
        if _is_marker(node):
            c = _BY_SPELLING.get(node.func.attr)
            if c is not None and c.term:
                raise MarkerError(f"the atom {self.source!r} calls {ast.get_source_segment(self.source, node)}, "
                                  f"which is no marker of the Python glue: want {signature(c)}, a TERM, where a TERM stands")
            return self.construct(node)
        if isinstance(node, ast.BoolOp) and isinstance(node.op, ast.And):
            return {"and": [self.operand(v) for v in node.values]}
        return {"atom": self.atom(node)}

    def operand(self, node: ast.AST) -> dict:
        """The form of the operand node of a conjunction: one binding more
        loosely keeps the parentheses it is written in, without which it
        would not stand as a conjunct."""
        if isinstance(node, _LOOSE) or isinstance(node, ast.BoolOp) and isinstance(node.op, ast.Or):
            text, holes = split("(" + ast.get_source_segment(self.source, node) + ")")
            return {"atom": {"text": text, "holes": holes, "primed": self.primed}}
        return self.form(node)

    def atom(self, node: ast.AST) -> dict:
        text, holes = split(ast.get_source_segment(self.source, node))
        return {"text": text, "holes": holes, "primed": self.primed}

    def term(self, node: ast.AST) -> dict:
        hole = _hole(node)
        if hole is not None:
            return {"arg": hole}
        if _is_marker(node) and getattr(_BY_SPELLING.get(node.func.attr), "term", False):
            return self.construct(node)
        value = _value(node)
        if value is not _NO_VALUE:
            return {"value": value}
        return {"term": self.atom(node)}

    def construct(self, call: ast.Call) -> dict:
        c = _BY_SPELLING.get(call.func.attr)
        if c is None or call.keywords or any(isinstance(a, ast.Starred) for a in call.args):
            raise _NotAMarker()
        shapes = _shapes(c, len(call.args))
        if shapes is None:
            raise _NotAMarker()
        read = {ARG_TERM: self.term, ARG_STRING: _string, ARG_HOLE: _a_hole, ARG_HOLES: _holes, ARG_PAIRS: _pairs,
                ARG_FORM: self.form}
        args = [read[s](a) for s, a in zip(shapes, call.args)]
        fixed = bindings_at(c)
        if fixed is not None:
            pairs = zip(args[fixed::2], args[fixed + 1::2])
            args = args[:fixed] + [[{"hole": h, "primed": h < len(self.primed) and self.primed[h], "term": t}
                                    for h, t in pairs]]
        return {c.name: args if c.fields is None else dict(zip(c.fields, args))}


def _hole(node: ast.AST) -> int | None:
    if isinstance(node, ast.Name) and node.id.startswith(HOLE) and node.id[len(HOLE):].isdigit():
        return int(node.id[len(HOLE):])
    return None


def _a_hole(node: ast.AST) -> int:
    hole = _hole(node)
    if hole is None:
        raise _NotAMarker()
    return hole


def _holes(node: ast.AST) -> list[int]:
    if not isinstance(node, ast.Tuple):
        raise _NotAMarker()
    return [_a_hole(e) for e in node.elts]


def _pairs(node: ast.AST) -> list[list[int]]:
    if not isinstance(node, ast.Tuple) or not all(isinstance(e, ast.Tuple) and len(e.elts) == 2 for e in node.elts):
        raise _NotAMarker()
    return [_holes(e) for e in node.elts]


def _string(node: ast.AST) -> str:
    if not (isinstance(node, ast.Constant) and isinstance(node.value, str)):
        raise _NotAMarker()
    return node.value


def _value(node: ast.AST):
    """The literal node is, as render writes one, or _NO_VALUE."""
    if isinstance(node, ast.Constant) and type(node.value) in (bool, int, float, str):
        return node.value
    if (isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.USub) and isinstance(node.operand, ast.Constant)
            and type(node.operand.value) in (int, float)):
        return -node.operand.value
    if isinstance(node, ast.Tuple):
        items = [_value(e) for e in node.elts]
        return _NO_VALUE if _NO_VALUE in items else tuple(items)
    if isinstance(node, ast.Dict) and None not in node.keys:
        keys, values = [_value(k) for k in node.keys], [_value(v) for v in node.values]
        if _NO_VALUE in keys or _NO_VALUE in values:
            return _NO_VALUE
        return FrozenMap(zip(keys, values))
    return _NO_VALUE


def split(source: str) -> tuple[list[str], list[int]]:
    """The text of source without its holes, and the argument each reads."""
    pieces = re.split(rf"{HOLE}(\d+)", source)
    return pieces[0::2], [int(h) for h in pieces[1::2]]


# -- render -------------------------------------------------------------------


def render(form: dict) -> str:
    """The source spelling form, each hole as a name (HOLE)."""
    name = _only_key(form)
    if name == "and":
        return " and ".join(_operand(f) for f in _list(form["and"]))
    if name == "atom":
        return _text(form["atom"])
    c = CONSTRUCTS.get(name)
    if c is not None and c.term:
        raise ValueError(f"the construct {name} is a TERM, which does not stand as a conjunct")
    if c is None:
        raise ValueError(f"no construct {name!r}; the constructs are {', '.join(n for n, c in CONSTRUCTS.items() if not c.term)}")
    return _call(c, form[name], form)


def _call(c: Construct, arguments, form: dict) -> str:
    """The marker of c over arguments, those of form."""
    name = c.name
    args = _list(arguments) if c.fields is None else arguments_of(c, arguments)
    fixed = bindings_at(c)
    if fixed is not None and len(args) == fixed + 1:
        args = args[:fixed] + [x for b in _list(args[fixed]) for x in (b["hole"], b["term"])]
    shapes = _shapes(c, len(args))
    if shapes is None:
        raise ValueError(f"the construct {name} takes no {len(args)} arguments: {form!r}")
    write = {ARG_TERM: _term, ARG_STRING: _quoted, ARG_HOLE: _hole_name, ARG_HOLES: lambda hs: _tuple(map(_hole_name, hs)),
             ARG_PAIRS: lambda ps: _tuple(_tuple(map(_hole_name, p)) for p in ps), ARG_FORM: render}
    return f"{PACKAGE}.{spelling(c)}({', '.join(write[s](a) for s, a in zip(shapes, args))})"


def _operand(form: dict) -> str:
    """form as an operand of and: in parentheses when it binds more loosely."""
    source = render(form)
    if "and" in form or "atom" in form and _loose(source):
        return f"({source})"
    return source


# The expressions binding more loosely than and, but a conjunction.
_LOOSE = (ast.IfExp, ast.Lambda, ast.NamedExpr)


def _loose(source: str) -> bool:
    """Whether source binds more loosely than and, or is no one expression."""
    try:
        body = ast.parse(source.strip(), mode="eval").body
    except SyntaxError:
        return True
    # One in parentheses is no longer loose: the node leaves them out.
    return isinstance(body, (ast.BoolOp, *_LOOSE)) and ast.get_source_segment(source.strip(), body) == source.strip()


def _term(term: dict) -> str:
    kind = _only_key(term)
    if kind == "arg":
        return _hole_name(term["arg"])
    if kind == "value":
        return _literal(term["value"])
    if kind in ("index", "field"):
        return _call(CONSTRUCTS[kind], term[kind], term)
    if kind == "term":
        source = _text(term["term"])
        try:
            call = ast.parse(f"f({source})", mode="eval").body
            alone = len(call.args) == 1 and not call.keywords
        except SyntaxError:
            alone = False
        return source if alone else f"({source})"
    raise ValueError(f"a term is an arg, a value, an index, a field or a term, not {term!r}")


def _literal(value) -> str:
    if isinstance(value, bool):
        return "True" if value else "False"
    if isinstance(value, (int, float)):
        return repr(value)
    if isinstance(value, str):
        return json.dumps(value, ensure_ascii=False)
    if isinstance(value, tuple):
        return _tuple(_literal(v) for v in value)
    if isinstance(value, Mapping):
        return "{" + ", ".join(f"{_literal(k)}: {_literal(v)}" for k, v in value.items()) + "}"
    raise ValueError(f"{value!r} has no literal in the markers: a literal is an integer, a float, a string, a truth value, "
                     f"or a tuple or a map of literals")


def _tuple(items) -> str:
    items = list(items)
    return f"({items[0]},)" if len(items) == 1 else f"({', '.join(items)})"


def _quoted(s) -> str:
    if not isinstance(s, str):
        raise ValueError(f"{s!r} is not a name, which a marker writes as a string")
    return json.dumps(s, ensure_ascii=False)


def _hole_name(i) -> str:
    if type(i) is not int or i < 0:
        raise ValueError(f"{i!r} is not the index of an argument")
    return f"{HOLE}{i}"


def _text(atom: dict) -> str:
    text, holes = atom["text"], atom["holes"]
    return text[0] + "".join(_hole_name(h) + t for h, t in zip(holes, text[1:]))


def _only_key(form) -> str:
    if not isinstance(form, dict) or len(form) != 1:
        raise ValueError(f"a form or a term is an object of one key, not {form!r}")
    return next(iter(form))


def _list(args) -> list:
    if not isinstance(args, list):
        raise ValueError(f"the arguments of a construct are a list, not {args!r}")
    return args
