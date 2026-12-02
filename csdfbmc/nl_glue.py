"""The reference natural-language glues (docs/NO_BUILTIN_SYNTAX.md,
Natural-language glues), for Japanese (ja) and English (en): they provide
the service rendering only, and no evaluation.

    python3 -m csdfbmc.nl_glue ja|en
    csdfpromote -evaluator-module "csdfbmc.nl_glue ja" ...

A glue renders each construct as the fixed phrase of its language that the
construct table gives (csdfbmc/constructs/constructs.json, "templates"),
enclosed in the language's marker brackets, 〔...〕 in Japanese and ⟦...⟧ in
English; for example

    〔$n' は 0 に等しい〕            ⟦$n' equals 0⟧
    〔${m[k]} は状態 ["Busy"] のいずれかにある〕
                                     ⟦${m[k]} is at one of the states ["Busy"]⟧

In a template, {i} is the construct's argument i, and {...} the rest of its
arguments, separated by ", ". An argument is written by its shape:

- a TERM as a hole, or a literal as JSON, in the protocol's tagged
  encoding; any other term, an expression of some language, is an error
  naming the construct, since a natural language has no expressions;
- a name (STATE, TYPE, FUNCTION) as a JSON string;
- a hole as itself; holes as [$a, $b]; pairs of holes as [[$a, $b], ...];
- a FORM as its items separated by the language's "and" (" かつ ", " and "):
  a marker, an atom quoted (「...」, “...”), or a conjunction in
  parentheses (（...）, (...)).

A conjunction of markers and atoms is written alike at the top of an atom.

lift reads an atom as a marker only when its text is exactly the rendering
of a form: the glue parses the text by the templates, renders what it
parsed, and lifts it only if that is the text itself. Every other text is
an opaque atom, the author's sentence, near misses included: a phrase
spaced otherwise, a literal written otherwise, a template of another
language, or unbalanced brackets. A natural language has no grammar of its
own that the glue could parse a sentence by, so there is no "marker of the
wrong shape" to tell from a sentence that merely resembles one, as there is
a call of csdfbuiltin of the wrong shape in a programming language: the
only syntax a natural-language glue knows is its templates, so its markers
are exactly their renderings. The marker brackets of a language are
reserved for its markers, and no two languages share them.
"""
from __future__ import annotations

import json
import re
from dataclasses import dataclass
from typing import Callable, Iterator

from csdfbmc import python_markers
from csdfbmc.protocol import field, from_wire, request_handler, to_wire

# The version of the phrases render writes, and those lift reads.
MARKERS = "1"
READS = ("1",)


@dataclass(frozen=True)
class Punctuation:
    """How a language encloses a marker, quotes an atom in a form, encloses
    a conjunction within a conjunction, and joins the items of a form."""
    open: str
    close: str
    quote_open: str
    quote_close: str
    group_open: str
    group_close: str
    conjunction: str


PUNCTUATION = {
    "ja": Punctuation("〔", "〕", "「", "」", "（", "）", " かつ "),
    "en": Punctuation("⟦", "⟧", "“", "”", "(", ")", " and "),
}

# The separator of the items of a list, and of the rest of the arguments.
_SEPARATOR = ", "

# A hole in the text the glue parses: a character of the private use area
# on each side of the index of the argument it reads.
_HOLE_OPEN, _HOLE_CLOSE = "", ""


@dataclass(frozen=True)
class Construct:
    """A construct as a template spells it: its name, the shapes of its
    arguments (csdfbmc.python_markers), the shape of the rest and how many
    at least, the keys of its FORM's object, and its template, as tokens:
    a text, an int i for argument i, or None for the rest."""
    name: str
    shapes: tuple[str, ...]
    rest: str | None
    least: int
    fields: tuple[str, ...] | None
    tokens: tuple


def _tokens(template: str) -> tuple:
    pieces = re.split(r"\{(\d+|\.\.\.)\}", template)
    tokens: list = []
    for k, p in enumerate(pieces):
        if k % 2 == 0:
            if p:
                tokens.append(p)
        else:
            tokens.append(None if p == "..." else int(p))
    return tuple(tokens)


def _read_constructs(path: str, language: str) -> dict[str, Construct]:
    with open(path, encoding="utf-8") as f:
        rows = json.load(f)
    return {r["name"]: Construct(r["name"], tuple(r["shapes"]), r.get("rest"), r.get("least", 0),
                                 tuple(r["fields"]) if "fields" in r else None, _tokens(r["templates"][language]))
            for r in rows}


TEMPLATES = {language: _read_constructs(python_markers.TABLE, language) for language in PUNCTUATION}
CONSTRUCTS = TEMPLATES["ja"]


class Glue:
    """The natural-language glue of language."""

    def __init__(self, language: str):
        if language not in PUNCTUATION:
            raise ValueError(f"no natural-language glue of {language!r}; the languages are {', '.join(PUNCTUATION)}")
        self.language = language
        self.p = PUNCTUATION[language]
        self.constructs = TEMPLATES[language]

    # -- render ---------------------------------------------------------------

    def render(self, form: dict, role: str, primed: list[bool]) -> dict:
        """The atom spelling form, its arguments primed as primed says."""
        text, holes = _split(self._top(form))
        if any(not 0 <= h < len(primed) for h in holes):
            raise ValueError(f"the form reads an argument beyond the {len(primed)} primed says")
        return {"text": text, "holes": holes, "primed": primed}

    def _top(self, form: dict) -> str:
        if _only_key(form) == "atom":
            return _joined(form["atom"])
        return self._form(form)

    def _form(self, form: dict) -> str:
        if _only_key(form) == "and":
            return self.p.conjunction.join(self._item(f) for f in _list(form["and"]))
        return self._item(form)

    def _item(self, form: dict) -> str:
        name = _only_key(form)
        if name == "and":
            return f"{self.p.group_open}{self._form(form)}{self.p.group_close}"
        if name == "atom":
            text = _joined(form["atom"])
            if self.p.quote_close in text:
                raise ValueError(f"the atom {text!r} holds {self.p.quote_close}, which closes an atom in a form of the "
                                 f"{self.language} glue")
            return f"{self.p.quote_open}{text}{self.p.quote_close}"
        return self._marker(form)

    def _marker(self, form: dict) -> str:
        name = _only_key(form)
        c = self.constructs.get(name)
        if c is None:
            raise ValueError(f"no construct {name!r}; the constructs are {', '.join(self.constructs)}")
        args = _list(form[name]) if c.fields is None else [form[name][f] for f in c.fields]
        shapes = _shapes(c, len(args))
        if shapes is None:
            raise ValueError(f"the construct {name} takes no {len(args)} arguments: {form!r}")
        written = [self._arg(c, s, a) for s, a in zip(shapes, args)]
        out = []
        for t in c.tokens:
            if isinstance(t, str):
                out.append(t)
            elif t is None:
                out.append(_SEPARATOR.join(written[len(c.shapes):]))
            else:
                out.append(written[t])
        return f"{self.p.open}{''.join(out)}{self.p.close}"

    def _arg(self, c: Construct, shape: str, arg) -> str:
        if shape == python_markers.ARG_TERM:
            kind = _only_key(arg)
            if kind == "arg":
                return _hole(arg["arg"])
            if kind == "value":
                return json.dumps(to_wire(arg["value"]), ensure_ascii=False)
            if kind == "term":
                raise ValueError(f"the {self.language} glue writes an argument of the construct {c.name} as a hole or a "
                                 f"literal, not the term {_joined(arg['term'])!r}: a natural language has no expressions")
            raise ValueError(f"a term is an arg, a value or a term, not {arg!r}")
        if shape == python_markers.ARG_STRING:
            if not isinstance(arg, str):
                raise ValueError(f"{arg!r} is not a name, which a marker writes as a string")
            return json.dumps(arg, ensure_ascii=False)
        if shape == python_markers.ARG_HOLE:
            return _hole(arg)
        if shape == python_markers.ARG_HOLES:
            return "[" + _SEPARATOR.join(map(_hole, _list(arg))) + "]"
        if shape == python_markers.ARG_PAIRS:
            return "[" + _SEPARATOR.join("[" + _SEPARATOR.join(map(_hole, _list(p))) + "]" for p in _list(arg)) + "]"
        return self._form(arg)

    # -- lift -----------------------------------------------------------------

    def lift(self, atom: dict, role: str) -> dict | None:
        """The FORM the atom's text is exactly the rendering of, if it holds
        a marker; None for any other text, an opaque atom."""
        text = _joined(atom)
        for form, end in _Parser(self, text, atom["primed"]).form(0):
            if end == len(text) and _holds_marker(form) and self._top(form) == text:
                return form
        return None


class _Parser:
    """The forms a text may be the rendering of, by the templates of glue;
    each is checked against the text after (Glue.lift)."""

    def __init__(self, glue: Glue, text: str, primed: list[bool]):
        self.g, self.p, self.s, self.primed = glue, glue.p, text, list(primed)

    def form(self, i: int) -> Iterator[tuple[dict, int]]:
        for first, j in self.item(i):
            yield first, j
            for rest, k in self._more(j):
                yield {"and": [first] + rest}, k

    def _more(self, i: int) -> Iterator[tuple[list, int]]:
        if not self.s.startswith(self.p.conjunction, i):
            return
        for item, j in self.item(i + len(self.p.conjunction)):
            yield [item], j
            for rest, k in self._more(j):
                yield [item] + rest, k

    def item(self, i: int) -> Iterator[tuple[dict, int]]:
        s, p = self.s, self.p
        if s.startswith(p.quote_open, i):
            end = s.find(p.quote_close, i + len(p.quote_open))
            if end >= 0:
                text, holes = _split(s[i + len(p.quote_open):end])
                yield {"atom": {"text": text, "holes": holes, "primed": self.primed}}, end + len(p.quote_close)
        elif s.startswith(p.group_open, i):
            for f, j in self.form(i + len(p.group_open)):
                if "and" in f and s.startswith(p.group_close, j):
                    yield f, j + len(p.group_close)
        elif s.startswith(p.open, i):
            for c in self.g.constructs.values():
                for args, j in self._tokens(c, 0, i + len(p.open), []):
                    if s.startswith(p.close, j):
                        yield ({c.name: args} if c.fields is None else {c.name: dict(zip(c.fields, args))}), j + len(p.close)

    def _tokens(self, c: Construct, t: int, i: int, args: list) -> Iterator[tuple[list, int]]:
        if t == len(c.tokens):
            yield _ordered(args), i
            return
        token = c.tokens[t]
        if isinstance(token, str):
            if self.s.startswith(token, i):
                yield from self._tokens(c, t + 1, i + len(token), args)
            return
        if token is None:
            for rest, j in self._rest(c.rest, i, 0):
                if len(rest) >= c.least:
                    yield from self._tokens(c, t + 1, j, args + [(len(c.shapes) + k, a) for k, a in enumerate(rest)])
            return
        # Arguments appear in the template in any order; they are put in
        # the construct's order when every one is read.
        for a, j in self._arg(c.shapes[token], i):
            yield from self._tokens(c, t + 1, j, args + [(token, a)])

    def _rest(self, shape: str, i: int, n: int) -> Iterator[tuple[list, int]]:
        yield [], i
        start = i if n == 0 else (i + len(_SEPARATOR) if self.s.startswith(_SEPARATOR, i) else None)
        if start is None:
            return
        for a, j in self._arg(shape, start):
            for more, k in self._rest(shape, j, n + 1):
                yield [a] + more, k

    def _arg(self, shape: str, i: int) -> Iterator[tuple[object, int]]:
        if shape == python_markers.ARG_TERM:
            hole = self._hole(i)
            if hole is not None:
                yield {"arg": hole[0]}, hole[1]
                return
            literal = self._json(i)
            if literal is not None:
                try:
                    yield {"value": from_wire(literal[0])}, literal[1]
                except ValueError:
                    pass
            return
        if shape == python_markers.ARG_STRING:
            literal = self._json(i)
            if literal is not None and isinstance(literal[0], str):
                yield literal
            return
        if shape == python_markers.ARG_HOLE:
            hole = self._hole(i)
            if hole is not None:
                yield hole
            return
        if shape == python_markers.ARG_HOLES:
            yield from self._list(i, self._hole)
            return
        if shape == python_markers.ARG_PAIRS:
            yield from self._list(i, lambda k: next(iter(self._list(k, self._hole)), None))
            return
        yield from self.form(i)

    def _list(self, i: int, read: Callable[[int], "tuple | None"]) -> Iterator[tuple[list, int]]:
        if not self.s.startswith("[", i):
            return
        items, j = [], i + 1
        if self.s.startswith("]", j):
            yield items, j + 1
            return
        while True:
            got = read(j)
            if got is None:
                return
            items.append(got[0])
            j = got[1]
            if self.s.startswith("]", j):
                yield items, j + 1
                return
            if not self.s.startswith(_SEPARATOR, j):
                return
            j += len(_SEPARATOR)

    def _hole(self, i: int) -> "tuple[int, int] | None":
        m = re.compile(f"{_HOLE_OPEN}(\\d+){_HOLE_CLOSE}").match(self.s, i)
        return (int(m.group(1)), m.end()) if m else None

    def _json(self, i: int):
        try:
            return json.JSONDecoder().raw_decode(self.s, i)
        except ValueError:
            return None


def _ordered(placed: list) -> list:
    """The arguments placed, pairs of an index and an argument, in order."""
    return [a for _, a in sorted(placed, key=lambda p: p[0])]


def _shapes(c: Construct, n: int) -> tuple[str, ...] | None:
    """The shapes of n arguments of c, None when c takes no n arguments."""
    if c.rest is None and n == len(c.shapes) or c.rest is not None and n >= len(c.shapes) + c.least:
        return c.shapes + (c.rest,) * (n - len(c.shapes))
    return None


def _holds_marker(form: dict) -> bool:
    name = _only_key(form)
    return name not in ("and", "atom") or name == "and" and any(_holds_marker(f) for f in form["and"])


def _hole(i) -> str:
    if type(i) is not int or i < 0:
        raise ValueError(f"{i!r} is not the index of an argument")
    return f"{_HOLE_OPEN}{i}{_HOLE_CLOSE}"


def _joined(atom: dict) -> str:
    """The text of atom, each hole written as the glue parses it."""
    text, holes = atom["text"], atom["holes"]
    if len(text) != len(holes) + 1:
        raise ValueError(f"an atom has one piece of text more than it has holes, not {len(text)} pieces for {len(holes)} holes")
    if any(_HOLE_OPEN in t or _HOLE_CLOSE in t for t in text):
        raise ValueError("an atom of a natural-language glue may not hold the characters U+E000 and U+E001, which stand for its holes")
    return text[0] + "".join(_hole(h) + t for h, t in zip(holes, text[1:]))


def _split(source: str) -> tuple[list[str], list[int]]:
    pieces = re.split(f"{_HOLE_OPEN}(\\d+){_HOLE_CLOSE}", source)
    return pieces[0::2], [int(h) for h in pieces[1::2]]


def _only_key(form) -> str:
    if not isinstance(form, dict) or len(form) != 1:
        raise ValueError(f"a form or a term is an object of one key, not {form!r}")
    return next(iter(form))


def _list(args) -> list:
    if not isinstance(args, list):
        raise ValueError(f"the arguments of a construct are a list, not {args!r}")
    return args


def evaluator(args: list[str]) -> Callable[[dict], dict]:
    """The handler of the protocol's requests; args is the one language,
    ja or en."""
    if len(args) != 1:
        raise ValueError(f"a natural-language glue takes one argument, its language, one of {', '.join(PUNCTUATION)}")
    glue = Glue(args[0])
    requests = {
        "render": lambda r: {"atom": glue.render(field(r, "form"), field(r, "role"), field(r, "primed"))},
        "lift": lambda r: {"lifted": glue.lift(field(r, "atom"), field(r, "role"))},
    }
    return request_handler(glue.language, requests, ["lift"],
                           lambda r: {"error": f"the {glue.language} glue provides rendering only, not {r.get('op')!r}"},
                           {"provides": ["rendering"], "markers": MARKERS, "reads": list(READS)})


if __name__ == "__main__":
    import sys

    from csdfbmc.protocol import serve
    serve(evaluator(sys.argv[1:]), sys.stdin, sys.stdout)
