"""The table of the constructs (docs/NO_BUILTIN_SYNTAX.md, Constructs) that
every glue's markers read, csdfbmc/constructs/constructs.json, and the
punctuation of the natural languages whose templates it gives,
csdfbmc/constructs/languages.json. It holds the table only: how a glue
spells a construct is the glue's (csdfbmc.python_markers, csdfbmc.nl_glue).
"""
from __future__ import annotations

import json
import os
from dataclasses import dataclass

# The shapes of a construct's arguments: a TERM; a STRING, a name written
# as a string; a hole, an argument; holes, a tuple of them; pairs, a tuple
# of pairs of them; a FORM; bindings, the last shape of a construct, a list
# of a hole and a TERM for each binding.
ARG_TERM, ARG_STRING, ARG_HOLE, ARG_HOLES, ARG_PAIRS, ARG_FORM = "term", "string", "hole", "holes", "pairs", "form"
ARG_BINDINGS = "bindings"

DIRECTORY = os.path.join(os.path.dirname(os.path.abspath(__file__)), "constructs")
TABLE = os.path.join(DIRECTORY, "constructs.json")
LANGUAGES = os.path.join(DIRECTORY, "languages.json")


@dataclass(frozen=True)
class Construct:
    """A construct: its name in a FORM, the shapes of its arguments in
    order, and, when it takes more, the shape of the rest and how many of
    them at least, or how many of its last shapes it may leave out,
    optional, and its phrase by natural language when it does,
    omitted_templates. Its FORM holds the arguments as a list, or, given
    fields, as an object of those keys in order, an argument left out
    having no key. evaluable says whether a
    glue can evaluate it; the tools evaluate every one. term says it is a
    TERM, spelled where a TERM stands, not a FORM. spellings are its
    marker function by programming language, templates its phrase by
    natural language."""
    name: str
    term: bool
    shapes: tuple[str, ...]
    rest: str | None
    least: int
    fields: tuple[str, ...] | None
    evaluable: bool
    spellings: dict
    templates: dict
    optional: int = 0
    omitted_templates: dict | None = None


def required(c: Construct) -> int:
    """How many of c's shapes a marker may not leave out
    (constructs.Row.Required)."""
    return len(c.shapes) - c.optional


def check(c: Construct) -> None:
    """Refuses c when it may leave out shapes but has no phrase for that in
    a language it has a template in (constructs.Row.Check)."""
    for lang in c.templates if c.optional else ():
        if lang not in (c.omitted_templates or {}):
            raise ValueError(f"the construct {c.name} may leave out arguments but has no omitted template in {lang}")


def read_constructs(path: str) -> dict[str, Construct]:
    """The constructs of the table at path, by name."""
    with open(path, encoding="utf-8") as f:
        rows = json.load(f)
    table = {r["name"]: Construct(r["name"], r.get("term", False), tuple(r["shapes"]), r.get("rest"), r.get("least", 0),
                                 tuple(r["fields"]) if "fields" in r else None, r["evaluable"], dict(r["spellings"]),
                                 dict(r["templates"]), r.get("optional", 0),
                                 dict(r["omitted_templates"]) if "omitted_templates" in r else None) for r in rows}
    for c in table.values():
        check(c)
    return table


def read_languages(path: str) -> dict[str, dict[str, dict]]:
    """The punctuation of each natural language of the file at path, by
    marker version."""
    with open(path, encoding="utf-8") as f:
        return json.load(f)


CONSTRUCTS = read_constructs(TABLE)
PUNCTUATION = read_languages(LANGUAGES)


def bindings_at(c: Construct) -> int | None:
    """The index of the bindings of c, its last shape; None for none."""
    return len(c.shapes) - 1 if c.shapes and c.shapes[-1] == ARG_BINDINGS else None


def shapes(c: Construct, n: int) -> tuple[str, ...] | None:
    """The shapes of n arguments of c, None when c takes no n arguments."""
    if c.rest is None and required(c) <= n <= len(c.shapes):
        return c.shapes[:n]
    if c.rest is not None and n >= len(c.shapes) + c.least:
        return c.shapes + (c.rest,) * (n - len(c.shapes))
    return None


def arguments_of(c: Construct, arguments) -> list:
    """The arguments of c its FORM's arguments give in order: the list
    itself, or, given fields, the value of each field, an optional field
    left out ending them; a field left out before one given, or one c may
    not leave out, is refused."""
    if c.fields is None:
        return list(arguments)
    if not isinstance(arguments, dict):
        return [arguments[f] for f in c.fields]
    given = [f for f in c.fields if f in arguments]
    if given != list(c.fields[:len(given)]) or shapes(c, len(given)) is None:
        missing = next(f for f in c.fields if f not in arguments)
        raise ValueError(f"the construct {c.name} is given no '{missing}', a field it may not leave out")
    return [arguments[f] for f in given]
