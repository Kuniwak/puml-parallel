"""The diagram as csdfpromote -format json prints it (core.DiagramDoc,
version 7), with the types it declares of its variables and its channels' fields: its
clauses are formulas, a skeleton of ∧, ∃ and builtins over terms, with
atoms a glue or the environment gives the meaning of (docs/CLAUSE_DESIGN.md);
and, for a promoted diagram, the family of each map: what an instance in the
map may be (docs/PROMOTION.md).

A clause is a tuple of its conjuncts. A variable bound by ∃ is a de Bruijn
index (Bound): 0 is the nearest enclosing ∃.
"""
from __future__ import annotations

import json
import math
from dataclasses import dataclass, field

from csdfbmc.values import FrozenMap, freeze, unsigned_zero

VERSION = 7

RECEIVED, SENT = "?", "!"
TAU = "tau"


@dataclass(frozen=True)
class Free:
    """A free variable: a name of the diagram, before the step or, when
    primed, after it."""
    name: str
    primed: bool = False


@dataclass(frozen=True)
class Bound:
    index: int


@dataclass(frozen=True)
class Index:
    """The entry of map at key, m[k]."""
    map: "Term"
    key: "Term"


@dataclass(frozen=True)
class Field:
    """The field name of of, t.f."""
    of: "Term"
    name: str


@dataclass(frozen=True)
class App:
    """An environment function applied, f(t, …)."""
    fn: str
    args: tuple


@dataclass(frozen=True)
class Lit:
    """A literal (docs/CLAUSE_DESIGN.md, Literals), held as its canonical
    JSON text: two literals are one value exactly when their texts are
    equal, so 1 is not 1.0 nor true, though Python takes each pair for
    equal. Negative zero is read as zero."""
    text: str

    @property
    def value(self):
        """The value the literal is: an array a tuple, an object a
        FrozenMap."""
        return freeze(json.loads(self.text))


def literal(value) -> Lit:
    """The literal of the JSON value value, refused when it is null or holds
    a float that is not finite, which no literal is."""
    def check(v):
        if v is None:
            raise ValueError("a literal holds null, which is no value")
        if isinstance(v, float) and not math.isfinite(v):
            raise ValueError(f"a literal holds the float {v!r}, which is not finite")
        if isinstance(v, str) and any(0xD800 <= ord(c) <= 0xDFFF for c in v):
            raise ValueError(f"a literal holds {v!r}, a lone surrogate, which is no character")
        if isinstance(v, list):
            for x in v:
                check(x)
        elif isinstance(v, dict):
            for k, x in v.items():
                check(k)
                check(x)
        elif not isinstance(v, (bool, int, float, str, dict, list)):
            raise ValueError(f"a literal holds {v!r}, which is no JSON value")
    check(value)
    return Lit(json.dumps(_positive_zero(value), sort_keys=True, ensure_ascii=False, separators=(",", ":")))


def _positive_zero(v):
    """v with every negative zero in it read as zero (unsigned_zero)."""
    if isinstance(v, float):
        return unsigned_zero(v)
    if isinstance(v, list):
        return [_positive_zero(x) for x in v]
    if isinstance(v, dict):
        return {k: _positive_zero(x) for k, x in v.items()}
    return v


Term = Free | Bound | Index | Field | App | Lit


_INFIX = {"eq": "==", "ne": "!="}


def show(t) -> str:
    """A term or a clause as text for a message: a builtin @eq or @ne
    infix, any other @op(args), an atom its text with its arguments."""
    if isinstance(t, Free):
        return t.name + ("'" if t.primed else "")
    if isinstance(t, Bound):
        return f"_{t.index}"
    if isinstance(t, Index):
        return f"{show(t.map)}[{show(t.key)}]"
    if isinstance(t, Field):
        return f"{show(t.of)}.{t.name}"
    if isinstance(t, App):
        return f"{t.fn}({', '.join(show(a) for a in t.args)})"
    if isinstance(t, Lit):
        return t.text
    if isinstance(t, Builtin):
        if t.op in _INFIX:
            return f"{show(t.args[0])} {_INFIX[t.op]} {show(t.args[1])}"
        if t.op == "inputs":
            return f"@inputs({t.function} | {', '.join(map(show, t.ins))} | {', '.join(map(show, t.outs))})"
        return f"@{t.op}({', '.join([*(show(a) for a in t.args), *t.states])})"
    if isinstance(t, Exists):
        return f"@exists({t.type}) ({', '.join(show(c) for c in t.body)})"
    if isinstance(t, Atom):
        return t.text[0] + "".join(show(t.args[h]) + piece for h, piece in zip(t.holes, t.text[1:]))
    raise TypeError(f"no text for {t!r}")


@dataclass(frozen=True)
class Atom:
    """An atom as a glue receives it, text and holes and which arguments are
    values after the step; the name of the environment function it denotes;
    and the terms its arguments stand for."""
    text: tuple[str, ...]
    holes: tuple[int, ...]
    primed: tuple[bool, ...]
    function: str
    args: tuple

    @property
    def wire(self) -> dict:
        return {"text": list(self.text), "holes": list(self.holes), "primed": list(self.primed)}


@dataclass(frozen=True)
class Builtin:
    """A fact a tool states: op is the builtin's word without @, states the
    states of @at, one of which the instance is at. For @inputs, function
    is the input function and inputs how many of args, from the first, are
    its inputs; the rest are the received fields it gives
    (docs/NEXT_STATE_FUNCTIONS.md, Input functions)."""
    op: str
    args: tuple
    states: tuple = ()
    function: str = ""
    inputs: int = 0

    @property
    def ins(self) -> tuple:
        """The inputs of an @inputs: the state before the step."""
        return self.args[:self.inputs]

    @property
    def outs(self) -> tuple:
        """The fields an @inputs gives, in the order its function gives them."""
        return self.args[self.inputs:]


@dataclass(frozen=True)
class Exists:
    """∃ over the values of type, binding the bound index 0 in body."""
    type: str
    body: tuple


@dataclass(frozen=True)
class AnyValue(Exists):
    """The variable after the step var, a primed Free, takes any value of
    type (docs/NO_BUILTIN_SYNTAX.md, Posts): the ∃ over type whose body says
    var is its variable (any_value_of)."""
    var: Free


def any_value_of(var: Free, type: str) -> AnyValue:
    """The any_value of var over type."""
    return AnyValue(type, (Builtin("eq", (var, Bound(0))),), var)


Formula = Atom | Builtin | Exists | AnyValue

BUILTIN_ARITY = {"eq": 2, "ne": 2, "in": 2, "notin": 2, "empty": 1, "update": 4, "at": 1}


def root(t: Term) -> Term:
    """The term a path starts from."""
    while isinstance(t, (Index, Field)):
        t = t.map if isinstance(t, Index) else t.of
    return t


def is_primed(t: Term) -> bool:
    """Whether t is a value after the step: its root is a primed variable."""
    r = root(t)
    return isinstance(r, Free) and r.primed


def free_names(t, primed: bool | None = None, parts=frozenset()) -> set:
    """The free variables of a term or formula, those primed or not when
    primed says which; a part of a variable at any depth, f.k1.k2… or
    f["k1"]["k2"]… with every key a literal, as (f, k1, k2, …) instead when
    that is in parts, and a part of that part as it."""
    out: set = set()

    def walk(x):
        if parts and isinstance(x, (Field, Index)):
            name = literal_path(x)
            if name is not None and (primed is None or name[0].primed == primed) and (name[0].name,) + name[1] in parts:
                out.add((name[0].name,) + name[1])
                return
        if isinstance(x, Free):
            if primed is None or x.primed == primed:
                out.add(x.name)
        elif isinstance(x, Index):
            walk(x.map)
            walk(x.key)
        elif isinstance(x, Field):
            walk(x.of)
        elif isinstance(x, (App, Atom, Builtin)):
            for a in x.args:
                walk(a)
        elif isinstance(x, Exists):
            for c in x.body:
                walk(c)
        elif isinstance(x, tuple):
            for c in x:
                walk(c)
    walk(t)
    return out


def literal_parts(t) -> set:
    """The parts with literal keys t reads, f.k1.k2… or f["k1"]["k2"]… of a
    variable f at any depth, as (f, k1, k2, …): the parts free_names may
    read as parts."""
    paths = (literal_path(x) for x in terms(t) if isinstance(x, (Field, Index)))
    return {(p[0].name,) + p[1] for p in paths if p is not None}


def literal_path(t) -> tuple | None:
    """(the variable, the keys from it down) when t is a part of a variable
    at any depth with every key a literal, f.k1.k2… or f["k1"]["k2"]…;
    None otherwise."""
    keys: list = []
    while isinstance(t, (Field, Index)):
        if isinstance(t, Field):
            keys.append(t.name)
            t = t.of
        elif isinstance(t.key, Lit):
            keys.append(t.key.value)
            t = t.map
        else:
            return None
    return (t, tuple(reversed(keys))) if isinstance(t, Free) and keys else None


def names_of(reads: set) -> set:
    """The variables of what free_names gives, a part (f, k) as f."""
    return {n[0] if isinstance(n, tuple) else n for n in reads}


def terms(f):
    """Every term f holds at any depth, f a term, a conjunct or a clause;
    the conjuncts under ∃ too."""
    stack = [f]
    while stack:
        x = stack.pop()
        if isinstance(x, tuple):
            stack += list(x)
        elif isinstance(x, Exists):
            stack += list(x.body)
        elif isinstance(x, (Atom, Builtin)):
            stack += list(x.args)
        else:
            yield x
            if isinstance(x, Index):
                stack += [x.map, x.key]
            elif isinstance(x, Field):
                stack.append(x.of)
            elif isinstance(x, App):
                stack += list(x.args)


def conjuncts(clause, types: tuple = ()):
    """The conjuncts of clause but ∃, each with the types of the ∃s
    enclosing it, innermost last, after types."""
    for c in clause:
        if isinstance(c, Exists):
            yield from conjuncts(c.body, types + (c.type,))
        else:
            yield c, types


def primed_roots(f) -> set[str]:
    """The variables f names after the step, by the roots of its terms: what
    it may give a value; under ∃ too."""
    return {root(t).name for t in terms(f) if is_primed(t)}


def _fields(doc: dict, what: str, required: tuple[str, ...], optional: tuple[str, ...] = ()) -> dict:
    """doc, refused unless it has every key required and no key beyond
    those and optional: the JSON is what csdfpromote -format json writes, and nothing else
    is read."""
    if not isinstance(doc, dict):
        raise ValueError(f"{what} is {doc!r}, not an object")
    missing = [k for k in required if k not in doc]
    unknown = sorted(set(doc) - set(required) - set(optional))
    if missing or unknown:
        raise ValueError(f"{what} {doc!r} lacks {missing} or has keys it does not read, {unknown}")
    return doc


_TERMS = {"free": (("name",), ("primed",)), "bound": (("index",), ()), "index": (("map", "key"), ()),
          "field": (("of", "name"), ()), "app": (("fn", "args"), ()), "lit": (("value",), ())}
_CONJUNCTS = {"atom": (("pieces", "holes", "args", "text", "primed", "function"), ("hints",)),
              "builtin": (("op", "args"), ("state", "states", "function", "inputs")), "exists": (("type", "body"), ("hint",)),
              "any_value": (("var", "type"), ())}


def _kind(doc: dict, kinds: dict, what: str) -> str:
    kind = doc.get("kind") if isinstance(doc, dict) else None
    if kind not in kinds:
        raise ValueError(f"{what} of the kind {kind!r}, which is none of {', '.join(kinds)}")
    required, optional = kinds[kind]
    _fields(doc, f"{what} of the kind {kind}", ("kind",) + required, optional)
    return kind


def term_of(doc: dict) -> Term:
    kind = _kind(doc, _TERMS, "a term")
    if kind == "free":
        return Free(doc["name"], doc.get("primed", False))
    if kind == "bound":
        return Bound(doc["index"])
    if kind == "index":
        return Index(term_of(doc["map"]), term_of(doc["key"]))
    if kind == "field":
        return Field(term_of(doc["of"]), doc["name"])
    if kind == "lit":
        return literal(doc["value"])
    return App(doc["fn"], tuple(term_of(a) for a in doc["args"]))


def formula_of(docs: list) -> tuple:
    """The clause whose conjuncts docs are."""
    return tuple(_conjunct(d) for d in docs)


def _conjunct(doc: dict) -> Formula:
    kind = _kind(doc, _CONJUNCTS, "a conjunct")
    if kind == "atom":
        return Atom(text=tuple(doc["text"]), holes=tuple(doc["holes"]), primed=tuple(doc["primed"]),
                    function=doc["function"], args=tuple(term_of(a) for a in doc["args"]))
    if kind == "builtin":
        args = tuple(term_of(a) for a in doc["args"])
        if doc["op"] != "inputs":
            if "function" in doc or "inputs" in doc:
                raise ValueError(f"@{doc['op']} takes no function: {doc!r}")
            return Builtin(doc["op"], args, _states(doc))
        function, inputs = doc.get("function"), doc.get("inputs")
        if not isinstance(function, str) or not function or type(inputs) is not int or not 0 <= inputs < len(args):
            raise ValueError(f"@inputs of {function} gives no field, or is not an input function of its inputs and its fields: {doc!r}")
        return Builtin("inputs", args, function=function, inputs=inputs)
    if kind == "any_value":
        v = term_of(doc["var"])
        if not isinstance(v, Free) or not v.primed:
            raise ValueError(f"an any_value of {doc['var']!r}, not a variable after the step")
        return any_value_of(v, doc["type"])
    return Exists(doc["type"], formula_of(doc["body"]))


def drawn_of(docs: list) -> tuple[tuple[str, int], ...]:
    """The positions a document's "drawn" lists (core.PositionDoc): (file,
    line), in order."""
    return tuple((p["file"], p["line"]) for p in (_fields(p, "a position", ("file", "line")) for p in docs))


def where(drawn: tuple[tuple[str, int], ...]) -> str:
    """drawn as the tools name several positions (core.Where): each
    "<file>:L<line>", in order, joined by ", "."""
    return ", ".join(f"{f}:L{n}" for f, n in drawn)


def drawn_note(drawn: tuple[tuple[str, int], ...]) -> str:
    """drawn as a report notes it after an edge (core.DrawnNote): " (" +
    where + ")", or "" for an edge drawn nowhere."""
    return f" ({where(drawn)})" if drawn else ""


@dataclass(frozen=True)
class Edge:
    src: str
    dst: str
    name: str                            # the channel
    fields: tuple[tuple[str, str], ...]  # (direction, name), in the event's order
    event: str                           # the label, channel?x!y
    guard: tuple
    post: tuple
    drawn: tuple[tuple[str, int], ...]   # the positions it was drawn at: (file, line), in order

    @property
    def params(self) -> tuple[str, ...]:
        """The received fields, c?x: values the environment offers."""
        return tuple(n for d, n in self.fields if d == RECEIVED)

    @property
    def sent(self) -> tuple[str, ...]:
        """The sent fields, c!y: values the step has bound."""
        return tuple(n for d, n in self.fields if d == SENT)

    @property
    def is_tau(self) -> bool:
        return self.name == TAU

    def describe(self) -> str:
        """The edge as a message names it: its states, its event and where it
        was drawn (drawn_note)."""
        return f"{self.src} --> {self.dst} : {self.event}{drawn_note(self.drawn)}"


@dataclass(frozen=True)
class End:
    src: str
    drawn: tuple[tuple[str, int], ...]


@dataclass(frozen=True)
class Family:
    """The family of a map: an instance in it is at one of states other
    than init, the start state, which is absence, and holds the vars of
    that state as its fields, of the types types gives. key is the ID
    parameter of the promote directive, and key_type the type of the IDs
    that key the map. observes is what a clause may read of an instance,
    as its local diagram declares it, in order: (view, its states) for a
    view and (variable, None) for a variable; None when it declares
    nothing, and everything is observed. blocks are the alias of its block
    in each state of the diagram it is written in, and labels the labels of
    the local states labelled apart from their IDs, both outside the
    meaning, as the diagram's labels are."""
    init: str
    states: tuple[str, ...]
    vars: FrozenMap   # local state -> the tuple of its variables, in declaration order
    key: str
    key_type: str = ""
    types: FrozenMap = field(default_factory=lambda: FrozenMap({}))   # local variable -> its type
    observes: tuple | None = None
    blocks: FrozenMap = field(default_factory=lambda: FrozenMap({}))   # state of the diagram -> the alias of the block there
    labels: FrozenMap = field(default_factory=lambda: FrozenMap({}))   # local state -> its label


    def observation(self) -> tuple:
        """What a clause may read of an instance: observes, or, when the
        local diagram declares nothing, a view of each state but the start
        state, named after it and of it alone, and every variable."""
        if self.observes is not None:
            return self.observes
        views = tuple((s, (s,)) for s in self.states if s != self.init)
        return views + tuple((v, None) for v in self.types)

    def observed_at(self, state: str) -> frozenset:
        """The fields a clause may read of an instance at state: the
        variables of state the observation declares, every one when the
        local diagram declares nothing."""
        if self.observes is None:
            return frozenset(self.vars[state])
        declared = {name for name, states in self.observes if states is None}
        return frozenset(v for v in self.vars[state] if v in declared)


@dataclass(frozen=True)
class Seen:
    """What a clause sees of an instance at a local state: the fields it
    observes, None for all; the views it is at; every view of its family."""
    fields: frozenset | None
    at: frozenset
    views: frozenset


def family_of_state(families) -> FrozenMap:
    """The family of each local state of the families. Local states are
    unique across the families of a diagram, so a state names its family."""
    return FrozenMap((s, fam) for fam in families.values() for s in fam.states)


def observed_by_state(families) -> FrozenMap:
    """What a clause sees of an instance at each local state of the
    families (Family.observation). Local states are unique across the
    families of a diagram, so a state names its family."""
    out = {}
    for fam in families.values():
        observation = fam.observation()
        views = frozenset(name for name, states in observation if states is not None)
        for s in fam.states:
            fields = None if fam.observes is None else fam.observed_at(s)
            at = frozenset(name for name, states in observation if states is not None and s in states)
            out[s] = Seen(fields, at, views)
    return FrozenMap(out)


def _observes_of(docs, where: str) -> tuple | None:
    """The observation docs declare, each {"view", "states"} or {"var"};
    None for none."""
    if docs is None:
        return None
    if not isinstance(docs, list):
        raise ValueError(f"{where}: its observation {docs!r} is not a list")
    out = []
    for d in docs:
        if isinstance(d, dict) and "view" in d:
            _fields(d, f"{where}: a view", ("view", "states"))
            out.append((d["view"], tuple(d["states"])))
        else:
            _fields(d, f"{where}: an observed variable", ("var",))
            out.append((d["var"], None))
    return tuple(out)


def _typed_vars(docs, where: str, types: dict[str, str]) -> tuple[str, ...]:
    """The names of the variables docs declare, each {name, type}, their
    types recorded in types; a variable of two types is refused."""
    if not isinstance(docs, list):
        raise ValueError(f"{where}: the variables {docs!r} are not a list")
    names = []
    for v in docs:
        _fields(v, f"{where}: a variable", ("name", "type"))
        if not isinstance(v["type"], str) or not v["type"]:
            raise ValueError(f"{where}: the variable {v['name']} has no type")
        if types.setdefault(v["name"], v["type"]) != v["type"]:
            raise ValueError(f"{where}: the variable {v['name']} is declared of the type {types[v['name']]} and of the type {v['type']}; a variable has one type in a diagram")
        names.append(v["name"])
    return tuple(names)


def _family_of(doc: dict, held: set[str]) -> tuple[str, Family]:
    _fields(doc, "a family", ("map", "key", "key_type", "init", "states", "vars", "blocks", "labels"), ("observes",))
    m, states = doc["map"], tuple(doc["states"])
    if not isinstance(doc["key"], str) or not doc["key"]:
        raise ValueError(f"the family of {m}: no key names the IDs of its map")
    if not isinstance(doc["key_type"], str) or not doc["key_type"]:
        raise ValueError(f"the family of {m}: its IDs have no type")
    if m not in held:
        raise ValueError(f"the family of {m}: {m} is no variable of any state")
    if doc["init"] not in states:
        raise ValueError(f"the family of {m}: its start state {doc['init']} is none of its states")
    if sorted(doc["vars"]) != sorted(states):
        raise ValueError(f"the family of {m}: its variables are of the states {sorted(doc['vars'])}, not of each of its states {list(states)}")
    if doc["vars"][doc["init"]]:
        raise ValueError(f"the family of {m}: its start state {doc['init']}, which is absence, holds variables")
    types: dict[str, str] = {}
    local = {s: _typed_vars(doc["vars"][s], f"the family of {m}", types) for s in states}
    return m, Family(doc["init"], states, FrozenMap(local), doc["key"], doc["key_type"], FrozenMap(types),
                     _observes_of(doc.get("observes"), f"the family of {m}"), FrozenMap(doc["blocks"]), FrozenMap(doc["labels"]))


def _states(doc: dict) -> tuple:
    """The states of a builtin's document: its one state as state, or two
    or more as states, as core.BuiltinDoc writes them; each form is held to
    its own count."""
    if "state" in doc and "states" in doc:
        raise ValueError(f"a builtin with both a state and states: {doc!r}")
    if "state" in doc:
        if doc["state"] == "":
            raise ValueError(f"a builtin whose state is empty: {doc!r}")
        return (doc["state"],)
    if "states" in doc and len(doc["states"]) < 2:
        raise ValueError(f"a builtin with states of {len(doc['states'])}, not 2 or more: {doc!r}")
    if doc["op"] == "at" and "states" not in doc:
        raise ValueError(f"@at: no state: {doc!r}")
    return tuple(doc.get("states", ()))


def _edge_index(i: str, m: str, g: str) -> int:
    """The index of an edge the independence of the map m at the control
    state g names as i, refusing one that is no index."""
    if not i.isdigit():
        raise ValueError(f"the independence of {m} at {g} names the edge {i!r}, which is no index")
    return int(i)


def _check_at(clause: tuple, families: dict[str, Family], where: str) -> None:
    """Refuses an @at of an entry of a family's map at a state that is not
    one an instance may be at. It mirrors core.Diagram.wellFormed, which
    refuses such a diagram before it is written, for a JSON written by hand."""
    for f in clause:
        if isinstance(f, Exists):
            _check_at(f.body, families, where)
        elif isinstance(f, Builtin) and f.op == "at" and isinstance(f.args[0], Index) and isinstance(f.args[0].map, Free):
            m = f.args[0].map.name
            fam = families.get(m)
            if fam is None:
                continue
            for i, s in enumerate(f.states):
                if s in f.states[:i]:
                    raise ValueError(f"{where}: @at({m}{chr(39) if f.args[0].map.primed else ''}[…], {', '.join(f.states)}): "
                                     f"the state {s} twice")
                if s not in fam.states:
                    raise ValueError(f"{where}: @at({m}{chr(39) if f.args[0].map.primed else ''}[…], {', '.join(f.states)}), "
                                     f"but {s} is no state of the family of {m}")
                if s == fam.init:
                    raise ValueError(f"{where}: {s} is the start state of the family of {m}, which is absence; say @notin")


def input_functions(e: "Edge") -> list[Builtin]:
    """The @inputs of e's guard, in its order."""
    return [c for c in e.guard if isinstance(c, Builtin) and c.op == "inputs"]


def _check_inputs(e: "Edge") -> None:
    """Refuses an @inputs of e giving a field e sends, which another process
    sends in the composition, so that restricting it would block a sync
    (docs/NEXT_STATE_FUNCTIONS.md, Input functions); one giving a name that
    is no field of the event; and one giving a field the inputs of an input
    function read, which it is asked per value of. Two giving one field
    are joined on it."""
    given = {f.name: b.function for b in input_functions(e) for f in b.outs if isinstance(f, Free)}
    for b in input_functions(e):
        for name in sorted(free_names(b.ins) & given.keys()):
            raise ValueError(f"{e.describe()}: the inputs of the input function {b.function} read {name}, which the input function {given[name]} gives; "
                             "an input function is asked per value of the fields its inputs read")
    for b in input_functions(e):
        for f in b.outs:
            if not (isinstance(f, Free) and not f.primed):
                raise ValueError(f"{e.describe()}: the input function {b.function} gives {show(f)}, which is no field of the event")
            if f.name in e.sent:
                raise ValueError(f"{e.describe()}: the input function {b.function} gives the field {f.name} of the channel {e.name}, "
                                 "which another process sends; an input function gives only an input from the environment")
            if f.name not in e.params:
                raise ValueError(f"{e.describe()}: the input function {b.function} gives {f.name}, which is no field of the event")


@dataclass
class Diagram:
    name: str
    states: list[str]
    labels: dict[str, str]
    vars: dict[str, tuple[str, ...]]   # state -> its variables, in declaration order
    start: str
    start_post: tuple
    edges: list[Edge]
    ends: list[End]
    assumptions: list[dict]
    families: dict[str, Family] = field(default_factory=dict)   # map -> its family, for a promoted diagram
    types: dict[str, str] = field(default_factory=dict)   # state variable -> its type, as types.Parse reads it
    channels: dict[str, tuple[str, ...]] = field(default_factory=dict)   # channel -> the types of its fields
    annotations: dict[str, object] = field(default_factory=dict)   # pass -> what it found, which carries no meaning
    observes: tuple | None = None   # the diagram's own observation, as Family.observes; None when it declares none

    def removed(self) -> dict[str, list[str]]:
        """The variables each pass removed from the diagram, by the pass's
        name, as its annotation says ({"removed": [...]})."""
        return {p: list(a["removed"]) for p, a in sorted(self.annotations.items()) if isinstance(a, dict) and "removed" in a}

    def independent(self) -> dict[str, dict[str, dict[int, str]]] | None:
        """The maps whose instances move independently in each control
        state, each with the edges that move one, by their index, and the
        received field naming the instance, as the annotation of a pass says
        ({"independent": ...}, csdfirbmcshrink -por); None when none says it. Two passes
        saying it, or an edge that is no index, are refused, as by Go's
        core.Diagram.Independent."""
        out, by = None, None
        for p, a in sorted(self.annotations.items()):
            if not isinstance(a, dict) or "independent" not in a:
                continue
            if out is not None:
                raise ValueError(f"the annotations {by} and {p} both say the independence")
            out, by = {g: {m: {_edge_index(i, m, g): f for i, f in keys.items()} for m, keys in maps.items()}
                       for g, maps in a["independent"].items()}, p
        return out

    @classmethod
    def from_json(cls, d: dict) -> "Diagram":
        if not isinstance(d, dict) or d.get("version") != VERSION:
            raise ValueError(f"the diagram JSON is version {d.get('version') if isinstance(d, dict) else None!r}, but csdfirbmc reads "
                             f"version {VERSION}; write it with csdfpromote -format json of this release")
        if d.get("post_mode") != "predicate":
            raise ValueError(f"the diagram JSON records the post mode {d.get('post_mode')!r}, but csdfirbmc reads every post as a predicate; "
                             f"next-state functions are not supported yet")
        _fields(d, "the diagram", ("version", "post_mode", "name", "states", "labels", "vars", "channels", "init", "init_post", "init_drawn", "edges", "ends", "assumes", "families"),
                ("observes", "language", "annotations"))
        types: dict[str, str] = {}
        vars_ = {s: _typed_vars(d["vars"][s], f"the state {s}", types) for s in d["states"]}
        if not isinstance(d["channels"], dict) or not all(isinstance(ts, list) and all(isinstance(t, str) and t for t in ts) for ts in d["channels"].values()):
            raise ValueError(f"the channels {d['channels']!r} are not each a list of the types of its fields")
        channels = {c: tuple(ts) for c, ts in d["channels"].items()}
        edges = []
        for e in d["edges"]:
            _fields(e, "an edge", ("src", "dst", "channel", "fields", "label", "guard", "post", "drawn"))
            fields = tuple((f["dir"], f["name"]) for f in (_fields(f, "a field", ("dir", "name")) for f in e["fields"]))
            edges.append(Edge(src=e["src"], dst=e["dst"], name=e["channel"], fields=fields, event=e["label"],
                              guard=formula_of(e["guard"]), post=formula_of(e["post"]), drawn=drawn_of(e["drawn"])))
        ends = [End(x["src"], drawn_of(x["drawn"])) for x in (_fields(x, "an end edge", ("src", "drawn")) for x in d["ends"])]
        for e in edges:
            names = [n for _, n in e.fields]
            repeated = next((n for i, n in enumerate(names) if n in names[:i]), None)
            if repeated is not None:
                raise ValueError(f"{e.describe()} repeats the field {repeated}; name each field of an event once")
            if e.is_tau or not e.fields:
                continue
            if e.name not in channels:
                raise ValueError(f"{e.describe()}: the channel {e.name} carries fields, and the diagram declares no types of them")
            if len(channels[e.name]) != len(e.fields):
                raise ValueError(f"{e.describe()}: {len(e.fields)} fields, but the channel {e.name} is declared with {len(channels[e.name])}")
        for e in edges:
            _check_inputs(e)
        held = {v for vs in vars_.values() for v in vs}
        families: dict[str, Family] = {}
        for doc in d["families"]:
            m, fam = _family_of(doc, held)
            if m in families:
                raise ValueError(f"two families of {m}")
            families[m] = fam
        start_post = formula_of(d["init_post"])
        _check_at(start_post, families, "the start edge")
        for e in edges:
            for c in (e.guard, e.post):
                _check_at(c, families, f"{e.src} --> {e.dst} : {e.event}")
        return cls(name=d["name"], states=list(d["states"]), labels=dict(d["labels"]),
                   vars=vars_, start=d["init"], start_post=start_post,
                   edges=edges, ends=ends, assumptions=[_fields(a, "an assume note", ("id", "text")) for a in d["assumes"]],
                   families=families, types=types, channels=channels, annotations=dict(d.get("annotations", {})),
                   observes=_observes_of(d.get("observes"), "the diagram"))

    @classmethod
    def load(cls, path: str) -> "Diagram":
        with open(path, encoding="utf-8") as f:
            return cls.from_json(json.load(f))

    def field_type(self, e: Edge, name: str) -> str:
        """The type e's channel declares of its field name, by its position;
        an event names each field once (from_json)."""
        names = [n for _, n in e.fields]
        if name not in names:
            raise KeyError(f"{e.describe()} has no field {name!r}")
        return self.channels[e.name][names.index(name)]

    def name_types(self) -> dict[str, set[str]]:
        """Every name of a variable or a field, of the diagram or of an
        instance of a family, with the types it is declared of: one for a
        variable, and one per edge whose event names a field so."""
        out: dict[str, set[str]] = {}
        for name, t in self.types.items():
            out.setdefault(name, set()).add(t)
        for e in self.edges:
            for _, n in e.fields:
                out.setdefault(n, set()).add(self.field_type(e, n))
        for fam in self.families.values():
            for name, t in fam.types.items():
                out.setdefault(name, set()).add(t)
        return out

    def out_edges(self, sid: str) -> list[Edge]:
        return [e for e in self.edges if e.src == sid]

    def applied(self) -> dict[str, int]:
        """The environment functions the terms of the diagram apply (App),
        each with the number of its arguments. One name has one arity: a
        function applied with two, or named like an atom's function of
        other arguments, is refused."""
        clauses = [self.start_post] + [c for e in self.edges for c in (e.guard, e.post)]
        arity = {a.function: len(a.args) for a, _, _ in self.atoms()}
        applied: dict[str, int] = {}
        for t in (t for clause in clauses for t in terms(clause) if isinstance(t, App)):
            n = arity.setdefault(t.fn, len(t.args))
            if n != len(t.args):
                low, high = sorted((n, len(t.args)))
                raise ValueError(f"the function {t.fn!r} is applied with {low} and {high} arguments; one name has one arity")
            applied[t.fn] = n
        return applied

    def atoms(self) -> list[tuple[Atom, Edge | None, str]]:
        """Every atom of the diagram, with its edge (None for the start edge)
        and the role of its clause, guard or post."""
        out = []

        def walk(fs, edge, role):
            for f in fs:
                if isinstance(f, Atom):
                    out.append((f, edge, role))
                elif isinstance(f, Exists):
                    walk(f.body, edge, role)
        walk(self.start_post, None, "post")
        for e in self.edges:
            walk(e.guard, e, "guard")
            walk(e.post, e, "post")
        return out
