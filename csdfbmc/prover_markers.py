"""The markers of the proof glues, version 2 (docs/NO_BUILTIN_SYNTAX.md,
Proof glues): each construct is spelled as an application of the
skeleton's constant the construct table names for the prover
(csdfbmc/constructs/constructs.json, "spellings"), csdf_eq, csdf_at, ...,
its arguments in the order of the construct, separated by spaces:

| Shape | Isabelle | Lean |
|---|---|---|
| TERM | $x, (ValInt 0), (csdf_index $m $k), (TEXT) | $x, (Val.ValInt 0), (csdf_index $m $k), (TEXT) |
| name (STATE, TYPE, FUNCTION) | ''Busy'' | "Busy" |
| hole | $x | $x |
| holes, pairs | [$a, $b], [($a, $b)] | [$a, $b], [($a, $b)] |
| bindings | [($x, TERM), ($x', TERM)] | [($x, TERM), ($x', TERM)] |
| FORM | (MARKER), (ATOM), (A \\<and> B) | (MARKER), (ATOM), (A ∧ B) |
| the rest | a list, [''Busy'', ''Done''] | a list, ["Busy", "Done"] |

The bound name of an exists is a bound hole ?name, which the tools cut
and the glue reads as any hole; version 1, which only csdflint -rewrite
lifts, spells it as a hole $name, and spells the rest alike.

For example in Isabelle

    csdf_at $m [''Busy'', ''Done'']
    csdf_hide (csdf_eq $n' (ValInt 0) \\<and> ($n > 0)) $n

A literal is written by the skeleton's val constructors as the obligations
spell it (csdf/obligationir/isabelle, csdf/obligationir/lean): an integer,
a float of its canonical parts, a string, a truth value, an array or an
object of literals; NaN and the infinities have none.

A string has one spelling. In Isabelle it is ''TEXT'' when TEXT is
printable ASCII holding no quote or backslash, and otherwise only the list
of its UTF-8 bytes, [CHR 0xE9, ...] (two upper-case hexadecimal digits);
''鍵'' and [CHR 0x41] are errors. In Lean it is "TEXT" escaping only \\" ,
\\\\ and a control character as \\xhh (two lower-case digits); any other
escape is an error.

A conjunction has one spelling too: the prover's conjunction (\\<and>, ∧)
between its conjuncts, each atom and conjunction of them in parentheses, at
the top of an atom and within a FORM argument alike. A conjunction at the
top of an atom lifts to its conjuncts whether or not it holds a marker,
unless a looser connective or a binder stands at the top too.

Every application of a csdf_ constant, wherever it stands (under another
connective, as an argument), has to be of a construct and of its exact
shape, or lift is an error. Where it stands decides only whether it is
lifted: an atom is a marker when it is one application, and text holding
none, or holding them only under another connective or as arguments, is
an opaque atom.
"""
from __future__ import annotations

import math
import re
from collections.abc import Mapping
from dataclasses import dataclass

from csdfbmc.construct_table import (ARG_BINDINGS, ARG_FORM, ARG_HOLE, ARG_HOLES, ARG_PAIRS, ARG_STRING, ARG_TERM,
                                     CONSTRUCTS, Construct)
from csdfbmc.protocol import atom_of
from csdfbmc.values import FrozenMap

# The version of the spellings render writes, and those lift reads.
MARKERS = "2"
READS = ("1", "2")

PROVERS = ("isabelle", "lean")

# The prefix reserved for the skeleton's constants.
PREFIX = "csdf_"


class MarkerError(ValueError):
    """A csdf_ constant of no construct, or applied to arguments not of the
    shape of its construct."""


@dataclass(frozen=True)
class _Syntax:
    conjunction: str
    looser: frozenset
    val: str
    true: str
    false: str


_SYNTAX = {
    "isabelle": _Syntax("\\<and>", frozenset({"\\<or>", "\\<longrightarrow>", "\\<longleftrightarrow>", "\\<Longrightarrow>",
                                              "\\<forall>", "\\<exists>", "\\<lambda>", "\\<equiv>", "|", "-->", "<->",
                                              "&", "if", "let", "case", "ALL", "EX"}),
                        "", "True", "False"),
    "lean": _Syntax("∧", frozenset({"∨", "→", "↔", "∀", "∃", "λ", "fun", "||", "&&", "->", "<->", "if", "let", "match"}),
                    "Val.", "true", "false"),
}

_OPERATOR = set("-<>|&=~:+*/!^%")


@dataclass(frozen=True)
class _Token:
    kind: str  # hole, string, id, num, punct, op
    value: object
    start: int
    end: int


class Markers:
    """The markers of the proof glue of prover."""

    def __init__(self, prover: str):
        if prover not in PROVERS:
            raise ValueError(f"no proof glue of {prover!r}; the provers are {', '.join(PROVERS)}")
        self.prover = prover
        self.s = _SYNTAX[prover]
        self.by_spelling = {c.spellings[prover]: c for c in CONSTRUCTS.values()}

    # -- render ---------------------------------------------------------------

    def render(self, form: dict, primed: list[bool]) -> dict:
        """The atom spelling form, its arguments primed as primed says."""
        return atom_of(*_unflatten(self._top(form)), primed)

    def _top(self, form: dict) -> list:
        name = _only_key(form)
        if name == "and":
            return self._conjunction(form["and"])
        if name == "atom":
            return _flatten(form["atom"])
        if name in CONSTRUCTS and CONSTRUCTS[name].term:
            raise ValueError(f"the construct {name} is a TERM, which does not stand as a conjunct")
        return self._construct(name, form[name])

    def _conjunction(self, forms) -> list:
        out: list = []
        for i, f in enumerate(_list(forms)):
            if i:
                out += list(f" {self.s.conjunction} ")
            name = _only_key(f)
            out += self._top(f) if name not in ("and", "atom") else ["("] + self._top(f) + [")"]
        return out

    def _construct(self, name: str, args) -> list:
        c = CONSTRUCTS.get(name)
        if c is None:
            raise ValueError(f"no construct {name!r}; the constructs are {', '.join(CONSTRUCTS)}")
        args = _list(args) if c.fields is None else [args[f] for f in c.fields]
        fixed, rest = args[:len(c.shapes)], args[len(c.shapes):]
        if len(fixed) < len(c.shapes) or (c.rest is None and rest) or (c.rest is not None and len(rest) < c.least):
            raise ValueError(f"the construct {name} takes no {len(args)} arguments")
        out = list(c.spellings[self.prover])
        for shape, a in zip(c.shapes, fixed):
            out += [" "] + self._arg(shape, a)
        if c.rest is not None:
            out += [" "] + self._seq_list([self._arg(c.rest, a) for a in rest])
        return out

    def _arg(self, shape: str, a) -> list:
        if shape == ARG_TERM:
            kind = _only_key(a)
            if kind == "arg":
                return [_index(a["arg"])]
            if kind == "value":
                return list("(" + self._literal(a["value"]) + ")")
            if kind in ("index", "field"):
                return ["("] + self._construct(kind, a[kind]) + [")"]
            if kind == "term":
                return ["("] + _flatten(a["term"]) + [")"]
            raise ValueError(f"a term is an arg, a value, an index, a field or a term, not {a!r}")
        if shape == ARG_STRING:
            if not isinstance(a, str):
                raise ValueError(f"{a!r} is not a name, which a marker writes as a string")
            return list(self._string(a))
        if shape == ARG_HOLE:
            return [_index(a)]
        if shape == ARG_HOLES:
            return self._seq_list([[_index(h)] for h in _list(a)])
        if shape == ARG_PAIRS:
            return self._seq_list([["(", _index(p[0]), ",", " ", _index(p[1]), ")"] for p in _list(a)])
        if shape == ARG_BINDINGS:
            return self._seq_list([["(", _index(b["hole"]), ",", " "] + self._arg(ARG_TERM, b["term"]) + [")"]
                                   for b in _list(a)])
        if shape == ARG_FORM:
            return ["("] + self._top(a) + [")"]
        raise ValueError(f"no shape {shape!r}")

    @staticmethod
    def _seq_list(items: list[list]) -> list:
        out: list = ["["]
        for i, item in enumerate(items):
            if i:
                out += [",", " "]
            out += item
        return out + ["]"]

    def _literal(self, v) -> str:
        val = self.s.val
        if isinstance(v, bool):
            return f"{val}ValBool {self.s.true if v else self.s.false}"
        if isinstance(v, int):
            return f"{val}ValInt {_signed(v)}"
        if isinstance(v, float):
            neg, sig, exp = _float_parts(v)
            return f"{val}ValFloat {self.s.true if neg else self.s.false} {sig} {_signed(exp)}"
        if isinstance(v, str):
            return f"{val}ValString {self._string(v)}"
        if isinstance(v, (list, tuple)):
            return f"{val}ValArray [{', '.join(self._literal(x) for x in v)}]"
        if isinstance(v, Mapping) and all(isinstance(k, str) for k in v):
            entries = ", ".join(f"({self._string(k)}, {self._literal(v[k])})" for k in sorted(v))
            return f"{val}ValDict [{entries}]"
        raise ValueError(f"{v!r} has no literal in the markers: a literal is an integer, a float, a string, a truth "
                         f"value, or an array or an object of literals")

    def _string(self, s: str) -> str:
        if self.prover == "isabelle":
            if _isabelle_quotable(s):
                return f"''{s}''"
            return "[" + ", ".join(f"CHR 0x{b:02X}" for b in s.encode("utf-8")) + "]"
        out = ['"']
        for ch in s:
            if ch in '"\\':
                out.append("\\" + ch)
            elif _escaped(ch):
                out.append(f"\\x{ord(ch):02x}")
            else:
                out.append(ch)
        return "".join(out) + '"'

    # -- lift -----------------------------------------------------------------

    def lift(self, atom: dict) -> dict | None:
        """The FORM atom spells: a marker, or a conjunction of markers and
        other atoms; None for an opaque atom."""
        seq = _flatten(atom)
        primed = list(atom["primed"])
        joined = "".join(x for x in seq if isinstance(x, str))
        if PREFIX not in joined:
            return self._conjunction_of_atoms(seq, primed)
        try:
            tokens = self._scan(seq)
        except MarkerError as e:
            raise MarkerError(f"the atom {_shown(seq)!r} {e}") from None
        reserved = [t for t in tokens if t.kind == "id" and t.value.startswith(PREFIX)]
        if not reserved:
            return None
        for t in reserved:
            if t.value not in self.by_spelling:
                raise MarkerError(f"the atom {_shown(seq)!r} applies {t.value}, which is no constant of the "
                                  f"{self.prover} markers: the constants are {', '.join(sorted(self.by_spelling))}")
        try:
            _check_balanced(tokens)
            lifter = _Lifter(self, seq, tokens, primed)
            # Every application of a reserved constant has the shape of its
            # construct, wherever it stands; where it stands only decides
            # whether it is lifted.
            for k, t in enumerate(tokens):
                if t.kind == "id" and t.value.startswith(PREFIX):
                    lifter.construct(k, lifter.application_end(k))
            top = _top_level(tokens)
            if any(t.kind in ("id", "op") and t.value in self.s.looser for t in top):
                return None
            if self._conjoins(top):
                return lifter.expr(0, len(tokens))
            if not lifter.starts_marker(0) or lifter.application_end(0) != len(tokens):
                return None
            return lifter.construct(0, len(tokens))
        except MarkerError as e:
            raise MarkerError(f"the atom {_shown(seq)!r} {e}") from None

    def _conjoins(self, top: list[_Token]) -> bool:
        return any(t.kind == "op" and t.value == self.s.conjunction for t in top)

    def _conjunction_of_atoms(self, seq: list, primed: list[bool]) -> dict | None:
        """The conjunction of atoms seq, holding no marker, spells at its
        top; None when it is none or the markers cannot read it."""
        try:
            tokens = self._scan(seq)
            _check_balanced(tokens)
        except MarkerError:
            return None
        top = _top_level(tokens)
        if not self._conjoins(top) or any(t.kind in ("id", "op") and t.value in self.s.looser for t in top):
            return None
        try:
            return _Lifter(self, seq, tokens, primed).expr(0, len(tokens))
        except MarkerError:
            return None

    def _scan(self, seq: list) -> list[_Token]:
        tokens: list[_Token] = []
        i, n = 0, len(seq)
        while i < n:
            x = seq[i]
            if isinstance(x, int):
                tokens.append(_Token("hole", x, i, i + 1))
                i += 1
            elif x.isspace():
                i += 1
            elif x in "()[],":
                tokens.append(_Token("punct", x, i, i + 1))
                i += 1
            elif self.prover == "isabelle" and x == "'" and _at(seq, i + 1) == "'":
                j = i + 2
                while j < n and not (seq[j] == "'" and _at(seq, j + 1) == "'"):
                    if isinstance(seq[j], int):
                        raise MarkerError("holds a hole in a string")
                    j += 1
                if j >= n:
                    raise MarkerError("holds an unclosed string")
                text = "".join(seq[i + 2:j])
                if not _isabelle_quotable(text):
                    raise MarkerError(f"holds the string ''{text}'', which the markers write as the list of its "
                                      f"bytes, [CHR 0x.., ...]: only printable ASCII but quotes and backslashes "
                                      f"is written in quotes")
                tokens.append(_Token("string", text, i, j + 2))
                i = j + 2
            elif self.prover == "lean" and x == '"':
                j, chars = i + 1, []
                while j < n and seq[j] != '"':
                    if isinstance(seq[j], int):
                        raise MarkerError("holds a hole in a string")
                    if seq[j] == "\\":
                        esc = _at(seq, j + 1)
                        if esc in ('"', "\\"):
                            chars.append(esc)
                            j += 2
                            continue
                        hexa = "".join(x for x in seq[j + 2:j + 4] if isinstance(x, str))
                        if esc == "x" and re.fullmatch(r"[0-9a-f]{2}", hexa) and _escaped(chr(int(hexa, 16))):
                            chars.append(chr(int(hexa, 16)))
                            j += 4
                            continue
                        raise MarkerError("holds an escape the markers do not write: a string escapes only "
                                          "\\\", \\\\ and a control character as \\xhh")
                    if _escaped(seq[j]):
                        raise MarkerError("holds a control character unescaped in a string")
                    chars.append(seq[j])
                    j += 1
                if j >= n:
                    raise MarkerError("holds an unclosed string")
                tokens.append(_Token("string", "".join(chars), i, j + 1))
                i = j + 1
            elif x == "\\" and _at(seq, i + 1) == "<":
                j = i + 2
                while j < n and isinstance(seq[j], str) and seq[j] != ">":
                    j += 1
                tokens.append(_Token("op", "".join(seq[i:j + 1]), i, j + 1))
                i = j + 1
            elif x.isalpha() or x == "_":
                j = i + 1
                while j < n and isinstance(seq[j], str) and (seq[j].isalnum() or seq[j] in "_'."):
                    j += 1
                tokens.append(_Token("id", "".join(seq[i:j]), i, j))
                i = j
            elif x.isdigit():
                j = i + 1
                while j < n and isinstance(seq[j], str) and seq[j].isalnum():
                    j += 1
                tokens.append(_Token("num", "".join(seq[i:j]), i, j))
                i = j
            elif x in _OPERATOR:
                j = i + 1
                while j < n and isinstance(seq[j], str) and seq[j] in _OPERATOR:
                    j += 1
                tokens.append(_Token("op", "".join(seq[i:j]), i, j))
                i = j
            else:
                tokens.append(_Token("op", x, i, i + 1))
                i += 1
        return tokens


class _Lifter:
    def __init__(self, m: Markers, seq: list, tokens: list[_Token], primed: list[bool]):
        self.m, self.seq, self.t, self.primed = m, seq, tokens, primed

    def conjuncts(self, a: int, b: int) -> list[tuple[int, int]]:
        out, depth, start = [], 0, a
        for k in range(a, b):
            tok = self.t[k]
            if tok.kind == "punct" and tok.value in "([":
                depth += 1
            elif tok.kind == "punct" and tok.value in ")]":
                depth -= 1
            elif depth == 0 and tok.kind == "op" and tok.value == self.m.s.conjunction:
                out.append((start, k))
                start = k + 1
        out.append((start, b))
        if any(x == y for x, y in out):
            raise MarkerError("holds a conjunction of an empty operand")
        return out

    def starts_marker(self, a: int) -> bool:
        return self.t[a].kind == "id" and self.t[a].value.startswith(PREFIX)

    def application_end(self, k: int) -> int:
        """The end of the application of the constant at k: its arguments
        run to a closing bracket, a comma or an operator."""
        j = k + 1
        while j < len(self.t):
            tok = self.t[j]
            if tok.kind == "punct" and tok.value in "([":
                j = self.closing(j) + 1
            elif tok.kind in ("punct", "op"):
                return j
            else:
                j += 1
        return j

    def expr(self, a: int, b: int) -> dict:
        operands = self.conjuncts(a, b)
        if len(operands) == 1:
            return self.operand(a, b)
        return {"and": [self.operand(x, y) for x, y in operands]}

    def operand(self, a: int, b: int) -> dict:
        if self.starts_marker(a):
            c = self.m.by_spelling[self.t[a].value]
            if c.term:
                raise MarkerError(f"applies {self.t[a].value} where a conjunct stands: want {self.signature(c)}, a TERM, "
                                  f"where a TERM stands")
            return self.construct(a, b)
        if self.enclosed(a, b):
            inner = self.conjuncts(a + 1, b - 1)
            if any(self.starts_marker(x) for x, y in inner):
                return self.expr(a + 1, b - 1)
            return {"atom": self.atom(a + 1, b - 1)}
        return {"atom": self.atom(a, b)}

    def enclosed(self, a: int, b: int) -> bool:
        """Whether the parenthesis at a closes at b - 1."""
        if not (self.t[a].kind == "punct" and self.t[a].value == "(" and self.t[b - 1].value == ")"):
            return False
        return self.closing(a) == b - 1

    def closing(self, a: int) -> int:
        depth = 0
        for k in range(a, len(self.t)):
            tok = self.t[k]
            if tok.kind == "punct" and tok.value in "([":
                depth += 1
            elif tok.kind == "punct" and tok.value in ")]":
                depth -= 1
                if depth == 0:
                    return k
        raise MarkerError("holds an unclosed bracket")

    def atom(self, a: int, b: int) -> dict:
        text, holes = _unflatten(_strip(self.seq[self.t[a].start:self.t[b - 1].end]))
        return {"text": text, "holes": holes, "primed": self.primed}

    def groups(self, a: int, b: int) -> list[tuple[int, int]]:
        """The arguments from a to b: each one token or a bracketed group."""
        out, k = [], a
        while k < b:
            tok = self.t[k]
            if tok.kind == "punct" and tok.value in "([":
                end = self.closing(k) + 1
            elif tok.kind == "punct":
                raise MarkerError(f"holds {tok.value!r} where an argument is wanted")
            else:
                end = k + 1
            out.append((k, end))
            k = end
        return out

    def construct(self, a: int, b: int) -> dict:
        c = self.m.by_spelling[self.t[a].value]
        args = self.groups(a + 1, b)
        want = len(c.shapes) + (1 if c.rest is not None else 0)
        if len(args) != want:
            raise MarkerError(f"applies {self.t[a].value} to {len(args)} arguments, but it takes {want}: want "
                              f"{self.signature(c)}")
        try:
            values = [self.arg(s, x, y) for s, (x, y) in zip(c.shapes, args)]
            if c.rest is not None:
                x, y = args[-1]
                rest = [self.arg(c.rest, p, q) for p, q in self.items(x, y)]
                if len(rest) < c.least:
                    raise MarkerError("")
                values += rest
        except MarkerError:
            raise MarkerError(f"applies {self.t[a].value} to arguments of another shape: want {self.signature(c)}") from None
        if any(s == ARG_BINDINGS and len({b["hole"] for b in v}) != len(v) for s, v in zip(c.shapes, values)):
            raise MarkerError(f"applies {self.t[a].value} binding a hole twice: want {self.signature(c)}, each hole bound once")
        return {c.name: values if c.fields is None else dict(zip(c.fields, values))}

    def signature(self, c: Construct) -> str:
        words = [s.upper() for s in c.shapes]
        if c.rest is not None:
            words.append(f"[{c.rest.upper()}, ...]")
        return " ".join([c.spellings[self.m.prover]] + words)

    def items(self, a: int, b: int, opening: str = "[", closing: str = "]") -> list[tuple[int, int]]:
        """The items of the list from a to b, split at its top-level commas;
        a tuple's, given its brackets."""
        if not (self.t[a].value == opening and self.t[a].kind == "punct" and self.closing(a) == b - 1):
            raise MarkerError("")
        out, depth, start = [], 0, a + 1
        for k in range(a + 1, b - 1):
            tok = self.t[k]
            if tok.kind == "punct" and tok.value in "([":
                depth += 1
            elif tok.kind == "punct" and tok.value in ")]":
                depth -= 1
            elif depth == 0 and tok.kind == "punct" and tok.value == ",":
                out.append((start, k))
                start = k + 1
        if start < b - 1 or out:
            out.append((start, b - 1))
        if any(x == y for x, y in out):
            raise MarkerError("")
        return out

    def hole(self, a: int, b: int) -> int:
        if b - a != 1 or self.t[a].kind != "hole":
            raise MarkerError("")
        return self.t[a].value

    def arg(self, shape: str, a: int, b: int):
        if shape == ARG_TERM:
            if b - a == 1 and self.t[a].kind == "hole":
                return {"arg": self.t[a].value}
            if not self.enclosed(a, b):
                raise MarkerError("")
            if self.starts_marker(a + 1) and self.m.by_spelling[self.t[a + 1].value].term:
                return self.construct(a + 1, b - 1)
            value = _Values(self.m, self.t[a + 1:b - 1]).read()
            if value is not _NO_VALUE:
                return {"value": value}
            return {"term": self.atom(a + 1, b - 1)}
        if shape == ARG_STRING:
            s = self.string(a, b)
            if s is None:
                raise MarkerError("")
            return s
        if shape == ARG_HOLE:
            return self.hole(a, b)
        if shape == ARG_HOLES:
            return [self.hole(x, y) for x, y in self.items(a, b)]
        if shape == ARG_PAIRS:
            pairs = []
            for x, y in self.items(a, b):
                if not self.enclosed(x, y):
                    raise MarkerError("")
                inner = self.items_of_tuple(x, y)
                if len(inner) != 2:
                    raise MarkerError("")
                pairs.append([self.hole(p, q) for p, q in inner])
            return pairs
        if shape == ARG_BINDINGS:
            bindings = []
            for x, y in self.items(a, b):
                if not self.enclosed(x, y):
                    raise MarkerError("")
                inner = self.items(x, y, "(", ")")
                if len(inner) != 2:
                    raise MarkerError("")
                h = self.hole(*inner[0])
                bindings.append({"hole": h, "primed": h < len(self.primed) and self.primed[h],
                                 "term": self.arg(ARG_TERM, *inner[1])})
            if not bindings:
                raise MarkerError("")
            return bindings
        if shape == ARG_FORM:
            if not self.enclosed(a, b) or b - a == 2:
                raise MarkerError("")
            return self.expr(a + 1, b - 1)
        raise MarkerError("")

    def items_of_tuple(self, a: int, b: int) -> list[tuple[int, int]]:
        out, start = [], a + 1
        for k in range(a + 1, b - 1):
            if self.t[k].kind == "punct" and self.t[k].value == ",":
                out.append((start, k))
                start = k + 1
        out.append((start, b - 1))
        return out

    def string(self, a: int, b: int) -> str | None:
        return _Values(self.m, self.t[a:b]).whole_string()


_NO_VALUE = object()


class _Values:
    """A literal read from tokens, as Markers._literal writes it."""

    def __init__(self, m: Markers, tokens: list[_Token]):
        self.m, self.t, self.k = m, tokens, 0

    def read(self):
        try:
            v = self.value()
        except _NotValue:
            return _NO_VALUE
        return v if self.k == len(self.t) else _NO_VALUE

    def whole_string(self) -> str | None:
        try:
            s = self.string()
        except _NotValue:
            return None
        return s if self.k == len(self.t) else None

    def peek(self) -> _Token | None:
        return self.t[self.k] if self.k < len(self.t) else None

    def take(self, kind: str, value=None) -> _Token:
        tok = self.peek()
        if tok is None or tok.kind != kind or value is not None and tok.value != value:
            raise _NotValue()
        self.k += 1
        return tok

    def value(self):
        name = self.take("id").value
        val = self.m.s.val
        if name == f"{val}ValInt":
            return self.integer()
        if name == f"{val}ValBool":
            return self.boolean()
        if name == f"{val}ValFloat":
            neg, sig, exp = self.boolean(), self.integer(), self.integer()
            if sig < 0 or not (sig % 2 == 1 or (sig == 0 and exp == 0 and not neg)):
                raise _NotValue()
            return -math.ldexp(sig, exp) if neg else math.ldexp(sig, exp)
        if name == f"{val}ValString":
            return self.string()
        if name == f"{val}ValArray":
            return tuple(self.sequence(self.value))
        if name == f"{val}ValDict":
            def entry():
                self.take("punct", "(")
                key = self.string()
                self.take("punct", ",")
                v = self.value()
                self.take("punct", ")")
                return key, v
            entries = self.sequence(entry)
            keys = [k for k, _ in entries]
            if keys != sorted(set(keys)):
                raise _NotValue()
            return FrozenMap(entries)
        raise _NotValue()

    def sequence(self, item) -> list:
        self.take("punct", "[")
        out = []
        if self.peek() is not None and self.peek().value == "]":
            self.k += 1
            return out
        while True:
            out.append(item())
            if self.take("punct").value == "]":
                return out
            if self.t[self.k - 1].value != ",":
                raise _NotValue()

    def integer(self) -> int:
        tok = self.peek()
        if tok is not None and tok.kind == "num" and tok.value.isdigit():
            self.k += 1
            return int(tok.value)
        self.take("punct", "(")
        self.take("op", "-")
        n = self.take("num").value
        self.take("punct", ")")
        if not n.isdigit() or int(n) == 0:
            raise _NotValue()
        return -int(n)

    def boolean(self) -> bool:
        tok = self.take("id")
        if tok.value == self.m.s.true:
            return True
        if tok.value == self.m.s.false:
            return False
        raise _NotValue()

    def string(self) -> str:
        tok = self.peek()
        if tok is not None and tok.kind == "string":
            self.k += 1
            return tok.value
        if self.m.prover != "isabelle":
            raise _NotValue()
        def byte():
            self.take("id", "CHR")
            n = self.take("num").value
            if not re.fullmatch(r"0x[0-9A-F]{2}", n):
                raise MarkerError(f"holds CHR {n}, which the markers write as CHR 0xHH")
            return int(n[2:], 16)
        try:
            text = bytes(self.sequence(byte)).decode("utf-8")
        except UnicodeDecodeError:
            raise MarkerError("holds a list of bytes that is no UTF-8") from None
        if _isabelle_quotable(text):
            raise MarkerError(f"holds the string {text!r} as a list of bytes, which the markers write in quotes")
        return text


class _NotValue(Exception):
    pass


def _isabelle_quotable(s: str) -> bool:
    """Whether s is written as ''s'' in Isabelle: printable ASCII but quotes
    and backslashes."""
    return all(" " <= ch <= "~" and ch not in "'\\" for ch in s)


def _escaped(ch: str) -> bool:
    """Whether a Lean string writes ch as \\xhh: a control character."""
    return ord(ch) < 0x20 or ord(ch) == 0x7f


def _top_level(tokens: list[_Token]) -> list[_Token]:
    out, depth = [], 0
    for tok in tokens:
        if tok.kind == "punct" and tok.value in "([":
            depth += 1
        elif tok.kind == "punct" and tok.value in ")]":
            depth -= 1
        elif depth == 0:
            out.append(tok)
    return out


def _check_balanced(tokens: list[_Token]) -> None:
    stack = []
    for tok in tokens:
        if tok.kind == "punct" and tok.value in "([":
            stack.append(tok.value)
        elif tok.kind == "punct" and tok.value in ")]":
            if not stack or {"(": ")", "[": "]"}[stack.pop()] != tok.value:
                raise MarkerError("holds an unbalanced bracket")
    if stack:
        raise MarkerError("holds an unclosed bracket")


def _float_parts(f: float) -> tuple[bool, int, int]:
    """f as (-1)^neg · sig · 2^exp in its canonical form (clause.FloatParts)."""
    if math.isnan(f) or math.isinf(f):
        raise ValueError(f"{f!r} has no literal in the markers")
    if f == 0:
        return False, 0, 0
    n, d = abs(f).as_integer_ratio()
    exp = -(d.bit_length() - 1)
    while n % 2 == 0:
        n //= 2
        exp += 1
    return f < 0, n, exp


def _signed(n: int) -> str:
    return f"({n})" if n < 0 else str(n)


def _at(seq: list, i: int):
    return seq[i] if i < len(seq) else None


def _flatten(atom: dict) -> list:
    """The text of atom as a list of its characters, each hole the index of
    the argument it reads."""
    text, holes = atom["text"], atom["holes"]
    if len(text) != len(holes) + 1:
        raise ValueError(f"an atom has one piece of text more than it has holes, not {len(text)} pieces for {len(holes)} holes")
    out: list = list(text[0])
    for h, t in zip(holes, text[1:]):
        out.append(_index(h))
        out += list(t)
    return out


def _unflatten(seq: list) -> tuple[list[str], list[int]]:
    text, holes, piece = [], [], []
    for x in seq:
        if isinstance(x, int):
            text.append("".join(piece))
            holes.append(x)
            piece = []
        else:
            piece.append(x)
    text.append("".join(piece))
    return text, holes


def _strip(seq: list) -> list:
    a, b = 0, len(seq)
    while a < b and isinstance(seq[a], str) and seq[a].isspace():
        a += 1
    while b > a and isinstance(seq[b - 1], str) and seq[b - 1].isspace():
        b -= 1
    return seq[a:b]


def _shown(seq: list) -> str:
    return "".join(x if isinstance(x, str) else f"${x}" for x in seq)


def _index(i) -> int:
    if type(i) is not int or i < 0:
        raise ValueError(f"{i!r} is not the index of an argument")
    return i


def _only_key(form) -> str:
    if not isinstance(form, dict) or len(form) != 1:
        raise ValueError(f"a form or a term is an object of one key, not {form!r}")
    return next(iter(form))


def _list(args) -> list:
    if not isinstance(args, list):
        raise ValueError(f"the arguments of a construct are a list, not {args!r}")
    return args
