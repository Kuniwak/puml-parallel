"""The constructs a diagram's markers spell, read through its glue
(docs/NO_BUILTIN_SYNTAX.md): every atom of the diagram JSON is lifted, and
one holding a marker is replaced by the conjuncts the builtins of the same
constructs give, so that the walk and every analysis read the tree they read
of the builtins. An atom holding no marker stays an opaque atom.

A lift is used only when the glue lifts its own rendering of the form back
to the same form (Soundness); the diagram records the glue's language and marker
version whenever it holds a marker (The language of a CSDF).
"""
from __future__ import annotations

import copy
import json
from collections.abc import Mapping
from typing import Callable

from csdfbmc.model import Diagram
from csdfbmc.protocol import Client, shown_atom

# The constructs a builtin of the same name gives, by their arguments.
_BUILTINS = ("eq", "ne", "in", "notin", "update", "frame", "empty")


def lifted(doc: dict, client: Client) -> dict:
    """doc, a diagram as csdfpromote -format json prints it, with every atom
    holding a marker read as the constructs client's lift says it spells."""
    language = doc.get("language")
    renders = "rendering" in client.provides
    if language is not None and (not renders or (language.get("name"), language.get("version")) != (client.language, client.markers)):
        reads = f"marker version {client.markers}" if renders else "no markers, providing no rendering"
        raise ValueError(f"the diagram records the language {language.get('name')} {language.get('version')}, "
                         f"but the glue reads {client.language}, {reads}")
    if not renders:
        return doc
    return with_clauses(doc, _Lifter(client, language is not None).clause)


def load(path: str, client: Client) -> Diagram:
    """The diagram the JSON at path is, its markers read through client
    (lifted)."""
    with open(path, encoding="utf-8") as f:
        return Diagram.from_json(lifted(json.load(f), client))


def with_clauses(doc: dict, clause: Callable[[list, str], list]) -> dict:
    """doc with each clause, its list of conjuncts, replaced by what clause
    makes of it and its role, guard or post."""
    out = dict(doc, init_post=clause(doc["init_post"], "post"))
    out["edges"] = [dict(e, guard=clause(e["guard"], "guard"), post=clause(e["post"], "post")) for e in doc["edges"]]
    out["ends"] = [dict(x, guard=clause(x["guard"], "guard")) for x in doc["ends"]]
    return out


def atom_function(text: list[str], holes: list[int]) -> str:
    """The name of the environment function an atom of text and holes is,
    each hole as $_INDEX."""
    return text[0] + "".join(f"$_{h}" + t for h, t in zip(holes, text[1:]))


class _Lifter:
    def __init__(self, client: Client, recorded: bool):
        self.client = client
        self.recorded = recorded

    def clause(self, conjuncts: list, role: str) -> list:
        return [d for c in conjuncts for d in self.conjunct(c, role)]

    def conjunct(self, c: dict, role: str) -> list:
        if isinstance(c, dict) and c.get("kind") == "exists":
            return [dict(c, body=self.clause(c["body"], role))]
        if not (isinstance(c, dict) and c.get("kind") == "atom"):
            return [c]
        wire = {"text": c["text"], "holes": c["holes"], "primed": c["primed"]}
        form = self.client.lift(wire, role)
        if form is None:
            return [c]
        shown = shown_atom(wire)
        if not self.recorded:
            raise ValueError(f"the atom {shown} holds a marker, but the diagram records no language; record "
                             f"' CSDF-LANGUAGE {self.client.language} {self.client.markers}")
        back = self.client.render(form, role, c["primed"])
        again = self.client.lift(dict(back, primed=c["primed"]), role)
        if again != form:
            raise ValueError(f"the {self.client.language} glue lifts the atom {shown} as {json.dumps(form, ensure_ascii=False, default=repr)}, "
                             f"but lifts its own rendering of that, {shown_atom(back)}, as "
                             f"{json.dumps(again, ensure_ascii=False, default=repr)}: the glue is wrong")
        return _Conjuncts(c, shown).of(form)


class _Conjuncts:
    """The conjuncts a FORM lifted of the atom doc is, its arguments being
    the atom's."""

    def __init__(self, doc: dict, shown: str):
        self.doc = doc
        self.shown = shown

    def of(self, form: dict) -> list:
        (name, args), = form.items()
        if name == "and":
            return [d for f in args for d in self.of(f)]
        if name == "atom":
            return [self.atom(args)]
        if name in _BUILTINS:
            return [{"kind": "builtin", "op": name, "args": [self.term(t) for t in args]}]
        if name == "at":
            # One state is written as state, two or more as states, as
            # core.BuiltinDoc writes them.
            states = {"state": args[1]} if len(args) == 2 else {"states": list(args[1:])}
            return [{"kind": "builtin", "op": "at", "args": [self.term(args[0])], **states}]
        if name == "inputs":
            ins = [self.arg(i) for i in args["in"] + args["fields"]]
            return [{"kind": "builtin", "op": "inputs", "function": args["function"], "inputs": len(args["in"]), "args": ins}]
        if name == "exists":
            bound = self.arg(args["bound"])
            if bound.get("kind") != "free" or bound.get("primed", False):
                raise ValueError(f"the atom {self.shown} binds {json.dumps(bound, ensure_ascii=False)}, which is no name")
            return [{"kind": "exists", "type": args["type"], "body": bind(self.of(args["body"]), bound["name"])}]
        raise ValueError(f"the atom {self.shown} spells the construct {name}, but csdfbmc does not read the construct {name} yet")

    def arg(self, i: int) -> dict:
        return copy.deepcopy(self.doc["args"][i])

    def term(self, t: dict) -> dict:
        (kind, value), = t.items()
        if kind == "arg":
            return self.arg(value)
        if kind == "value":
            return {"kind": "lit", "value": literal_json(value)}
        raise ValueError(f"the atom {self.shown} holds a term of the glue's language, {shown_atom(value)}: "
                         f"csdfbmc does not read a term of the glue's language in a construct yet")

    def atom(self, a: dict) -> dict:
        """The atom doc of a, an atom over the lifted atom's arguments, over
        those it reads alone."""
        used = list(dict.fromkeys(a["holes"]))
        holes = [used.index(h) for h in a["holes"]]
        text = list(a["text"])
        function = atom_function(text, holes)
        return {"kind": "atom", "pieces": text, "holes": holes, "args": [self.arg(i) for i in used], "text": text,
                "primed": [self.doc["primed"][i] for i in used], "function": function}


def literal_json(value):
    """value, a literal of a lifted term, as the JSON of a literal: the inverse
    of Lit.value, which freezes it; not protocol.to_wire, whose tagged
    encoding the JSON of a literal does not use."""
    if isinstance(value, tuple):
        return [literal_json(v) for v in value]
    if isinstance(value, Mapping):
        if not all(isinstance(k, str) for k in value):
            raise ValueError(f"the literal {value!r} is a map with keys other than strings, which no literal is")
        return {k: literal_json(v) for k, v in value.items()}
    if value is None or isinstance(value, (bool, int, float, str)):
        return value
    raise ValueError(f"{value!r} is no literal")


def bind(x, name: str):
    """x, conjuncts, with the unprimed variable name bound by a new ∃ around
    them: its de Bruijn index 0, those of the binders outside shifted by one."""
    return _bind(x, name, 0)


def _bind(x, name: str, depth: int):
    """x, conjuncts or a part of one under depth binders, with the variable
    name bound by a new innermost ∃ outside them, and the bound variables of
    the binders outside it shifted past the new one."""
    if isinstance(x, list):
        return [_bind(e, name, depth) for e in x]
    if not isinstance(x, dict):
        return x
    kind = x.get("kind")
    if kind == "exists":
        return dict(x, body=_bind(x["body"], name, depth + 1))
    if kind == "bound":
        return dict(x, index=x["index"] + 1) if x["index"] >= depth else x
    if kind == "free" and x["name"] == name and not x.get("primed", False):
        return {"kind": "bound", "index": depth}
    return {k: _bind(v, name, depth) for k, v in x.items()}
