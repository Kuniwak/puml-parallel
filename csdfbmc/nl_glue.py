"""The reference natural-language glues (docs/NO_BUILTIN_SYNTAX.md,
Natural-language glues), for Japanese (ja) and English (en): they provide
the service rendering only, and no evaluation.

    python3 -m csdfbmc.nl_glue ja|en
    csdfpromote -evaluator-module "csdfbmc.nl_glue ja" ...

A glue renders each construct as the phrase of its language that the
construct table gives (csdfbmc/constructs/constructs.json, "templates"),
in marker version 2; its brackets and the other punctuation are
csdfbmc/constructs/languages.json. The brackets are ASCII and shared by
both languages:

    [| |]  an author's atom, opaque but for its holes
    {| |}  a marker, the phrase of a construct
    (| |)  a group, a conjunction nested in a marker
    <| |>  a name: a state name or a type name

For example

    {|$n' は0に等しい|} かつ [|$n' は $上限 未満|]
    {|$0 is in the state <|Busy|> or <|Done|>|}

In a template, {i} is the construct's argument i, and {...} the rest of
its arguments, names joined by the language's alternative (か, or), other
arguments by its separator (、, ", "). An argument is written by its shape:

- a TERM as a hole, a literal as JSON (a number, a string, a truth
  value or null), or an index or a field, the phrase of its template with
  no brackets of its own, its TERMs written alike. The markers spell no
  tuple, set or map, nor any other term, an expression of some language:
  rendering one is an error naming the construct;
- a name (STATE, TYPE, FUNCTION) in <| |>, holding no bracket;
- a hole as itself; holes and pairs of holes as lists in the language's
  list brackets (［］, []);
- bindings as the language's binding phrase ("{0} は {1}", "{0} is {1}")
  of each hole and its TERM, joined by its separator;
- a FORM as a marker, an atom in [| |], or a conjunction in (| |).

A clause is its conjuncts, each [| |] or {| |}, joined by the language's
conjunction with one space on each side (" かつ ", " and "); a group holds
conjuncts alike. A conjunction holds no conjunction as a conjunct.

Brackets nest when balanced, and by kind: inside [| |] every character is
the atom's text but [| and |], which nest; {| |} holds the brackets its
template places and text elsewhere. A backslash before a bracket token
(\\[|, \\|], \\{|, \\|}, \\(|, \\|), \\<|, \\|>) makes it text; an atom's text is
lifted as written, escapes included.

A hole ends with one space before a letter (csdf/clause.AtomWire): the
glue renders that one space after a hole wherever a letter follows, as the
tools give it the text, and the tools print it as the hole's own, so a
rendered phrase has single spaces however its template is spaced.

lift reads a clause holding a bracket only when it is of the clause's
shape, and as markers only when its text is exactly the rendering of a
form, spaced exactly as rendered, and of one form only; a text of more
than one reading is an error: the glue parses the text by the templates, renders what it parsed,
and lifts it only if that is the text itself. The brackets are the glue's
namespace, as csdfbuiltin is a programming language's: text holding one
that is not of the clause's shape, or a marker that is no exact rendering,
is an error, naming the nearest construct when it holds {| or |}. A
clause holding no bracket lifts to null: an opaque atom. A conjunction
lifts to and, holding a marker or not. An atom alone is rendered as its
text, in [| |] when its text holds a bracket, and lifts back from that.

A lift asking for marker version 1 ("markers": "1"), as csdflint
-rewrite does of a diagram recording it, reads that version only: its
marker in 〔〕 (ja) or ⟦⟧ (en), an atom in 「」 or “”, a group in （） or
(), a name in 『』 or ‘’, and the conjunction かつ or " and ". Any other
lift reads version 2 only, so text in version 1's quotes is an opaque atom
there.
"""
from __future__ import annotations

import difflib
import json
import re
from dataclasses import dataclass
from typing import Callable, Iterator

from csdfbmc import construct_table as table
from csdfbmc.protocol import atom_of, field, lift_answer, read_after_step, request_handler, serve

# The version of the phrases render writes, and those lift reads.
MARKERS = "2"
READS = ("1", "2")

# The character escaping a bracket token from marker version 2.
_ESCAPE = "\\"


@dataclass(frozen=True)
class Punctuation:
    """A language's punctuation (csdfbmc/constructs/languages.json): the
    pairs enclosing a marker, an atom in a form, a conjunction within a
    form, a name and a list, and the words joining a conjunction's items,
    a list's items, and alternative names, and the phrase of a binding of a
    hole {0} to a TERM {1}, empty in a version that spells none."""
    marker: tuple[str, str]
    atom: tuple[str, str]
    group: tuple[str, str]
    name: tuple[str, str]
    list: tuple[str, str]
    conjunction: str
    separator: str
    alternative: str
    binding: str


def _punctuation(row: dict) -> Punctuation:
    return Punctuation(tuple(row["marker"]), tuple(row["atom"]), tuple(row["group"]), tuple(row["name"]),
                       tuple(row["list"]), row["conjunction"], row["separator"], row["alternative"],
                       row.get("binding", ""))


# A hole in the text the glue parses: a character of the private use area
# on each side of the index of the argument it reads.
_HOLE_OPEN, _HOLE_CLOSE = "", ""
_HOLE = re.compile(f"{_HOLE_OPEN}(\\d+){_HOLE_CLOSE}")

# The literals marker version 1 spells.
_SCALARS = (bool, int, float, str, type(None))


def template_tokens(template: str) -> tuple:
    """template as tokens: a text, an int i for argument i, or None for
    the rest."""
    pieces = re.split(r"\{(\d+|\.\.\.)\}", template)
    tokens: list = []
    for k, p in enumerate(pieces):
        if k % 2 == 0:
            if p:
                tokens.append(p)
        else:
            tokens.append(None if p == "..." else int(p))
    return tuple(tokens)


def _letter(ch: str) -> bool:
    """Whether ch could continue a name (csdf/ident.IsRune)."""
    return ch.isalpha() or ch.isnumeric() or ch == "_"


def _hole_spaces(text: str) -> str:
    """text with one space after each hole before a letter, the space that
    ends the hole on the wire (csdf/clause.AtomWire)."""
    return re.sub(f"{_HOLE_CLOSE}(?=\\w)", f"{_HOLE_CLOSE} ", text)


class Glue:
    """The natural-language glue of language."""

    def __init__(self, language: str):
        if language not in table.PUNCTUATION[MARKERS]:
            raise ValueError(f"no natural-language glue of {language!r}; the languages are "
                             f"{', '.join(table.PUNCTUATION[MARKERS])}")
        self.language = language
        self.spellings = {v: Spelling(language, v) for v in READS}
        self.spelling = self.spellings[MARKERS]

    def render(self, form: dict, role: str, primed: list[bool]) -> dict:
        """The atom spelling form, its arguments primed as primed says."""
        return atom_of(*_split(self.spelling.text(form)), primed)

    def lift(self, atom: dict, role: str, markers: str = MARKERS) -> dict | None:
        """The FORM the atom's text is exactly the rendering of in the marker
        version markers, if it holds a bracket of that version; None for any
        other text, an opaque atom."""
        spelling = self.spellings.get(markers)
        if spelling is None:
            raise ValueError(f"the {self.language} glue reads the marker versions {', '.join(READS)}, not marker version "
                             f"{markers}")
        text = joined_text(atom)
        return spelling.lift(text, atom["primed"]) if spelling.bracketed(text) else None


    def lint(self, atom: dict, role: str) -> str | None:
        """Why the atom is not an atom of the glue in role, guard or post:
        why the glue cannot render it, as it renders an atom of a clause
        holding a marker; None when it can."""
        if role not in ("guard", "post"):
            raise ValueError(f"lint asks of an atom in the role 'guard' or 'post', not {role!r}")
        try:
            self.spelling.text({"and": [{"atom": atom}]})
        except ValueError as e:
            return str(e)
        return None

    def lint_function(self, atom: dict, role: str) -> str | None:
        """Why the atom, a next-state function, is not an atom of the glue:
        why the glue cannot render it, as lint says of a post; None when it
        can."""
        if role != "post":
            raise ValueError(f"lint_function asks of an atom in the role 'post', not {role!r}")
        why = read_after_step(atom)
        if why is not None:
            return why
        return self.lint(atom, role)


class Spelling:
    """How the glue of language spells the forms in a marker version: text
    renders a form, lift reads a text holding a bracket back (Glue.lift
    asks it only then), bracketed says whether a text holds one, and scan
    gives a text's bracket tokens."""

    def __init__(self, language: str, version: str):
        self.language, self.version = language, version
        self.p = _punctuation(table.PUNCTUATION[version][language])
        self.constructs = table.CONSTRUCTS
        self.tokens = {c.name: template_tokens(c.templates[language]) for c in table.CONSTRUCTS.values()}
        # The phrase of a construct leaving out its optional arguments.
        self.omitted_tokens = {c.name: template_tokens(c.omitted_templates[language]) for c in table.CONSTRUCTS.values()
                               if c.omitted_templates is not None}
        # Marker version 1 encloses in quotes that do not nest, and reserves
        # only its marker quotes; from version 2 every bracket nests by kind
        # and a backslash escapes a bracket token.
        self.nests = version != "1"
        p = self.p
        self.brackets = (p.atom[0], p.atom[1], p.marker[0], p.marker[1], p.group[0], p.group[1], p.name[0], p.name[1])

    def phrases(self, c: table.Construct) -> list[tuple]:
        """The template tokens of each phrase of c: its own, then the one
        leaving out its optional arguments, if it has one."""
        return [self.tokens[c.name]] + ([self.omitted_tokens[c.name]] if c.name in self.omitted_tokens else [])

    def bracketed(self, text: str) -> bool:
        """Whether text holds a bracket this spelling reserves, unescaped."""
        if not self.nests:
            return self.p.marker[0] in text or self.p.marker[1] in text
        return any(isinstance(t, str) and not t.startswith(_ESCAPE) for t in self.scan(text))

    def scan(self, text: str) -> Iterator[object]:
        """The bracket tokens of text from left to right, an escaped one
        with its escape, and every other character as None."""
        i = 0
        while i < len(text):
            token = next((t for t in self.brackets if text.startswith(_ESCAPE + t, i)), None)
            if token is not None:
                yield _ESCAPE + token
                i += len(token) + 1
                continue
            token = next((t for t in self.brackets if text.startswith(t, i)), None)
            yield token
            i += 1 if token is None else len(token)

    def lift(self, text: str, primed: list[bool]) -> dict | None:
        """The FORM text, holding a bracket, is exactly the rendering of;
        None for one atom in [| |] whose rendering is not its text. Any
        other text is an error."""
        shaped = False
        readings: list = []
        for form, end in _Parser(self, text, primed).top():
            if end != len(text):
                continue
            if self.text(form) == text:
                if form not in readings:
                    readings.append(form)
                if len(readings) > 1:
                    # A second reading is enough to refuse the text.
                    break
                continue
            shaped = shaped or not _holds_marker(form)
        if len(readings) > 1:
            raise ValueError(f"the clause {_HOLE.sub('$', text)!r} has more than one reading in the {self.language} glue: "
                             + "; ".join(json.dumps(f, ensure_ascii=False) for f in readings))
        if readings:
            if _binds_a_hole_twice(readings[0]):
                raise ValueError(f"the clause {_HOLE.sub('$', text)!r} binds a hole twice in a let: the {self.language} "
                                 f"glue reads a let of each hole bound once")
            return readings[0]
        if shaped:
            return None
        if self.p.marker[0] in text or self.p.marker[1] in text:
            raise ValueError(self.near_miss(text))
        raise ValueError(f"the clause {_HOLE.sub('$', text)!r} holds a bracket of the {self.language} glue but is not of "
                         f"the shape of a clause: its conjuncts, each {self.p.atom[0]} {self.p.atom[1]} or "
                         f"{self.p.marker[0]} {self.p.marker[1]}, joined by {self.p.conjunction!r}")

    # -- render ---------------------------------------------------------------

    def text(self, form: dict) -> str:
        """The text spelling form, each hole as the glue parses it."""
        if _only_key(form) == "atom":
            text = joined_text(form["atom"])
            return self._atom(text) if self.nests and self.bracketed(text) else text
        if _only_key(form) == "and":
            return _hole_spaces(self._conjuncts(form))
        return _hole_spaces(self._item(form))

    def _conjuncts(self, form: dict) -> str:
        """The items of the conjunction form joined by the conjunction; from
        marker version 2 none of them is a conjunction."""
        items = _list(form["and"])
        if self.nests and any(_only_key(f) == "and" for f in items):
            raise ValueError(f"the {self.language} glue writes a conjunction of markers and atoms, not one holding a "
                             f"conjunction as a conjunct: {form!r}")
        return self.p.conjunction.join(self._item(f) for f in items)

    def _item(self, form: dict) -> str:
        name = _only_key(form)
        if name == "and":
            return f"{self.p.group[0]}{self._conjuncts(form)}{self.p.group[1]}"
        if name == "atom":
            text = joined_text(form["atom"])
            if self.nests:
                return self._atom(text)
            if self.p.marker[0] in text or self.p.marker[1] in text:
                raise ValueError(f"the atom {text!r} holds {self.p.marker[0]}{self.p.marker[1]}, which the {self.language} "
                                 f"glue reserves for its markers")
            return self._enclosed(self.p.atom, text)
        return self._marker(form)

    def _atom(self, text: str) -> str:
        """text in the atom brackets, which it may hold balanced or escaped."""
        opening, closing = self.p.atom
        depth = 0
        for t in self.scan(text):
            if t == opening:
                depth += 1
            elif t == closing:
                depth -= 1
                if depth < 0:
                    raise ValueError(f"the atom {text!r} holds {closing} unopened, which closes what the {self.language} glue "
                                     f"encloses in {opening} {closing}: escape it as {_ESCAPE}{closing}")
        if depth > 0:
            raise ValueError(f"the atom {text!r} holds {opening} unclosed: escape it as {_ESCAPE}{opening}")
        if text.endswith(_ESCAPE):
            raise ValueError(f"the atom {text!r} ends in a backslash, which would escape the {closing} closing it")
        return f"{opening}{text}{closing}"

    def _name(self, name: str) -> str:
        """name in the name brackets, which it may not hold any bracket in."""
        held = next((t for t in self.brackets if t in name), None)
        if held is not None:
            raise ValueError(f"the name {name!r} holds {held}: a name of the {self.language} glue holds no bracket")
        return f"{self.p.name[0]}{name}{self.p.name[1]}"

    def _enclosed(self, pair: tuple[str, str], text: str) -> str:
        if pair[1] in text:
            raise ValueError(f"{text!r} holds {pair[1]}, which closes what the {self.language} glue encloses in {pair[0]}{pair[1]}")
        return f"{pair[0]}{text}{pair[1]}"

    def _marker(self, form: dict) -> str:
        name = _only_key(form)
        c = self.constructs.get(name)
        if c is not None and c.term:
            raise ValueError(f"the construct {name} is a TERM, which does not stand as a conjunct")
        if c is None:
            raise ValueError(f"no construct {name!r}; the constructs are "
                             f"{', '.join(n for n, c in self.constructs.items() if not c.term)}")
        return f"{self.p.marker[0]}{self._phrase(c, form[name], form)}{self.p.marker[1]}"

    def _phrase(self, c: table.Construct, arguments, form: dict) -> str:
        """The phrase of the template of c over arguments, those of form."""
        name = c.name
        args = _list(arguments) if c.fields is None else table.arguments_of(c, arguments)
        shapes = table.shapes(c, len(args))
        if shapes is None:
            raise ValueError(f"the construct {name} takes no {len(args)} arguments: {form!r}")
        written = [self._arg(c, s, a) for s, a in zip(shapes, args)]
        joiner = self.p.alternative if c.rest == table.ARG_STRING else self.p.separator
        out = []
        tokens = self.omitted_tokens[c.name] if c.fields is not None and len(args) < len(c.shapes) else self.tokens[c.name]
        for t in tokens:
            if isinstance(t, str):
                out.append(t)
            elif t is None:
                out.append(joiner.join(written[len(c.shapes):]))
            else:
                out.append(written[t])
        return "".join(out)

    def _arg(self, c: table.Construct, shape: str, arg) -> str:
        if shape == table.ARG_TERM:
            kind = _only_key(arg)
            if kind == "arg":
                return _hole(arg["arg"])
            if kind == "value":
                if type(arg["value"]) not in _SCALARS:
                    raise ValueError(f"the {self.language} glue writes a literal of the construct {c.name} as a number, a "
                                     f"string, a truth value or null, not {arg['value']!r}: marker version {self.version} spells no "
                                     f"tuple, set or map")
                return json.dumps(arg["value"], ensure_ascii=False)
            if kind in ("index", "field"):
                return self._phrase(self.constructs[kind], arg[kind], arg)
            if kind == "term":
                raise ValueError(f"the {self.language} glue writes an argument of the construct {c.name} as a hole or a "
                                 f"literal, not the term {joined_text(arg['term'])!r}: a natural language has no expressions")
            raise ValueError(f"a term is an arg, a value, an index, a field or a term, not {arg!r}")
        if shape == table.ARG_STRING:
            if not isinstance(arg, str):
                raise ValueError(f"{arg!r} is not a name")
            return self._name(arg) if self.nests else self._enclosed(self.p.name, arg)
        if shape == table.ARG_HOLE:
            return _hole(arg)
        if shape == table.ARG_HOLES:
            return self._list(map(_hole, _list(arg)))
        if shape == table.ARG_PAIRS:
            return self._list(self._list(map(_hole, _list(p))) for p in _list(arg))
        if shape == table.ARG_BINDINGS:
            if not self.p.binding:
                raise ValueError(f"marker version {self.version} of the {self.language} glue spells no binding")
            return self.p.separator.join(
                "".join(t if isinstance(t, str) else (_hole(b["hole"]) if t == 0 else self._arg(c, table.ARG_TERM, b["term"]))
                        for t in template_tokens(self.p.binding))
                for b in _list(arg))
        return self._item(arg)

    def _list(self, items) -> str:
        return f"{self.p.list[0]}{self.p.separator.join(items)}{self.p.list[1]}"

    def near_miss(self, text: str) -> str:
        """Why text, holding a marker bracket, is no marker: the brackets
        are reserved for markers, and the construct whose phrase is
        nearest the bracketed text."""
        opening, closing = self.p.marker
        start = text.find(opening)
        inner = text[start + len(opening):] if start >= 0 else text[:text.find(closing)]
        inner = _HOLE.sub("", inner.split(closing)[0])
        nearest = max(self.constructs.values(), key=lambda c: difflib.SequenceMatcher(
            None, inner, "".join(t for t in self.tokens[c.name] if isinstance(t, str))).ratio())
        return (f"the atom {_HOLE.sub('$', text)!r} holds {opening}{closing}, which the {self.language} glue reserves for its "
                f"markers, but is no phrase of a construct: nearest is the construct {nearest.name}, written "
                f"{opening}{nearest.templates[self.language]}{closing}")


class _Parser:
    """The forms a text may be the rendering of, by the templates of a
    spelling; each is checked against the text after (Glue.lift)."""

    def __init__(self, spelling: Spelling, text: str, primed: list[bool]):
        self.g, self.p, self.s, self.primed = spelling, spelling.p, text, list(primed)

    def top(self) -> Iterator[tuple[dict, int]]:
        for items, j in self._items(0):
            yield (items[0] if len(items) == 1 else {"and": items}), j

    def _items(self, i: int) -> Iterator[tuple[list, int]]:
        for first, j in self.item(i, conjunct=self.g.nests):
            yield [first], j
            if self.s.startswith(self.p.conjunction, j):
                for rest, k in self._items(j + len(self.p.conjunction)):
                    yield [first] + rest, k

    def item(self, i: int, conjunct: bool = False) -> Iterator[tuple[dict, int]]:
        """The forms of an item at i: an atom, a group or a marker, or, if
        conjunct, an atom or a marker only."""
        s, p = self.s, self.p
        if s.startswith(p.atom[0], i):
            got = self._atom(i) if self.g.nests else self._enclosed(p.atom, i)
            if got is not None:
                text, holes = _split(got[0])
                yield {"atom": {"text": text, "holes": holes, "primed": self.primed}}, got[1]
        elif s.startswith(p.group[0], i) and not conjunct:
            for items, j in self._items(i + len(p.group[0])):
                if len(items) > 1 and s.startswith(p.group[1], j):
                    yield {"and": items}, j + len(p.group[1])
        elif s.startswith(p.marker[0], i):
            for c in self.g.constructs.values():
                if c.term:
                    continue
                for tokens in self.g.phrases(c):
                    for args, j in self._tokens(c, tokens, 0, i + len(p.marker[0]), []):
                        if s.startswith(p.marker[1], j):
                            yield ({c.name: args} if c.fields is None else {c.name: dict(zip(c.fields, args))}), j + len(p.marker[1])

    def _enclosed(self, pair: tuple[str, str], i: int) -> "tuple[str, int] | None":
        if not self.s.startswith(pair[0], i):
            return None
        end = self.s.find(pair[1], i + len(pair[0]))
        return None if end < 0 else (self.s[i + len(pair[0]):end], end + len(pair[1]))

    def _atom(self, i: int) -> "tuple[str, int] | None":
        """The text of the atom whose brackets open at i, balanced by kind,
        and where it ends."""
        opening, closing = self.p.atom
        depth, j = 0, i
        for t in self.g.scan(self.s[i:]):
            j += 1 if t is None else len(t)
            if t == opening:
                depth += 1
            elif t == closing:
                depth -= 1
                if depth == 0:
                    return self.s[i + len(opening):j - len(closing)], j
        return None

    def _name(self, i: int) -> "tuple[str, int] | None":
        got = self._enclosed(self.p.name, i)
        if got is None or self.g.nests and any(t in got[0] for t in self.g.brackets):
            return None
        return got

    def _literal(self, token: str, i: int) -> int | None:
        """Where token, a template's text, ends when it starts at i, after
        the space that ends a hole just before it, if it starts with a
        letter."""
        if self.s.startswith(token, i):
            return i + len(token)
        if i > 0 and self.s[i - 1] == _HOLE_CLOSE and _letter(token[:1] or " ") and self.s.startswith(" " + token, i):
            return i + len(token) + 1
        return None

    def _term(self, i: int) -> Iterator[tuple[dict, int]]:
        """The TERMs at i: a hole, a literal, or an index or a field, whose
        template may start with a TERM of its own (left recursion), read
        as a primary extended by such templates."""
        for t, j in self._primary(i):
            yield from self._extended(t, j)

    def _primary(self, i: int) -> Iterator[tuple[dict, int]]:
        hole = self._hole(i)
        if hole is not None:
            yield {"arg": hole[0]}, hole[1]
            return
        literal = self._json(i)
        if literal is not None and type(literal[0]) in _SCALARS:
            yield {"value": literal[0]}, literal[1]
        for c in self.g.constructs.values():
            if c.term and self.g.tokens[c.name][0] != 0:
                for args, j in self._tokens(c, self.g.tokens[c.name], 0, i, []):
                    yield {c.name: dict(zip(c.fields, args))}, j

    def _extended(self, t: dict, i: int) -> Iterator[tuple[dict, int]]:
        yield t, i
        for c in self.g.constructs.values():
            if c.term and self.g.tokens[c.name][0] == 0:
                for args, j in self._tokens(c, self.g.tokens[c.name], 1, i, [(0, t)]):
                    yield from self._extended({c.name: dict(zip(c.fields, args))}, j)

    def _tokens(self, c: table.Construct, tokens: tuple, t: int, i: int, args: list) -> Iterator[tuple[list, int]]:
        if t == len(tokens):
            yield _ordered(args), i
            return
        token = tokens[t]
        if isinstance(token, str):
            j = self._literal(token, i)
            if j is not None:
                yield from self._tokens(c, tokens, t + 1, j, args)
            return
        if token is None:
            joiner = self.p.alternative if c.rest == table.ARG_STRING else self.p.separator
            for rest, j in self._rest(c.rest, joiner, i, True):
                if len(rest) >= c.least:
                    yield from self._tokens(c, tokens, t + 1, j, args + [(len(c.shapes) + k, a) for k, a in enumerate(rest)])
            return
        for a, j in self._arg(c.shapes[token], i):
            yield from self._tokens(c, tokens, t + 1, j, args + [(token, a)])

    def _rest(self, shape: str, joiner: str, i: int, first: bool) -> Iterator[tuple[list, int]]:
        if first:
            yield [], i
        start = i if first else (i + len(joiner) if self.s.startswith(joiner, i) else None)
        if start is None:
            return
        for a, j in self._arg(shape, start):
            yield [a], j
            for more, k in self._rest(shape, joiner, j, False):
                if more:
                    yield [a] + more, k

    def _arg(self, shape: str, i: int) -> Iterator[tuple[object, int]]:
        if shape == table.ARG_TERM:
            yield from self._term(i)
            return
        if shape == table.ARG_STRING:
            got = self._name(i)
            if got is not None:
                yield got
            return
        if shape == table.ARG_HOLE:
            hole = self._hole(i)
            if hole is not None:
                yield hole
            return
        if shape == table.ARG_HOLES:
            got = self._list(i, self._hole)
            if got is not None:
                yield got
            return
        if shape == table.ARG_PAIRS:
            got = self._list(i, lambda k: self._list(k, self._hole))
            if got is not None:
                yield got
            return
        if shape == table.ARG_BINDINGS:
            if self.p.binding:
                yield from self._bindings(i)
            return
        yield from self.item(i)

    def _bindings(self, i: int) -> Iterator[tuple[list, int]]:
        """The bindings at i, one or more joined by the separator."""
        for b, j in self._binding(template_tokens(self.p.binding), 0, i, {}):
            yield [b], j
            if self.s.startswith(self.p.separator, j):
                for more, k in self._bindings(j + len(self.p.separator)):
                    yield [b] + more, k

    def _binding(self, tokens: tuple, t: int, i: int, got: dict) -> Iterator[tuple[dict, int]]:
        if t == len(tokens):
            h = got[0]
            yield {"hole": h, "primed": h < len(self.primed) and self.primed[h], "term": got[1]}, i
            return
        token = tokens[t]
        if isinstance(token, str):
            j = self._literal(token, i)
            if j is not None:
                yield from self._binding(tokens, t + 1, j, got)
            return
        if token == 0:
            hole = self._hole(i)
            if hole is not None:
                yield from self._binding(tokens, t + 1, hole[1], {**got, 0: hole[0]})
            return
        for term, j in self._term(i):
            yield from self._binding(tokens, t + 1, j, {**got, 1: term})

    def _list(self, i: int, read: Callable[[int], "tuple | None"]) -> "tuple[list, int] | None":
        opening, closing = self.p.list
        if not self.s.startswith(opening, i):
            return None
        items, j = [], i + len(opening)
        if self.s.startswith(closing, j):
            return items, j + len(closing)
        while True:
            got = read(j)
            if got is None:
                return None
            items.append(got[0])
            j = got[1]
            if self.s.startswith(closing, j):
                return items, j + len(closing)
            if not self.s.startswith(self.p.separator, j):
                return None
            j += len(self.p.separator)

    def _hole(self, i: int) -> "tuple[int, int] | None":
        m = _HOLE.match(self.s, i)
        return (int(m.group(1)), m.end()) if m else None

    def _json(self, i: int):
        try:
            return json.JSONDecoder().raw_decode(self.s, i)
        except ValueError:
            return None


def _ordered(placed: list) -> list:
    """The arguments placed, pairs of an index and an argument, in order."""
    return [a for _, a in sorted(placed, key=lambda p: p[0])]


def _binds_a_hole_twice(form) -> bool:
    """Whether form holds a let binding one hole twice."""
    if isinstance(form, list):
        return any(_binds_a_hole_twice(f) for f in form)
    if not isinstance(form, dict):
        return False
    let = form.get("let")
    bindings = let.get(table.CONSTRUCTS["let"].fields[1]) if isinstance(let, dict) else None
    if bindings is not None and len({b["hole"] for b in bindings}) != len(bindings):
        return True
    return any(_binds_a_hole_twice(v) for v in form.values())


def _holds_marker(form: dict) -> bool:
    name = _only_key(form)
    return name not in ("and", "atom") or name == "and" and any(_holds_marker(f) for f in form["and"])


def _hole(i) -> str:
    if type(i) is not int or i < 0:
        raise ValueError(f"{i!r} is not the index of an argument")
    return f"{_HOLE_OPEN}{i}{_HOLE_CLOSE}"


def joined_text(atom: dict) -> str:
    """The text of atom, each hole written as the glue parses it."""
    text, holes = atom["text"], atom["holes"]
    if len(text) != len(holes) + 1:
        raise ValueError(f"an atom has one piece of text more than it has holes, not {len(text)} pieces for {len(holes)} holes")
    if any(_HOLE_OPEN in t or _HOLE_CLOSE in t for t in text):
        raise ValueError("an atom of a natural-language glue may not hold the characters U+E000 and U+E001, which stand for its holes")
    return text[0] + "".join(_hole(h) + t for h, t in zip(holes, text[1:]))


def _split(source: str) -> tuple[list[str], list[int]]:
    pieces = _HOLE.split(source)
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
        raise ValueError(f"a natural-language glue takes one argument, its language, one of {', '.join(table.PUNCTUATION[MARKERS])}")
    glue = Glue(args[0])
    def lint(r: dict) -> dict:
        why = glue.lint(field(r, "atom"), field(r, "role"))
        return {"ok": True} if why is None else {"ok": False, "why": why}

    def lint_function(r: dict) -> dict:
        why = glue.lint_function(field(r, "atom"), field(r, "role"))
        return {"ok": True} if why is None else {"ok": False, "why": why}

    requests = {
        "lint": lint,
        "lint_function": lint_function,
        "render": lambda r: {"atom": glue.render(field(r, "form"), field(r, "role"), field(r, "primed"))},
        "lift": lambda r: lift_answer(glue.lift(field(r, "atom"), field(r, "role"), r.get("markers", MARKERS)),
                                      lambda f: glue.render(f, field(r, "role"), r["atom"]["primed"])),
    }
    return request_handler(glue.language, requests, ["lift", "lint", "lint_function"],
                           lambda r: {"error": f"the {glue.language} glue provides rendering only, not {r.get('op')!r}"},
                           {"provides": ["rendering"], "markers": MARKERS, "reads": list(READS)})


def command(argv: list[str], stdin, stdout, stderr) -> int:
    """Runs python3 -m csdfbmc.nl_glue LANGUAGE [DEFS...], the command of
    the glue of LANGUAGE: csdfglue-ja and csdfglue-en. A missing or unknown
    language is a usage error, with exit 1; any DEFS is refused with exit 2,
    the glue providing rendering only, which reads no definitions; otherwise
    it answers the requests of stdin on stdout."""
    languages = list(table.PUNCTUATION[MARKERS])
    if not argv or argv[0] not in languages:
        stderr.write(f"usage: python3 -m csdfbmc.nl_glue {'|'.join(languages)}\n")
        return 1
    language, defs = argv[0], argv[1:]
    if defs:
        stderr.write(f"csdfglue-{language}: takes no DEFS, as it provides rendering only, which reads none; "
                     f"given {' '.join(defs)}\n")
        return 2
    serve(evaluator([language]), stdin, stdout)
    return 0


if __name__ == "__main__":
    import sys

    sys.exit(command(sys.argv[1:], sys.stdin, sys.stdout, sys.stderr))
