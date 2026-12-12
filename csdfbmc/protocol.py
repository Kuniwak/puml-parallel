"""The evaluator protocol: how the checker asks a clause language about its
atoms, independent of the language (docs/CLAUSE_DESIGN.md, P8).

A glue is a long-running process that reads one JSON request per line on its
standard input and writes one JSON answer per line on its standard output,
in order. An ATOM is {"text": [TEXT, ...], "holes": [INDEX, ...], "primed":
[BOOL, ...]}: the text without its holes, one piece more than the holes; the
argument each hole reads; and whether each argument is a value after the
step. A glue never sees a name; values come by argument index. The requests
are:

- {"op": "hello", "protocol": 3} -> {"language": NAME, "protocol": 3}, first.
  It may add "supports": [OP, ...], the optional requests below it answers.
- {"op": "guard", "atom": ATOM, "values": [[VALUE, ...], ...]}
  -> {"results": [true | false, ...]}, one per list of values.
- {"op": "post", "atom": ATOM, "values": [[VALUE, ...], ...]}, the values of
  the arguments before the step -> {"results": [[[VALUE, ...], ...], ...]}:
  per list, the lists of values after the step the atom allows, one value
  per primed argument, in order.

One request is optional, for symmetry reduction, which only the atom's
language can answer; the checker sends it only to a glue whose hello
supports it:

- {"op": "symmetric", "atom": ATOM, "params": [INDEX, ...], "maps": [INDEX,
  ...], "groups": [[ID, ...], ...]} -> {"symmetric": true}, or {"symmetric":
  false, "why": MESSAGE}: whether the atom tells apart two IDs of a group,
  which the arguments params range over and the arguments maps are keyed by.
  Optional fields say more of what may hold an ID: "fields": [NAME, ...],
  the fields of a record or an instance that may; "scalar_fields": [NAME,
  ...], those of them that may be an ID itself rather than a collection or
  a record holding one; "valued": [INDEX, ...], the maps whose values may;
  "records": [INDEX, ...], those of them whose values are records or
  collections, never an ID itself; "scalars": [INDEX, ...], the params
  that may be an ID itself. A field left out is taken at its safe side:
  every field, every field an ID, every map valued, no map of records,
  every param an ID.

Another is optional, for input functions (docs/NEXT_STATE_FUNCTIONS.md,
Input functions), which carry no atom:

- {"op": "inputs", "function": NAME, "values": [[VALUE, ...], ...]} ->
  {"results": [[[VALUE, ...], ...], ...]}: per list of values of the state
  before the step, every state variable of the edge's source in
  declaration order, the valuations of the fields the function gives, in
  the order it gives them.

Another is optional, for next-state functions (docs/NEXT_STATE_FUNCTIONS.md,
Protocol), the posts of a diagram in the post mode next-state-func:

- {"op": "transform", "post": ATOM, "values": [[VALUE, ...], ...]} ->
  {"results": [[{KEY: VALUE, ...}, ...], ...]}: per list of values of the
  arguments before the step, the records the function returns, each from
  the names of the diagram to their values after the step.

A glue may provide the service rendering (docs/NO_BUILTIN_SYNTAX.md,
docs/glues/capabilities.md): its hello adds "provides": ["evaluation",
"rendering"], "markers": VERSION, the version of the marker spellings it
renders, and "reads": [VERSION, ...], those it lifts, and it answers:

- {"op": "render", "form": FORM, "role": "guard" | "post", "primed": [BOOL,
  ...]} -> {"atom": ATOM}: the atom spelling FORM, its arguments primed as
  primed says.
- {"op": "lift", "atom": ATOM, "role": "guard" | "post"} -> {"lifted":
  FORM, "conjuncts": [ATOM, ...]} or {"lifted": null}: the constructs a
  marker, or a conjunction of markers and other atoms, spells, and the
  top-level conjuncts of FORM, each as the glue writes it (lift_answer);
  null for any other atom. The request
  may add "markers": VERSION, one of reads, the version whose markers it
  lifts, the one the glue renders when absent: the tools name the version
  the glue renders, and csdflint -rewrite the version a diagram records.

Another is optional, for a lint, which reads the atoms without values and so
without walking any state (csdflint, given a glue):

- {"op": "lint", "atom": ATOM, "role": "guard" | "post"} -> {"ok": true}, or
  {"ok": false, "why": MESSAGE}: whether the atom is one of the glue's
  language in that role, as far as the glue can tell without values.
- {"op": "lint_function", "atom": ATOM, "role": "post"} -> as lint: whether
  the atom, a next-state function, is one of the glue's language
  (docs/NEXT_STATE_FUNCTIONS.md, Delegated to the glue).

Another is optional, for selecting tests of a guard, which reads the atom
without values too (docs/GLUE_PROTOCOL.md, Boundaries):

- {"op": "boundaries", "atom": ATOM, "role": "guard" | "post"} -> {"tree":
  TREE} or {"tree": null}: the atom's truth structure, its leaves its
  conditions with values of its arguments on and just off their boundaries.

Six more are optional, for a walk run outside Python, which asks the
checks module (csdfbmc.checks) with the same requests either way: over the
glue's session, when the glue is started with the checks module
(csdfbmc.serve --checks CHECKS MODULE), or over a session of a process of
its own beside any glue (csdfbmc.serve --checks CHECKS), whose hello names
no language, since it reads no atom (csdfbmc.checks_requests). The hello
of either lists them all. They carry no atom. A BINDING is {NAME: VALUE, ...}: the ghosts
by name and the state variables before the step, and on a step the
event's parameters too, each instance of a family as the plain map of
all its fields, without its views, as csdfbmc.values.visible gives it with
nothing observed.

- {"op": "checks"} -> {"types": {TYPE: {"domain": DOMAIN, "wider":
  DOMAIN}, ...}, "symmetric": [TYPE, ...], "ghosts": [{"name": NAME,
  "initial": VALUE, "updates": {EVENT: READS, ...}}, ...], "invariants":
  [{"name": NAME, "reads": READS}, ...], "environment": {FUNCTION: true |
  false | "function" | null, ...}}, once, before the walk. A DOMAIN is the
  values of a type of TYPES: {"values": [VALUE, ...]} when it lists them,
  with "beyond": [VALUE, ...] when they are a sample (csdfbmc.values.sample),
  with "record": {FIELD: DOMAIN, ...} when they are the records of those
  parts, and {"on_demand_record": {FIELD: DOMAIN, ...}} alone when they are
  never listed. "wider", only for a type that is or is built of a sample,
  is its domain with each sample extended by the values beyond it. The
  ghosts and the invariants come in the order of the module; READS is the
  names an update or an invariant reads, sorted, or null when it takes any
  keyword, which may read every name: the walk sends it every name it binds,
  and an analysis of what the properties read (csdfbmc.checks.property_reads)
  refuses it. "environment" says how ENVIRONMENT gives each function it
  declares: a truth value or a function of its arguments.
- {"op": "checks", "data": CHECKS-DATA} -> {"types": {TYPE: DOMAIN, ...},
  "ghosts": [{"name": NAME, "initial": VALUE, "updates": {EVENT: READS,
  ...}}, ...], "invariants": [{"name": NAME, "reads": READS}, ...],
  "environment": {FUNCTION: "function", ...}}: the checks data
  (csdfbmc.checks_data) to a glue whose DEFS give its code, the types and
  the ghosts' initial values among it (docs/GLUE_PROTOCOL.md, Checks data
  and checks code), before any request of evaluation. A DOMAIN here is of
  the grammar of csdfbmc.checks_data (domain_of), the values of the type's
  function. The glue refuses a function its DEFS do not define, and then
  answers the five below with its DEFS, type_values reading the types its
  DEFS give.
- {"op": "decide", "function": FUNCTION, "values": [[VALUE, ...], ...]} ->
  {"results": [true | false, ...]}: per list of values of its
  arguments, as a glue sees them, the value ENVIRONMENT gives the function;
  a function ENVIRONMENT does not declare is an error.
- {"op": "apply", "function": FUNCTION, "values": [[VALUE, ...], ...]} ->
  {"results": [VALUE, ...]}: per list of values, the value of the function a
  term applies, each instance in it as the map of its fields.
- {"op": "ghosts", "event": EVENT, "envs": [BINDING, ...]} -> {"results":
  [[VALUE, ...], ...]}: per binding of a step of the event, the value of
  every ghost after it, in order. A binding without a ghost, or without a
  name an update of the event reads, is malformed.
- {"op": "invariants", "envs": [BINDING, ...]} -> {"results": [[NAME, ...],
  ...]}: per binding of a state, the invariants it breaks among those whose
  every name it binds, in order.
- {"op": "module_symmetric", "names": [NAME, ...], "maps": [NAME, ...],
  "groups": [[ID, ...], ...]} -> {"symmetric": true}, or {"symmetric":
  false, "why": MESSAGE}: whether the checks module tells apart two IDs of
  a group, which the names range over and the maps are keyed by, with
  "fields", "scalar_fields", "valued", "records" and "scalars" as for
  symmetric, of names, as
  --symmetry reads its source (csdfbmc.checks.LocalCode.tells_apart); code
  given no source is an error, and checks naming no function tell no IDs
  apart.

What an atom reads is its holes, which the tools know themselves, so the
protocol asks nothing about it. Which atoms are functions of the environment
is the checks module's to say (csdfbmc.environment); every other atom is
the glue's, and an atom the glue cannot read is an error it answers.

Any request may be answered with {"error": MESSAGE}. An atom must be pure
and deterministic: the checker may answer a request again from what it was
told for the same atom and the same values.

Values cross the protocol in a tagged JSON encoding, since JSON has no
tuples, sets or maps with keys other than strings: integers, finite
floats, strings, booleans and null as themselves, and {"tuple": [...]}, {"set": [...]},
{"map": [[key, value], ...]} for the containers of csdfbmc.values. An
instance of a family crosses as {"instance": {"fields": [[key, value],
...], "at": [VIEW, ...], "views": [VIEW, ...]}}: the fields its family
observes, the views it is at and every view of its family
(docs/PROMOTION.md, Observations). A glue reads it as the map of its
fields, equal to one with the same entries, and reads the views only
through at(r, VIEW, ...); its local state is not carried.
A number with a point or an exponent is a float and any other an integer,
of any size: 1 and 1.0 are two values, which a glue keeps apart
(docs/CLAUSE_DESIGN.md, Literals). NaN and the infinities, which JSON
cannot write, are no values; negative zero, which a glue may well compute
(as -x for x = 0.0), is read as zero on either side.

hello comes first and agrees on the protocol for the rest of the session: a
glue refuses a request before it and a hello asking a protocol it does not
speak. Only protocol 3 is spoken.

A glue written in Python may also be loaded in-process: a module whose
evaluator(args) returns a function from a request to its answer, with the
checker's values in place of their encoding. csdfbmc.python_glue is both.
"""
from __future__ import annotations

import importlib
import json
import math
import os
import subprocess
import weakref
from dataclasses import dataclass
from collections.abc import Mapping, Set as AbstractSet
from typing import Callable, Protocol

from csdfbmc.values import FrozenMap, FrozenSet, Instance, unsigned_zero

_TAGS = ("tuple", "set", "map")

# The protocol of atoms, the one the checker speaks.
PROTOCOL = 3


def to_wire(value):
    """value, a value of the checker's model, in the tagged encoding."""
    if value is None or isinstance(value, (bool, int, str)):
        return value
    if isinstance(value, float):
        if not math.isfinite(value):
            raise TypeError(f"{value!r} is not a value the protocol carries: a float is finite")
        return unsigned_zero(value)
    if isinstance(value, Instance):
        return {"instance": {"fields": [[to_wire(k), to_wire(v)] for k, v in value.items()],
                             "at": sorted(value._at), "views": sorted(value._views)}}
    if isinstance(value, Mapping):
        return {"map": [[to_wire(k), to_wire(v)] for k, v in value.items()]}
    if isinstance(value, tuple):
        return {"tuple": [to_wire(v) for v in value]}
    if isinstance(value, AbstractSet):
        # One order for any items, so that a set is always sent the same way.
        return {"set": sorted((to_wire(v) for v in value), key=lambda w: json.dumps(w, sort_keys=True, ensure_ascii=False))}
    raise TypeError(f"{value!r} is not a value the protocol carries: integers, finite floats, strings, booleans, null, tuples, sets and maps")


def from_wire(wire):
    """The value of the checker's model that wire encodes."""
    if wire is None or isinstance(wire, (bool, int, str)):
        return wire
    if isinstance(wire, float) and math.isfinite(wire):
        return unsigned_zero(wire)
    if isinstance(wire, dict) and wire.keys() == {"instance"}:
        r = wire["instance"]
        if (isinstance(r, dict) and r.keys() == {"fields", "at", "views"} and isinstance(r["fields"], list)
                and all(isinstance(kv, list) and len(kv) == 2 for kv in r["fields"])
                and all(isinstance(n, list) and all(isinstance(v, str) for v in n) for n in (r["at"], r["views"]))):
            return Instance(((from_wire(k), from_wire(v)) for k, v in r["fields"]), at=r["at"], views=r["views"])
    if isinstance(wire, dict) and len(wire) == 1:
        (tag, items), = wire.items()
        if tag in _TAGS and isinstance(items, list):
            if tag == "tuple":
                return tuple(from_wire(v) for v in items)
            if tag == "set":
                return FrozenSet(from_wire(v) for v in items)
            if all(isinstance(kv, list) and len(kv) == 2 for kv in items):
                return FrozenMap((from_wire(k), from_wire(v)) for k, v in items)
    raise ValueError(f"{wire!r} is not a value in the tagged encoding: a scalar, or one of {list(_TAGS) + ['instance']} as the only key")


class EvaluatorError(Exception):
    """The glue could not be started, speaks another protocol, or answered
    a request with an error."""


def _values_to_wire(values: list[list]) -> list[list]:
    return [[to_wire(v) for v in vs] for vs in values]


def _values_from_wire(values: list[list]) -> list[list]:
    return [[from_wire(v) for v in vs] for vs in values]


def _envs(request: dict, value: Callable) -> dict:
    """request with the values of each binding of "envs" mapped by value."""
    if "envs" in request:
        return dict(request, envs=[{n: value(v) for n, v in env.items()} for env in request["envs"]])
    return request


def form_values(form, value: Callable):
    """form, a FORM of render or lift, with the value of each literal TERM,
    {"value": VALUE}, mapped by value."""
    if isinstance(form, dict):
        if form.keys() == {"value"}:
            return {"value": value(form["value"])}
        return {k: form_values(v, value) for k, v in form.items()}
    if isinstance(form, list):
        return [form_values(v, value) for v in form]
    return form


def request_to_wire(request: dict) -> dict:
    if "values" in request:
        request = dict(request, values=_values_to_wire(request["values"]))
    if "form" in request:
        request = dict(request, form=form_values(request["form"], to_wire))
    return _envs(request, to_wire)


def request_from_wire(request: dict) -> dict:
    if "values" in request:
        request = dict(request, values=_values_from_wire(request["values"]))
    if "form" in request:
        request = dict(request, form=form_values(request["form"], from_wire))
    return _envs(request, from_wire)


def _domain(domain: dict, value: Callable) -> dict:
    """A domain of the checks request with its values mapped by value."""
    out = dict(domain)
    for key in ("values", "beyond"):
        if key in out:
            out[key] = [value(v) for v in out[key]]
    for key in ("record", "on_demand_record"):
        if key in out:
            out[key] = {k: _domain(d, value) for k, d in out[key].items()}
    return out


def _checks(answer: dict, value: Callable) -> dict:
    """An answer to checks with its values mapped by value."""
    types = {t: {k: _domain(d, value) for k, d in entry.items()} for t, entry in answer["types"].items()}
    ghosts = [dict(g, initial=value(g["initial"])) for g in answer["ghosts"]]
    return dict(answer, types=types, ghosts=ghosts)


def _answer(request: dict, answer: dict, value: Callable) -> dict:
    """answer to request with its values mapped by value: the results of a
    post and of ghosts are lists of values, those of apply values, and an
    answer to checks holds values in its types and ghosts, of the checks
    data in its ghosts alone: its types are DOMAINs, in the encoding
    already (csdfbmc.checks_data.domain_of)."""
    op = request.get("op")
    if "error" in answer:
        return answer
    if op in ("post", "inputs") and "results" in answer:
        return dict(answer, results=[[[value(v) for v in vs] for vs in r] for r in answer["results"]])
    if op == "ghosts" and "results" in answer:
        return dict(answer, results=[[value(v) for v in vs] for vs in answer["results"]])
    if op == "apply" and "results" in answer:
        return dict(answer, results=[value(v) for v in answer["results"]])
    if op == "checks" and "data" in request and "ghosts" in answer:
        return dict(answer, ghosts=[dict(g, initial=value(g["initial"])) if "initial" in g else g for g in answer["ghosts"]])
    if op == "checks" and "types" in answer:
        return _checks(answer, value)
    if op == "lift" and answer.get("lifted") is not None:
        return dict(answer, lifted=form_values(answer["lifted"], value))
    return answer


def answer_to_wire(request: dict, answer: dict) -> dict:
    """answer to request in the tagged encoding."""
    return _answer(request, answer, to_wire)


def answer_from_wire(request: dict, answer: dict) -> dict:
    return _answer(request, answer, from_wire)


# Handle: what a glue is to the checker, a function from a request to its
# answer, with the checker's values in place of their encoding.
Handle = Callable[[dict], dict]

AtomSymmetric = Callable[[dict, list[int], list[int], list[list[str]], dict], "str | None"]


def NO_SYMMETRIC(atom: dict, params: list[int], maps: list[int], groups: list[list[str]], holding: dict) -> str | None:
    """The symmetric of a glue that does not answer it: atom_handler leaves it
    out of hello's supports and refuses the request."""
    raise EvaluatorError("this glue does not answer symmetric")


AtomLint = Callable[[dict, str], "str | None"]


def NO_LINT(atom: dict, role: str) -> str | None:
    """The lint of a glue that does not answer it: atom_handler leaves it out
    of hello's supports and refuses the request."""
    raise EvaluatorError("this glue does not answer lint")


def NO_LINT_FUNCTION(atom: dict, role: str) -> str | None:
    """The lint_function of a glue that does not answer it: atom_handler
    leaves it out of hello's supports and refuses the request."""
    raise EvaluatorError("this glue does not answer lint_function")


InputFunction = Callable[[str, list], list[list]]


def NO_INPUTS(function: str, values: list) -> list[list]:
    """The inputs of a glue that does not answer it: atom_handler leaves it
    out of hello's supports and refuses the request."""
    raise EvaluatorError("this glue does not answer inputs")


AtomBoundaries = Callable[[dict, str], "dict | None"]


def NO_BOUNDARIES(atom: dict, role: str) -> dict | None:
    """The boundaries of a glue that does not answer it: atom_handler leaves
    it out of hello's supports and refuses the request."""
    raise EvaluatorError("this glue does not answer boundaries")


def leaves(tree: dict | None) -> list[dict]:
    """The leaf objects of a TREE of boundaries, left to right; none of
    null, the tree of an atom the glue does not read."""
    if tree is None:
        return []
    if "leaf" in tree:
        return [tree["leaf"]]
    if "not" in tree:
        return leaves(tree["not"])
    (children,) = tree.values()
    return [leaf for child in children for leaf in leaves(child)]


# Request: one request a Handle answers, from the request to its answer.
Request = Callable[[dict], dict]


class MalformedRequest(Exception):
    """A request lacks a field its op needs, or holds one of another shape."""


def field(request: dict, name: str):
    """The field name of request, or MalformedRequest when it has none."""
    if name not in request:
        raise MalformedRequest(f"a request {request.get('op')!r} carries {name!r}")
    return request[name]


def request_handler(language: str | None, requests: Mapping[str, Request], supports: list[str],
                    unknown: Request, greeting: Mapping) -> Handle:
    """The Handle that answers hello and then each op of requests by its
    Request, and any other op by unknown. hello names language, unless it
    is None, adds greeting, and lists supports, unless it is empty; a
    request before it is refused. What a Request raises is its answer: a
    MalformedRequest as the request's fault, anything else as what
    evaluating it raised."""
    greeted: list[bool] = []

    def handle(request: dict) -> dict:
        op = request.get("op")
        try:
            if op == "hello":
                if request.get("protocol") != PROTOCOL:
                    return {"error": f"this glue speaks protocol {PROTOCOL}, not {request.get('protocol', 1)!r}"}
                greeted[:] = [True]
                hello = ({} if language is None else {"language": language}) | {"protocol": PROTOCOL} | dict(greeting)
                return dict(hello, supports=list(supports)) if supports else hello
            if not greeted:
                return {"error": "say hello first: the protocol is agreed on by hello"}
            return requests.get(op, unknown)(request)
        except MalformedRequest as e:
            return {"error": f"malformed request: {e}"}
        except Exception as e:  # what evaluating raised is the answer, reported with it
            return {"error": f"{type(e).__name__}: {e}"}
    return handle


@dataclass(frozen=True)
class Rendering:
    """The service rendering of a glue (docs/NO_BUILTIN_SYNTAX.md): render(form,
    role, primed) spells a FORM as an ATOM, whose arguments are primed as
    primed says; lift(atom, role) is the FORM a marker, or a conjunction of
    markers and other atoms, spells, None for any other atom. markers is the
    version of the spellings it renders, reads those it lifts."""
    render: Callable[[dict, str, list], dict]
    lift: Callable[[dict, str], "dict | None"]
    markers: str
    reads: tuple[str, ...]


def lift_answer(lifted: "dict | None", render: Callable[[dict], dict]) -> dict:
    """The answer to lift of a FORM lifted, None for an atom kept opaque:
    with its conjuncts (docs/NO_BUILTIN_SYNTAX.md, Requests), the top-level
    conjuncts of the form, nested and flattened, in order, each an ATOM as
    the glue writes it: an inner atom as it is, any other by render."""
    if lifted is None:
        return {"lifted": None}
    return {"lifted": lifted, "conjuncts": [f["atom"] if "atom" in f else render(f) for f in conjuncts_of(lifted)]}


def conjuncts_of(form: dict) -> list[dict]:
    """The top-level conjuncts of a FORM, those of a nested and in their
    place; a FORM that is no and is its one conjunct."""
    if "and" not in form:
        return [form]
    return [c for f in form["and"] for c in conjuncts_of(f)]


# The rendering of a glue that does not provide rendering: atom_handler
# leaves it out of hello and refuses render and lift.
NO_RENDERING = None


MESSAGES = os.path.join(os.path.dirname(os.path.abspath(__file__)), "messages", "messages.json")
"""The texts the glues give alike, in every language a glue is written in
(csdfbmc/messages)."""

with open(MESSAGES, encoding="utf-8") as _f:
    WHY_READS_AFTER_STEP = json.load(_f)["why_reads_after_step"]


def read_after_step(atom: dict) -> str | None:
    """Why the atom, a next-state function, is refused for its primed
    holes, which read a value after the step that it returns instead; None
    when it has none. lint_function checks it before the atom
    (docs/NEXT_STATE_FUNCTIONS.md, Delegated to the glue)."""
    if True in atom["primed"]:
        return WHY_READS_AFTER_STEP
    return None


def atom_handler(language: str, *, guard: Callable[[dict, list], bool], post: Callable[[dict, list], list[list]],
                 symmetric: AtomSymmetric, lint: AtomLint, lint_function: AtomLint, inputs: InputFunction, rendering: "Rendering | None",
                 boundaries: AtomBoundaries) -> Handle:
    """The Handle of a glue: guard(atom, values) and post(atom, values)
    evaluate an atom under one list of values of its arguments,
    symmetric(atom, params, maps, groups) answers what symmetry reduction
    asks, or is NO_SYMMETRIC, lint(atom, role) says why the atom is not
    of the language in the role, None when it is, or is NO_LINT,
    lint_function(atom, role) says so of a next-state function, or is
    NO_LINT_FUNCTION, and
    inputs(function, values) gives the valuations an input function
    returns of one list of values, or is NO_INPUTS, and boundaries(atom,
    role) is the TREE of the atom's conditions and their boundary points
    for selecting tests (docs/GLUE_PROTOCOL.md, Boundaries), None when it
    gives none, or is NO_BOUNDARIES. With rendering, the
    glue provides rendering too: its hello says so with the marker versions,
    and it answers render and lift. hello comes first, and a request before
    it is refused."""
    def with_atom(answer: Request) -> Request:
        def checked(request: dict) -> dict:
            field(request, "atom")
            return answer(request)
        return checked

    def symmetric_request(r: dict) -> dict:
        why = symmetric(field(r, "atom"), field(r, "params"), field(r, "maps"), field(r, "groups"),
                        {k: r[k] for k in HOLDING if k in r})
        return {"symmetric": True} if why is None else {"symmetric": False, "why": why}

    def lint_request(r: dict) -> dict:
        why = lint(field(r, "atom"), field(r, "role"))
        return {"ok": True} if why is None else {"ok": False, "why": why}

    def lint_function_request(r: dict) -> dict:
        why = lint_function(field(r, "atom"), field(r, "role"))
        return {"ok": True} if why is None else {"ok": False, "why": why}

    def boundaries_request(r: dict) -> dict:
        return {"tree": boundaries(field(r, "atom"), field(r, "role"))}

    requests: dict[str, Request] = {
        "guard": lambda r: {"results": [guard(field(r, "atom"), vs) for vs in field(r, "values")]},
        "post": lambda r: {"results": [post(field(r, "atom"), vs) for vs in field(r, "values")]},
    }
    supports = []
    for op, request, given, none in (("symmetric", symmetric_request, symmetric, NO_SYMMETRIC), ("lint", lint_request, lint, NO_LINT),
                                     ("lint_function", lint_function_request, lint_function, NO_LINT_FUNCTION),
                                     ("boundaries", boundaries_request, boundaries, NO_BOUNDARIES)):
        if given is not none:
            requests[op] = request
            supports.append(op)
    handled = {op: with_atom(r) for op, r in requests.items()}
    if inputs is not NO_INPUTS:
        handled["inputs"] = lambda r: {"results": [inputs(field(r, "function"), vs) for vs in field(r, "values")]}
        supports.append("inputs")
    greeting = {}
    if rendering is not NO_RENDERING:
        handled["render"] = lambda r: {"atom": rendering.render(field(r, "form"), field(r, "role"), field(r, "primed"))}
        handled["lift"] = with_atom(lambda r: lift_answer(rendering.lift(r["atom"], field(r, "role")),
                                                          lambda f: rendering.render(f, field(r, "role"), r["atom"]["primed"])))
        supports.append("lift")
        greeting = {"provides": ["evaluation", "rendering"], "markers": rendering.markers, "reads": list(rendering.reads)}
    return request_handler(language, handled, supports,
                           with_atom(lambda r: {"error": f"protocol {PROTOCOL} has no request {r.get('op')!r}"}), greeting)


def combined(first: Handle, second: Handle) -> Handle:
    """The Handle of two that answer one session together: hello goes to
    both, and names the language of first, listing what each supports,
    each op once; a
    request goes to second when its hello lists the op, else to first,
    and is refused unless both hellos succeeded."""
    routed: set[str] = set()
    greeted: list[bool] = []

    def handle(request: dict) -> dict:
        if request.get("op") != "hello":
            if not greeted:
                return {"error": "say hello first: the protocol is agreed on by hello"}
            return (second if request.get("op") in routed else first)(request)
        greeted.clear()
        answers = [first(request), second(request)]
        for answer in answers:
            if "error" in answer:
                return answer
        greeted[:] = [True]
        routed.clear()
        routed.update(answers[1].get("supports", []))
        supports = list(dict.fromkeys(list(answers[0].get("supports", [])) + list(answers[1].get("supports", []))))
        return dict(answers[0], supports=supports) if supports else answers[0]
    return handle


def serve(handle: Handle, stdin, stdout) -> None:
    """Answers the requests read from stdin, one JSON line each, with
    handle, and writes each answer as one JSON line to stdout. A glue
    written in Python runs this as its main loop."""
    for line in stdin:
        if not line.strip():
            continue
        try:
            request = json.loads(line)
            if not isinstance(request, dict):
                raise ValueError(f"a request is a JSON object, not {request!r}")
            answer = answer_to_wire(request, handle(request_from_wire(request)))
        except Exception as e:  # every line gets an answer, so the checker is never left waiting
            answer = {"error": f"{type(e).__name__}: {e}"}
        stdout.write(json.dumps(answer, ensure_ascii=False) + "\n")
        stdout.flush()


# The glue commands of this process, for kill_commands.
_commands: weakref.WeakSet[CommandTransport] = weakref.WeakSet()


def kill_commands() -> None:
    """Kills every glue command this process runs, without waiting."""
    for command in list(_commands):
        command.kill()


class CommandTransport:
    """The Handle of a glue run as a command, speaking JSON lines on its
    standard input and output."""

    def __init__(self, argv: list[str], *, cwd: str | None = None, env: dict | None = None):
        try:
            # A process group of its own: a signal sent to the checker's
            # group, as timeout and a terminal send it, stops the checker,
            # which kills the glue if it is cut in the middle of a request
            # and else closes it; the glue ends when its input does.
            self._proc = subprocess.Popen(argv, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
                                          encoding="utf-8", bufsize=1, cwd=cwd, env=env, process_group=0)
        except OSError as e:
            raise EvaluatorError(f"cannot start the glue {argv!r}: {e}") from e
        self._argv = argv
        # What cut a request in two, after which the glue is killed.
        self._cut: str | None = None
        _commands.add(self)

    def kill(self) -> None:
        """Kills the glue, without waiting for it: what ends a process at
        once (csdfbmc.parallel._ended) leaves no glue behind."""
        if self._proc.poll() is None:
            self._proc.kill()

    def __call__(self, request: dict) -> dict:
        op = request.get("op")
        if self._cut is not None:
            raise EvaluatorError(f"the glue {self._argv!r} was killed in the middle of a request, cut by {self._cut}")
        try:
            self._proc.stdin.write(json.dumps(request_to_wire(request), ensure_ascii=False) + "\n")
            self._proc.stdin.flush()
            line = self._proc.stdout.readline()
        except (OSError, ValueError) as e:
            raise EvaluatorError(f"the glue {self._argv!r} stopped: {e}") from e
        except BaseException as e:
            # Cut between the request and its answer, as by a signal
            # (csdfbmc.stopping): the answer would go to the next request,
            # so there is none, and the glue is not waited for.
            self._cut = type(e).__name__
            self._proc.kill()
            raise
        if not line:
            raise EvaluatorError(f"the glue {self._argv!r} stopped without answering {op}")
        try:
            return answer_from_wire(request, json.loads(line))
        except ValueError as e:
            raise EvaluatorError(f"the glue {self._argv!r} answered {op} with {line.strip()!r}: {e}") from e

    def close(self) -> None:
        try:
            self._proc.stdin.close()
        except OSError:
            pass  # the glue stopped already; its end of the pipe is gone
        if self._proc.poll() is None:
            try:
                self._proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                self._proc.kill()
                self._proc.wait()
        self._proc.stdout.close()


def module_handle(name: str, args: list[str]) -> Handle:
    """The Handle a Python module's evaluator(args) returns, in-process."""
    try:
        module = importlib.import_module(name)
    except ImportError as e:
        raise EvaluatorError(f"cannot import the glue module {name!r}: {e}") from e
    if not callable(getattr(module, "evaluator", None)):
        raise EvaluatorError(f"the glue module {name!r} defines no evaluator(args) function")
    return module.evaluator(args)


# The optional fields of a symmetric or module_symmetric request that say
# what may hold an ID: the fields that may, the maps whose values may, and
# the params (or names) that may be an ID itself.
HOLDING = ("fields", "scalar_fields", "valued", "records", "scalars")


class ClientLike(Protocol):
    """What the checker needs of a glue: Client, and the decorators that
    wrap one."""
    language: str
    supports: frozenset[str]

    def guard(self, atom: dict, values: list[list]) -> list[bool]: ...
    def post(self, atom: dict, values: list[list]) -> list[list[list]]: ...
    def symmetric(self, atom: dict, params: list[int], maps: list[int], groups: list[list[str]], holding: dict) -> str | None: ...
    def inputs(self, function: str, values: list[list]) -> list[list[list]]: ...
    def close(self) -> None: ...


def answers(client: ClientLike, op: str) -> bool:
    """Whether the glue behind client answers the optional request op, as
    its hello said."""
    return op in client.supports


def NO_CLOSE() -> None:
    """The close of a glue that holds nothing to release, such as one
    loaded in-process."""


class Client:
    """The checker's side of the protocol over a Handle: atoms and the values
    of their arguments by index, an error answer raised as EvaluatorError.
    It says hello first and refuses a glue that answers with another
    protocol, closing the glue if hello fails."""

    def __init__(self, handle: Handle, close: Callable[[], None]):
        self._handle = handle
        self._close = close
        try:
            answer = handle({"op": "hello", "protocol": PROTOCOL})
            if not isinstance(answer, dict) or answer.get("protocol") != PROTOCOL:
                raise EvaluatorError(f"the glue answered hello with {answer!r}; csdfirbmc reads atoms through protocol {PROTOCOL}")
            if not isinstance(answer.get("language"), str) or not answer["language"]:
                raise EvaluatorError(f"the glue's hello names no language: {answer!r}")
            self.language = answer["language"]
            supports = answer.get("supports", [])
            if not isinstance(supports, list) or not all(isinstance(op, str) for op in supports):
                raise EvaluatorError(f"the glue's hello says it supports {supports!r}, not a list of requests")
            self.supports = frozenset(supports)
            self.provides, self.markers, self.reads = _rendering(answer)
        except EvaluatorError:
            close()
            raise

    def _request(self, request: dict) -> dict:
        answer = self._handle(request)
        if not isinstance(answer, dict):
            raise self._malformed(request, answer, "an answer is an object")
        if "error" in answer:
            if not isinstance(answer["error"], str):
                raise self._malformed(request, answer, "an error is a message")
            raise EvaluatorError(f"the {self.language} glue answered {request.get('op')} of {_asked_of(request)}: {answer['error']}")
        return answer

    def _malformed(self, request: dict, answer, why: str) -> EvaluatorError:
        return EvaluatorError(f"the {self.language} glue answered {request.get('op')} of {_asked_of(request)} with {answer!r}: {why}")

    def _results(self, op: str, atom: dict, values: list[list]) -> list:
        request = {"op": op, "atom": atom, "values": values}
        answer = self._request(request)
        results = answer.get("results")
        if not isinstance(results, list) or len(results) != len(values):
            raise self._malformed(request, answer, f"want one result per list of values, {len(values)} in all")
        return results

    def guard(self, atom: dict, values: list[list]) -> list[bool]:
        results = self._results("guard", atom, values)
        if not all(isinstance(r, bool) for r in results):
            raise self._malformed({"op": "guard", "atom": atom}, results, "a guard is a truth value")
        return results

    def post(self, atom: dict, values: list[list]) -> list[list[list]]:
        """Per list of values before the step, the lists of values after it
        the atom allows, of its primed arguments in order."""
        results = self._results("post", atom, values)
        if not all(isinstance(r, list) and all(isinstance(a, list) for a in r) for r in results):
            raise self._malformed({"op": "post", "atom": atom}, results, "a post is a list of lists of values per list of values")
        return results

    def symmetric(self, atom: dict, params: list[int], maps: list[int], groups: list[list[str]], holding: dict) -> str | None:
        """How the atom tells two IDs of a group apart, or None when it does
        not; params and maps are indices of its arguments."""
        request = {"op": "symmetric", "atom": atom, "params": params, "maps": maps, "groups": groups, **holding}
        if "symmetric" not in self.supports:
            raise EvaluatorError(f"the {self.language} glue does not answer symmetric, which was asked of the atom {shown_atom(atom)}")
        answer = self._request(request)
        if answer.get("symmetric") is True:
            return None
        if answer.get("symmetric") is not False or not isinstance(answer.get("why"), str):
            raise self._malformed(request, answer, "symmetric is true, or false with a why")
        return answer["why"]

    def inputs(self, function: str, values: list[list]) -> list[list[list]]:
        """Per list of values of the state before the step, the valuations
        the input function returns of the fields it gives."""
        if "inputs" not in self.supports:
            raise EvaluatorError(f"the {self.language} glue does not answer inputs, which the input function {function} needs")
        request = {"op": "inputs", "function": function, "values": values}
        answer = self._request(request)
        results = answer.get("results")
        if not isinstance(results, list) or len(results) != len(values):
            raise self._malformed(request, answer, f"want one result per list of values, {len(values)} in all")
        if not all(isinstance(r, list) and all(isinstance(v, list) for v in r) for r in results):
            raise self._malformed(request, answer, "an input function gives a list of valuations, each a list of values, per list of values")
        return results

    def checks(self, data: dict) -> dict:
        """What the glue answers of the checks data, whose code its DEFS
        give: the types and the ghosts' initial values, what each update of
        a ghost and each invariant reads, and the functions of the
        environment it gives."""
        request = {"op": "checks", "data": data}
        if "checks" not in self.supports:
            raise EvaluatorError(f"the {self.language} glue does not answer checks, which the code of the checks data needs")
        answer = self._request(request)
        if not _checks_answer(answer):
            raise self._malformed(request, answer, "checks answers types, {TYPE: DOMAIN}, ghosts, each {\"name\": NAME, \"initial\": VALUE, "
                                  "\"updates\": {EVENT: READS}}, invariants, "
                                  "each {\"name\": NAME, \"reads\": READS}, and environment, {FUNCTION: \"function\"}, "
                                  "READS a list of names or null")
        return answer

    def _checks_results(self, request: dict, n: int) -> list:
        answer = self._request(request)
        results = answer.get("results")
        if not isinstance(results, list) or len(results) != n:
            raise self._malformed(request, answer, f"want one result per list of values or binding, {n} in all")
        return results

    def decide(self, function: str, values: list[list]) -> list:
        """Per list of values of its arguments, the truth value the code of
        the checks data gives the function of the environment."""
        return self._checks_results({"op": "decide", "function": function, "values": values}, len(values))

    def apply(self, function: str, values: list[list]) -> list:
        """Per list of values of its arguments, the value of the function of
        the environment a term applies."""
        return self._checks_results({"op": "apply", "function": function, "values": values}, len(values))

    def ghosts(self, event: str, envs: list[dict]) -> list[list]:
        """Per binding of a step of event, the value of every ghost after it."""
        return self._checks_results({"op": "ghosts", "event": event, "envs": envs}, len(envs))

    def invariants(self, envs: list[dict]) -> list[list[str]]:
        """Per binding of a state, the invariants it breaks."""
        return self._checks_results({"op": "invariants", "envs": envs}, len(envs))

    def module_symmetric(self, names: list[str], maps: list[str], groups: list[list[str]], holding: dict) -> str | None:
        """How the code of the checks data tells two IDs of a group apart,
        or None when it does not."""
        request = {"op": "module_symmetric", "names": names, "maps": maps, "groups": groups, **holding}
        answer = self._request(request)
        if answer.get("symmetric") is True:
            return None
        if answer.get("symmetric") is not False or not isinstance(answer.get("why"), str):
            raise self._malformed(request, answer, "module_symmetric is true, or false with a why")
        return answer["why"]

    def render(self, form: dict, role: str, primed: list[bool]) -> dict:
        """The atom the glue spells form as, a FORM over arguments primed as
        primed says, in role."""
        request = {"op": "render", "form": form, "role": role, "primed": primed}
        self._rendering("render")
        answer = self._request(request)
        atom = answer.get("atom")
        if not (isinstance(atom, dict) and isinstance(atom.get("text"), list) and isinstance(atom.get("holes"), list)
                and all(isinstance(t, str) for t in atom["text"]) and all(type(h) is int for h in atom["holes"])
                and len(atom["text"]) == len(atom["holes"]) + 1):
            raise self._malformed(request, answer, "an atom has one piece of text more than holes, each an argument")
        return atom

    def lift(self, atom: dict, role: str) -> dict | None:
        """The FORM the glue reads atom, in role, as: the constructs its
        markers spell; None when it holds no marker."""
        request = {"op": "lift", "atom": atom, "role": role}
        self._rendering("lift")
        answer = self._request(request)
        lifted = answer.get("lifted")
        if lifted is not None and not isinstance(lifted, dict):
            raise self._malformed(request, answer, "a form is an object or null")
        return lifted

    def _rendering(self, op: str) -> None:
        if "rendering" not in self.provides:
            raise EvaluatorError(f"the {self.language} glue does not provide rendering, which {op} needs")

    def close(self) -> None:
        self._close()

    def __enter__(self):
        return self

    def __exit__(self, *exc) -> None:
        self.close()


def _reads(reads) -> bool:
    return reads is None or isinstance(reads, list) and all(isinstance(n, str) for n in reads)


def _checks_answer(answer: dict) -> bool:
    """Whether answer is of the shape of an answer to checks carrying the
    checks data."""
    types, ghosts, invariants, environment = answer.get("types"), answer.get("ghosts"), answer.get("invariants"), answer.get("environment")
    return (isinstance(types, dict) and isinstance(ghosts, list) and isinstance(invariants, list) and isinstance(environment, dict)
            and all(isinstance(g, dict) and g.keys() == {"name", "initial", "updates"} and isinstance(g["name"], str)
                    and isinstance(g["updates"], dict) and all(_reads(r) for r in g["updates"].values()) for g in ghosts)
            and all(isinstance(i, dict) and i.keys() == {"name", "reads"} and isinstance(i["name"], str) and _reads(i["reads"])
                    for i in invariants)
            and all(v == "function" for v in environment.values()))


def _rendering(hello: dict) -> tuple[frozenset[str], str | None, tuple[str, ...]]:
    """What hello says of the services the glue provides, ["evaluation"]
    when it says nothing, and, of rendering, the marker version it renders
    and those it reads (docs/NO_BUILTIN_SYNTAX.md, The language of a CSDF)."""
    provides = hello.get("provides", ["evaluation"])
    if not isinstance(provides, list) or not all(isinstance(s, str) for s in provides):
        raise EvaluatorError(f"the glue's hello says it provides {provides!r}, not a list of services")
    if "rendering" not in provides:
        return frozenset(provides), None, ()
    markers, reads = hello.get("markers"), hello.get("reads", [])
    if not isinstance(markers, str) or not markers:
        raise EvaluatorError(f"the glue's hello provides rendering but renders no marker version: {hello!r}")
    if not isinstance(reads, list) or not all(isinstance(v, str) for v in reads) or markers not in reads:
        raise EvaluatorError(f"the glue's hello reads the marker versions {reads!r}, and so does not read the version {markers} it renders")
    return frozenset(provides), markers, tuple(reads)


def _asked_of(request: dict) -> str:
    """What request asks about, as a message names it: its atom, its form,
    or its function."""
    if "atom" in request:
        return f"the atom {shown_atom(request['atom'])}"
    if "form" in request:
        return f"the form {json.dumps(form_values(request['form'], to_wire), ensure_ascii=False)}"
    return f"the function {request.get('function')}"


def atom_of(text: list[str], holes: list[int], primed: list[bool]) -> dict:
    """The ATOM of the pieces text, the holes between them reading the
    arguments holes says, the arguments primed as primed says; refused when
    a hole reads an argument beyond them."""
    if any(not 0 <= h < len(primed) for h in holes):
        raise ValueError(f"the form reads an argument beyond the {len(primed)} primed says")
    return {"text": text, "holes": holes, "primed": list(primed)}


def atom_text(atom: dict, hole: Callable[[int], str]) -> str:
    """The text of atom with each hole written as hole(i), i the index of
    the argument it reads."""
    text = atom["text"]
    return text[0] + "".join(hole(h) + t for h, t in zip(atom["holes"], text[1:]))


def shown_atom(atom: dict) -> str:
    """An atom as a message shows it, its holes as $0, $1, … by argument."""
    return repr(atom_text(atom, lambda i: f"${i}")) if atom.get("text") else repr(atom)


def start_command(argv: list[str], *, cwd: str | None = None, env: dict | None = None) -> Client:
    """A Client of the glue run as the command argv."""
    transport = CommandTransport(argv, cwd=cwd, env=env)
    return Client(transport, transport.close)


def start_module(name: str, args: list[str]) -> Client:
    """A Client of the glue a Python module's evaluator(args) returns, in-process."""
    return Client(module_handle(name, args), NO_CLOSE)


class Validating:
    """A Client whose post answers are checked against the atom: each gives
    exactly one value per primed argument."""

    def __init__(self, inner: ClientLike):
        self.inner = inner
        self.language = inner.language
        self.supports = inner.supports

    def guard(self, atom: dict, values: list[list]) -> list[bool]:
        return self.inner.guard(atom, values)

    def post(self, atom: dict, values: list[list]) -> list[list[list]]:
        results = self.inner.post(atom, values)
        want = sum(atom["primed"])
        for result in results:
            for after in result:
                if len(after) != want:
                    raise EvaluatorError(f"the {self.language} glue answered the post atom {shown_atom(atom)} with {after!r}, "
                                         f"which does not give {want} value after the step, one per primed argument")
        return results

    def symmetric(self, atom: dict, params: list[int], maps: list[int], groups: list[list[str]], holding: dict) -> str | None:
        return self.inner.symmetric(atom, params, maps, groups, holding)

    def inputs(self, function: str, values: list[list]) -> list[list[list]]:
        return self.inner.inputs(function, values)

    def close(self) -> None:
        self.inner.close()


def checked(client: ClientLike) -> ClientLike:
    """client as a walk asks it: each answer checked."""
    return Validating(client)
