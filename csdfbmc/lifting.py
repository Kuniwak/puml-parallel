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
import re
import unicodedata
from collections.abc import Mapping
from typing import Callable

from csdfbmc.construct_table import CONSTRUCTS
from csdfbmc.model import Diagram
from csdfbmc.protocol import Client, shown_atom
from csdfbmc.values import freeze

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


def marked(doc: dict, client: Client) -> dict:
    """doc with every builtin and ∃ of its clauses spelled as a marker atom
    by client's render, recording client's language: what lifted reads
    back as doc."""
    if "rendering" not in client.provides:
        raise ValueError(f"the {client.language} glue does not provide rendering, which spelling markers needs")
    taken: set[str] = set()
    with_clauses(doc, lambda clause, role: taken.update(_free_names(clause), _text_words(clause)) or clause)
    return dict(with_clauses(doc, _Marker(client, taken).clause), language={"name": client.language, "version": client.markers})


class _Marker:
    def __init__(self, client: Client, taken: set[str]):
        self.client = client
        self.taken = taken
        self.binders: set[str] = set()

    def clause(self, conjuncts: list, role: str) -> list:
        return [c if c["kind"] == "atom" else self.marker(c, role) for c in conjuncts]

    def marker(self, conjunct: dict, role: str) -> dict:
        args: list = []
        form = self.form(conjunct, args, [])
        primed = [_is_primed(a) for a in args]
        a = self.client.render(_with_primed(form, primed), role, primed)
        # Each binder is written as its bound hole ?name.
        args = [{"kind": "free", "name": _BOUND + t["name"]} if t.get("kind") == "free" and t["name"] in self.binders else t
                for t in args]
        atom = {"kind": "atom", "pieces": a["text"], "holes": a["holes"], "args": args, "text": a["text"], "primed": primed,
                "function": atom_function(a["text"], a["holes"])}
        return uncut_bound_holes([atom], "")[0]

    def form(self, c: dict, args: list, names: list) -> dict:
        """The FORM of the conjunct c, its terms the arguments args gathers,
        names the names given the bound variables, innermost first."""
        if c["kind"] == "atom":
            return {"atom": {"text": c["text"], "holes": [_index(named(c["args"][h], names), args) for h in c["holes"]], "primed": []}}
        if c["kind"] == "exists":
            name = self.fresh()
            self.binders.add(name)
            body = [self.form(b, args, [name] + names) for b in c["body"]]
            return {"exists": {"type": c["type"], "bound": _index({"kind": "free", "name": name}, args),
                               "body": body[0] if len(body) == 1 else {"and": body}}}
        op = c["op"]
        if op == "inputs":
            ins = [_index(named(t, names), args) for t in c["args"]]
            return {"inputs": {"function": c["function"], "in": ins[:c["inputs"]], "fields": ins[c["inputs"]:]}}
        terms = [_term_form(t, args, names) for t in c["args"]]
        if op == "at":
            return {"at": terms + list(c.get("states") or [c["state"]])}
        return {op: terms}

    def fresh(self) -> str:
        """A name no clause of the diagram reads nor writes as a word of
        its text, for a bound variable, by the rule of csdf/clause.Fresh;
        the tree names no ∃'s variable, so every one is after csdf_bound."""
        name = _fresh(self.taken, "csdf_bound")
        self.taken.add(name)
        return name


def _fresh(avoid: set[str], hint: str) -> str:
    """hint, or else the first of hint2, hint3, ... (hint_2, ... after a
    hint ending in a digit) not in avoid, as csdf/clause.Fresh names."""
    if hint not in avoid:
        return hint
    sep = "_" if hint[-1:].isdecimal() else ""
    n = 2
    while f"{hint}{sep}{n}" in avoid:
        n += 1
    return f"{hint}{sep}{n}"


def _text_words(x) -> set[str]:
    """Every run of identifier characters of the text of the atoms of x."""
    if isinstance(x, list):
        return set().union(*(_text_words(e) for e in x)) if x else set()
    if not isinstance(x, dict):
        return set()
    if x.get("kind") == "atom":
        return {w for piece in x["text"] for w in re.findall(r"[^\W]+", piece)}
    return set().union(*(_text_words(v) for v in x.values())) if x else set()


def _term_form(t: dict, args: list, names: list) -> dict:
    """The TERM of t: a literal as a value, an access as an index or a field
    of the TERMs it is made of, any other term as its argument among args."""
    if t["kind"] == "lit":
        return {"value": freeze(t["value"])}
    # The tree's keys are the evaluator's own and fixed (csdfbmc.model); the
    # FORM's come from the table of the constructs.
    if t["kind"] == "index":
        m, k = CONSTRUCTS["index"].fields
        return {"index": {m: _term_form(t["map"], args, names), k: _term_form(t["key"], args, names)}}
    if t["kind"] == "field":
        of, name = CONSTRUCTS["field"].fields
        return {"field": {of: _term_form(t["of"], args, names), name: t["name"]}}
    return {"arg": _index(named(t, names), args)}


def named(t, names: list):
    """t with each bound variable named by names, innermost first: the
    inverse of bind."""
    if isinstance(t, list):
        return [named(e, names) for e in t]
    if not isinstance(t, dict):
        return t
    if t.get("kind") == "bound":
        return {"kind": "free", "name": names[t["index"]]}
    return {k: named(v, names) for k, v in t.items()}


def _free_names(x) -> set[str]:
    if isinstance(x, list):
        return set().union(*(_free_names(e) for e in x)) if x else set()
    if not isinstance(x, dict):
        return set()
    found = {x["name"]} if x.get("kind") == "free" else set()
    return found.union(*(_free_names(v) for v in x.values()))


def _index(t: dict, args: list) -> int:
    if t not in args:
        args.append(t)
    return args.index(t)


def _is_primed(t: dict) -> bool:
    while t["kind"] in ("index", "field"):
        t = t["map"] if t["kind"] == "index" else t["of"]
    return t["kind"] == "free" and t.get("primed", False)


def _with_primed(form, primed: list):
    """form with each atom in it over arguments primed as primed says."""
    if isinstance(form, dict):
        if set(form) == {"atom"}:
            return {"atom": dict(form["atom"], primed=primed)}
        return {k: _with_primed(v, primed) for k, v in form.items()}
    if isinstance(form, list):
        return [_with_primed(v, primed) for v in form]
    return form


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
        c, form = self.lift(c, role)
        wire = {"text": c["text"], "holes": c["holes"], "primed": c["primed"]}
        if form is None:
            return [c]
        shown = shown_atom(wire)
        if not self.recorded and not _holds_construct(form):
            # A diagram recording no language is read as written.
            return [c]
        if not self.recorded:
            raise ValueError(f"the atom {shown} holds a marker, but the diagram records no language; record "
                             f"' CSDF-LANGUAGE {self.client.language} {self.client.markers}")
        back = self.client.render(form, role, c["primed"])
        again = self.client.lift(dict(back, primed=c["primed"], **({"bound": c["bound"]} if "bound" in c else {})), role)
        if again != form:
            raise ValueError(f"the {self.client.language} glue lifts the atom {shown} as {json.dumps(form, ensure_ascii=False, default=repr)}, "
                             f"but lifts its own rendering of that, {shown_atom(back)}, as "
                             f"{json.dumps(again, ensure_ascii=False, default=repr)}: the glue is wrong")
        return uncut_bound_holes(_Conjuncts(c, shown).of(form), shown)

    def lift(self, c: dict, role: str) -> tuple[dict, dict | None]:
        """The atom c as lifted, its candidate bound holes cut, and the form
        the glue lifts of it (docs/NO_BUILTIN_SYNTAX.md, Holes): those of
        the names an exists binds, cut again alone, so that every other
        ?name reaches the glue as the text it is."""
        def wire(a):
            w = {"text": a["text"], "holes": a["holes"], "primed": a["primed"]}
            return dict(w, bound=a["bound"]) if "bound" in a else w
        cut = cut_bound_holes(c, every_name)
        if len(cut["args"]) == len(c["args"]):
            return c, self.client.lift(wire(c), role)
        form = self.client.lift(wire(cut), role)
        if form is None:
            return c, None
        names = _bound_names(form, cut["args"])
        cut = cut_bound_holes(c, names.__contains__)
        form = self.client.lift(wire(cut), role)
        if form is None:
            return cut, None
        again = _bound_names(form, cut["args"])
        if again != names:
            raise ValueError(f"the {self.client.language} glue binds {sorted(names)} in the atom {shown_atom(wire(c))}, "
                             f"but {sorted(again)} once only those are cut: the glue is wrong")
        return cut, form


# The sigil of a bound hole ?name; a candidate is the free variable of its
# name after the sigil, a name no variable of a clause has.
_BOUND = "?"


def every_name(name: str) -> bool:
    """Says to cut every name, as cut_bound_holes is asked to."""
    return True


def cut_bound_holes(c: dict, cut: Callable[[str], bool]) -> dict:
    """The atom c with every ?name of its text that cut says to cut cut as
    a candidate bound hole, as csdf/clause.CutBoundHoles does: read by
    the rule of $name, a prime after it a candidate of its own."""
    args, primed, bound = list(c["args"]), list(c["primed"]), [False] * len(c["args"])
    text, holes = [""], []
    for i, piece in enumerate(c["text"]):
        if i:
            holes.append(c["holes"][i - 1])
            text.append("")
        j = 0
        while j < len(piece):
            if piece[j] != _BOUND or j + 1 >= len(piece) or not _starts_name(piece[j + 1]):
                text[-1] += piece[j]
                j += 1
                continue
            k = j + 1
            while k < len(piece) and _continues_name(piece[k]):
                k += 1
            name, prime = piece[j + 1:k], k < len(piece) and piece[k] == "'"
            end = k + 1 if prime else k
            if not cut(name):
                text[-1] += piece[j:end]
                j = end
                continue
            t = {"kind": "free", "name": _BOUND + name, **({"primed": True} if prime else {})}
            if t not in args:
                args.append(t)
                primed.append(prime)
                bound.append(True)
            holes.append(args.index(t))
            text.append("")
            j = end
    return dict(c, text=text, pieces=text, holes=holes, args=args, primed=primed, bound=bound,
                function=atom_function(text, holes))


def _starts_name(ch: str) -> bool:
    """Whether ch may start a name: as csdf/clause's startsHoleName, an
    identifier character but a decimal digit (Unicode category Nd)."""
    return _continues_name(ch) and unicodedata.category(ch) != "Nd"


def _continues_name(ch: str) -> bool:
    """Whether ch may continue a name: as csdf/ident.IsRune, a Unicode
    letter (category L), a number (category N) or _."""
    return unicodedata.category(ch)[0] in ("L", "N") or ch == "_"


def _candidate(t) -> tuple[str, bool] | None:
    """The name of the candidate bound hole t and whether it is primed."""
    if isinstance(t, dict) and t.get("kind") == "free" and t["name"].startswith(_BOUND):
        return t["name"][len(_BOUND):], t.get("primed", False)
    return None


def _bound_names(form, args: list) -> set:
    """The names of the candidate bound holes among args an exists of form
    binds."""
    found = set()
    if isinstance(form, dict):
        if set(form) == {"exists"} and isinstance(form["exists"].get("bound"), int) and form["exists"]["bound"] < len(args):
            got = _candidate(args[form["exists"]["bound"]])
            if got is not None and not got[1]:
                found.add(got[0])
        for v in form.values():
            found |= _bound_names(v, args)
    elif isinstance(form, list):
        for v in form:
            found |= _bound_names(v, args)
    return found


def uncut_bound_holes(conjuncts: list, shown: str, binding: list | None = None) -> list:
    """conjuncts, under exists binding the names binding, with every
    candidate bound hole of no name binding holds written back as its text
    ?name or ?name', as csdf/clause.UncutBoundHoles does; a candidate of a
    bound name is kept for its exists to bind. A candidate a builtin reads
    of no bound name is an error, and so is a primed candidate of a bound
    name: a bound variable has no value after the step."""
    binding = binding or []

    def refuse_after(got):
        if got[1] and got[0] in binding:
            raise ValueError(f"the atom {shown}: {_BOUND}{got[0]}' is bound by an exists, which has no value after the step")

    out = []
    for c in conjuncts:
        if c["kind"] == "exists":
            out.append(dict(c, body=uncut_bound_holes(c["body"], shown, binding)))
        elif c["kind"] == "builtin":
            for a in c["args"]:
                got = _candidate(_root(a))
                if got is not None:
                    refuse_after(got)
                    if got[0] not in binding:
                        raise ValueError(f"the atom {shown}: {_BOUND}{got[0]} is bound by no exists")
            out.append(c)
        elif c["kind"] == "atom" and any(_candidate(a) for a in c["args"]):
            text, holes, used = [c["text"][0]], [], []
            for h, t in zip(c["holes"], c["text"][1:]):
                got = _candidate(c["args"][h])
                if got is not None:
                    refuse_after(got)
                    if got[0] not in binding:
                        text[-1] += _BOUND + got[0] + ("'" if got[1] else "") + t
                        continue
                if h not in used:
                    used.append(h)
                holes.append(used.index(h))
                text.append(t)
            out.append(dict(c, text=text, pieces=text, holes=holes, args=[c["args"][h] for h in used],
                            primed=[c["primed"][h] for h in used], function=atom_function(text, holes)))
        else:
            out.append(c)
    return out


def _root(t):
    """The term an access t is of, t itself when it is none."""
    while isinstance(t, dict) and t.get("kind") in ("index", "field"):
        t = t["map"] if t["kind"] == "index" else t["of"]
    return t


def _holds_construct(form: dict) -> bool:
    """Whether form holds a construct other than and: a marker."""
    (name, args), = form.items()
    return name != "atom" and (name != "and" or any(_holds_construct(f) for f in args))


class _Conjuncts:
    """The conjuncts a FORM lifted of the atom doc is, its arguments being
    the atom's."""

    def __init__(self, doc: dict, shown: str):
        self.doc = doc
        self.shown = shown
        # The names the exists around the FORM read bind, outermost first.
        self.binding: list[str] = []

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
            got = _candidate(bound)
            if got is None or got[1]:
                raise ValueError(f"the atom {self.shown} binds {json.dumps(bound, ensure_ascii=False)}, which is no bound hole ?name")
            self.binding.append(got[0])
            body = self.of(args["body"])
            self.binding.pop()
            body = uncut_bound_holes(body, self.shown, self.binding + [got[0]])
            return [{"kind": "exists", "type": args["type"], "body": bind(body, bound["name"])}]
        if name == "let":
            return self.let(args)
        if name == "any_value":
            var_key, type_key = CONSTRUCTS["any_value"].fields
            v = self.arg(args[var_key])
            if v.get("kind") != "free" or not v.get("primed", False):
                raise ValueError(f"the atom {self.shown} spells any_value of {json.dumps(v, ensure_ascii=False)}, not a variable after the step")
            return [{"kind": "any_value", "var": v, "type": args[type_key]}]
        raise ValueError(f"the atom {self.shown} spells the construct {name}, but csdfirbmc does not read the construct {name} yet")

    def let(self, args: dict) -> list:
        """The body of the let args with each of its bound holes replaced
        by its TERM at once (docs/NO_BUILTIN_SYNTAX.md, Constructs)."""
        body_key, bindings_key = CONSTRUCTS["let"].fields
        bound = {}
        for b in args[bindings_key]:
            v = self.arg(b["hole"])
            if v.get("kind") != "free":
                raise ValueError(f"the atom {self.shown} binds {json.dumps(v, ensure_ascii=False)}, which is no hole")
            key = (v["name"], v.get("primed", False))
            if key in bound:
                raise ValueError(f"the atom {self.shown} binds the hole {v['name']} twice")
            bound[key] = self.term(b["term"])
        return [let_in(c, bound) for c in self.of(args[body_key])]

    def arg(self, i: int) -> dict:
        return copy.deepcopy(self.doc["args"][i])

    def term(self, t: dict) -> dict:
        (kind, value), = t.items()
        if kind == "arg":
            return self.arg(value)
        if kind == "value":
            return {"kind": "lit", "value": literal_json(value)}
        # The keys of the FORM's object come from the table of the
        # constructs; those of the tree ("map", "key", "of", "name") are the
        # evaluator's own and fixed (csdfbmc.model).
        if kind == "index":
            m, k = CONSTRUCTS["index"].fields
            return {"kind": "index", "map": self.term(value[m]), "key": self.term(value[k])}
        if kind == "field":
            of, name = CONSTRUCTS["field"].fields
            return {"kind": "field", "of": self.term(value[of]), "name": value[name]}
        raise ValueError(f"the atom {self.shown} holds a term of the glue's language, {shown_atom(value)}: "
                         f"csdfirbmc does not read a term of the glue's language in a construct yet")

    def atom(self, a: dict) -> dict:
        """The atom doc of a, an atom over the lifted atom's arguments, over
        those it reads alone."""
        used = list(dict.fromkeys(a["holes"]))
        holes = [used.index(h) for h in a["holes"]]
        text = list(a["text"])
        function = atom_function(text, holes)
        return {"kind": "atom", "pieces": text, "holes": holes, "args": [self.arg(i) for i in used], "text": text,
                "primed": [self.doc["primed"][i] for i in used], "function": function}


def let_in(x, bound: dict, depth: int = 0):
    """x, a conjunct or a part of one under depth binders, with each free
    variable bound replaces, by its name and priming, replaced by its term
    at once, the term's bound variables shifted past those binders; an
    atom's arguments read again as one where two became the same."""
    if isinstance(x, list):
        return [let_in(e, bound, depth) for e in x]
    if not isinstance(x, dict):
        return x
    kind = x.get("kind")
    if kind == "free":
        t = bound.get((x["name"], x.get("primed", False)))
        return _shifted(t, depth) if t is not None else x
    if kind == "exists":
        return dict(x, body=let_in(x["body"], bound, depth + 1))
    if kind == "atom":
        replaced = [let_in(a, bound, depth) for a in x["args"]]
        args = [a for k, a in enumerate(replaced) if a not in replaced[:k]]
        holes = [args.index(replaced[h]) for h in x["holes"]]
        return dict(x, holes=holes, args=args, primed=[_is_primed(a) for a in args],
                    function=atom_function(x["text"], holes))
    return {k: let_in(v, bound, depth) for k, v in x.items()}


def _shifted(t, depth: int):
    """t with each of its bound variables shifted past depth binders."""
    if isinstance(t, list):
        return [_shifted(e, depth) for e in t]
    if not isinstance(t, dict):
        return t
    if t.get("kind") == "bound":
        return dict(t, index=t["index"] + depth)
    return {k: _shifted(v, depth) for k, v in t.items()}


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
