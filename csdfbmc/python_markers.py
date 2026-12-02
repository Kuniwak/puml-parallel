"""The markers of the Python glue, version 1 (docs/NO_BUILTIN_SYNTAX.md): each
construct is spelled as a call of the marker package, csdfbuiltin.NAME(...),
its arguments in the order of the construct.

| Construct | Spelling |
|---|---|
| eq, ne, in, notin | csdfbuiltin.eq(T, T), .ne, .in_, .notin |
| at | csdfbuiltin.at(T, "STATE", ...) |
| update | csdfbuiltin.update(T after, T before, T key, T value) |
| frame | csdfbuiltin.frame(T after, T before, T key, ...) |
| empty | csdfbuiltin.empty(T) |
| exists | csdfbuiltin.exists("TYPE", $bound, FORM) |
| apply | csdfbuiltin.apply("FUNCTION", ($in, ...), ($out, ...), ($unchanged, ...), (($to, $from), ...)) |
| inputs | csdfbuiltin.inputs("FUNCTION", ($in, ...), ($field, ...)) |
| promote_inputs, promote, create | csdfbuiltin.promote(FORM, T map, T key), ... |
| remove | csdfbuiltin.remove(T map, T key) |
| join | csdfbuiltin.join(FORM, FORM) |
| hide | csdfbuiltin.hide(FORM, $field) |

A conjunction of markers and other atoms is joined by and. A TERM T is a
hole, a literal (an integer, a string in double quotes, True or False, a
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

from csdfbmc.values import FrozenMap

# The version of the spellings render writes, and those lift reads.
MARKERS = "1"
READS = ("1",)

# The marker package, the one name a marker calls through.
PACKAGE = "csdfbuiltin"

# The name an atom's argument i is read as; an atom's own text may not use it.
HOLE = "_csdf_hole_"

# The construct of each spelling, and the spelling of each construct.
_CONSTRUCTS = {"eq": "eq", "ne": "ne", "in_": "in", "notin": "notin", "at": "at", "update": "update", "frame": "frame",
               "empty": "empty", "exists": "exists", "apply": "apply", "inputs": "inputs", "promote_inputs": "promote_inputs",
               "promote": "promote", "create": "create", "remove": "remove", "join": "join", "hide": "hide"}
_SPELLINGS = {c: s for s, c in _CONSTRUCTS.items()}

_COMPARISONS = ("eq", "ne", "in", "notin")
_MAP_FORMS = ("promote_inputs", "promote", "create")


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


def lift(source: str, primed: list[bool]) -> dict | None:
    """The FORM source spells: a marker, or a conjunction of markers and
    other atoms; None for any other source, an opaque atom."""
    try:
        body = ast.parse(source, mode="eval").body
    except SyntaxError:
        return None
    if not (_is_marker(body) or isinstance(body, ast.BoolOp) and isinstance(body.op, ast.And) and _holds_marker(body)):
        return None
    try:
        return _Lifter(source, primed).form(body)
    except _NotAMarker:
        return None


def _is_marker(node: ast.AST) -> bool:
    return (isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute)
            and isinstance(node.func.value, ast.Name) and node.func.value.id == PACKAGE)


def _holds_marker(node: ast.BoolOp) -> bool:
    return any(_is_marker(v) or isinstance(v, ast.BoolOp) and isinstance(v.op, ast.And) and _holds_marker(v) for v in node.values)


_NO_VALUE = object()


class _Lifter:
    def __init__(self, source: str, primed: list[bool]):
        self.source = source
        self.primed = list(primed)

    def form(self, node: ast.AST) -> dict:
        if _is_marker(node):
            return self.construct(node)
        if isinstance(node, ast.BoolOp) and isinstance(node.op, ast.And):
            return {"and": [self.form(v) for v in node.values]}
        return {"atom": self.atom(node)}

    def atom(self, node: ast.AST) -> dict:
        text, holes = split(ast.get_source_segment(self.source, node))
        return {"text": text, "holes": holes, "primed": self.primed}

    def term(self, node: ast.AST) -> dict:
        hole = _hole(node)
        if hole is not None:
            return {"arg": hole}
        value = _value(node)
        if value is not _NO_VALUE:
            return {"value": value}
        return {"term": self.atom(node)}

    def construct(self, call: ast.Call) -> dict:
        name = _CONSTRUCTS.get(call.func.attr)
        args = call.args
        if name is None or call.keywords or any(isinstance(a, ast.Starred) for a in args):
            raise _NotAMarker()

        def arity(ok: bool) -> None:
            if not ok:
                raise _NotAMarker()
        if name in _COMPARISONS:
            arity(len(args) == 2)
            return {name: [self.term(a) for a in args]}
        if name == "at":
            arity(len(args) >= 2)
            return {"at": [self.term(args[0]), *(_string(a) for a in args[1:])]}
        if name == "update":
            arity(len(args) == 4)
            return {"update": [self.term(a) for a in args]}
        if name == "frame":
            arity(len(args) >= 2)
            return {"frame": [self.term(a) for a in args]}
        if name == "empty":
            arity(len(args) == 1)
            return {"empty": [self.term(args[0])]}
        if name == "exists":
            arity(len(args) == 3)
            return {"exists": {"type": _string(args[0]), "bound": _a_hole(args[1]), "body": self.form(args[2])}}
        if name == "apply":
            arity(len(args) == 5)
            return {"apply": {"function": _string(args[0]), "in": _holes(args[1]), "out": _holes(args[2]),
                              "unchanged": _holes(args[3]), "copies": _pairs(args[4])}}
        if name == "inputs":
            arity(len(args) == 3)
            return {"inputs": {"function": _string(args[0]), "in": _holes(args[1]), "fields": _holes(args[2])}}
        if name in _MAP_FORMS:
            arity(len(args) == 3)
            return {name: {"body": self.form(args[0]), "map": self.term(args[1]), "key": self.term(args[2])}}
        if name == "remove":
            arity(len(args) == 2)
            return {"remove": {"map": self.term(args[0]), "key": self.term(args[1])}}
        if name == "join":
            arity(len(args) == 2)
            return {"join": [self.form(a) for a in args]}
        arity(len(args) == 2)
        return {"hide": {"body": self.form(args[0]), "field": _a_hole(args[1])}}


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
    spelling = _SPELLINGS.get(name)
    if spelling is None:
        raise ValueError(f"no construct {name!r}; the constructs are {', '.join(_SPELLINGS)}")
    return f"{PACKAGE}.{spelling}({', '.join(_arguments(name, form[name]))})"


def _arguments(name: str, args) -> list[str]:
    if name in _COMPARISONS or name in ("update", "frame", "empty"):
        return [_term(t) for t in _list(args)]
    if name == "at":
        args = _list(args)
        return [_term(args[0]), *(_quoted(s) for s in args[1:])]
    if name == "exists":
        return [_quoted(args["type"]), _hole_name(args["bound"]), render(args["body"])]
    if name == "apply":
        return [_quoted(args["function"]), _tuple(map(_hole_name, args["in"])), _tuple(map(_hole_name, args["out"])),
                _tuple(map(_hole_name, args["unchanged"])), _tuple(_tuple(map(_hole_name, p)) for p in args["copies"])]
    if name == "inputs":
        return [_quoted(args["function"]), _tuple(map(_hole_name, args["in"])), _tuple(map(_hole_name, args["fields"]))]
    if name in _MAP_FORMS:
        return [render(args["body"]), _term(args["map"]), _term(args["key"])]
    if name == "remove":
        return [_term(args["map"]), _term(args["key"])]
    if name == "join":
        return [render(f) for f in _list(args)]
    return [render(args["body"]), _hole_name(args["field"])]


def _operand(form: dict) -> str:
    """form as an operand of and: in parentheses when it binds more loosely."""
    source = render(form)
    if "and" in form or "atom" in form and _loose(source):
        return f"({source})"
    return source


def _loose(source: str) -> bool:
    """Whether source binds more loosely than and, or is no one expression."""
    try:
        body = ast.parse(source, mode="eval").body
    except SyntaxError:
        return True
    return isinstance(body, (ast.BoolOp, ast.IfExp, ast.Lambda, ast.NamedExpr))


def _term(term: dict) -> str:
    kind = _only_key(term)
    if kind == "arg":
        return _hole_name(term["arg"])
    if kind == "value":
        return _literal(term["value"])
    if kind == "term":
        source = _text(term["term"])
        try:
            call = ast.parse(f"f({source})", mode="eval").body
            alone = len(call.args) == 1 and not call.keywords
        except SyntaxError:
            alone = False
        return source if alone else f"({source})"
    raise ValueError(f"a term is an arg, a value or a term, not {term!r}")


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
