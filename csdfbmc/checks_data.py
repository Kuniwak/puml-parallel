"""The checks data (docs/GLUE_PROTOCOL.md, Checks data and checks code):
the checks of a walk as one JSON file of no language, its functions named
and given by the glue's DEFS.

    {"csdf-checks": 2,
     "types": {TYPE: FUNCTION, ...},
     "symmetric": [TYPE, ...],
     "ghosts": [{"name": NAME, "initial": FUNCTION, "updates": {EVENT: FUNCTION, ...}}, ...],
     "invariants": [{"name": NAME, "holds": FUNCTION}, ...],
     "environment": {ATOM-FUNCTION: true | false | {"decide": FUNCTION} | {"apply": FUNCTION}, ...}}

A type's FUNCTION gives its values, built by csdfbmc.values, and a
ghost's initial one its initial value, each of no parameter: the data
holds no value. The glue answers the checks request with each type as a
DOMAIN (domain_of), read back by domains:

    DOMAIN = {"values": [VALUE, ...]}
           | {"sample": {"values": [VALUE, ...], "beyond": DOMAIN}}
           | {"record": [{"name": FIELD, "domain": DOMAIN}, ...]}
           | {"on_demand_record": [{"name": FIELD, "domain": DOMAIN}, ...]}
           | {"partial_map": {"keys": DOMAIN, "values": DOMAIN, "size": N | null}}
           | {"type": TYPE}

A VALUE is written as the evaluator protocol writes it (csdfbmc.protocol).
checks_of reads the data as Checks, each FUNCTION it names given by code:
the glue's DEFS in the glue (csdfbmc.checks_requests.checks_code_handle),
and the answers of the glue in the walk (checks_through).
"""
from __future__ import annotations

import dataclasses
import json
from typing import Callable

from csdfbmc.checks import ANY, NO_CODE, Checks, Reads, local, module_checks
from csdfbmc.protocol import from_wire, to_wire
from csdfbmc.values import OnDemandRecord, PartialMaps, Sample, freeze, on_demand_record, partial_map, record, record_parts, sample

# The version of the schema this reader reads.
VERSION = 2

_KEYS = ("csdf-checks", "types", "symmetric", "ghosts", "invariants", "environment")

# Where a FUNCTION is named: ("type", TYPE), ("initial", NAME),
# ("ghost", NAME, EVENT), ("invariant", NAME), ("decide", ATOM-FUNCTION)
# or ("apply", ATOM-FUNCTION).
Where = tuple

# Functions gives what FUNCTION names where the data names it: of a type,
# its values, of an initial, the value, else a Python function of the DEFS
# or what the walk knows of it.
Functions = Callable[[str, Where], object]


# The byte order mark an editor may write before UTF-8 text.
_UTF8_BOM = b"\xef\xbb\xbf"


def looks_like_json(raw: bytes) -> bool:
    """Whether raw is JSON rather than a checks module: UTF-8 text that is
    an object after a byte order mark and Unicode whitespace, as
    csdf/coreio.LooksLikeJSON tells a diagram's JSON from its text (str.strip
    also strips the separators U+001C to U+001F, which no text before a
    checks module or its data holds)."""
    try:
        text = raw.removeprefix(_UTF8_BOM).decode("utf-8")
    except UnicodeDecodeError:
        return False
    return text.strip().startswith("{")


def _constant(name: str):
    raise ValueError(f"{name} is no JSON number; JSON has no NaN or infinities")


def _object(pairs: list) -> dict:
    out: dict = {}
    for k, v in pairs:
        if k in out:
            raise ValueError(f"the key {k!r} twice in one object")
        out[k] = v
    return out


def _json(text: str):
    """The JSON value text is, read as Go reads it but stricter where Go
    would keep the last of a key given twice: NaN, the infinities and a key
    twice in one object are refused."""
    return json.loads(text, parse_constant=_constant, object_pairs_hook=_object)


@dataclasses.dataclass(frozen=True)
class ChecksData:
    """The checks data read: the JSON object, as the checks request carries
    it, the FUNCTIONs it names, in the order it names them, each once, and
    of them those of its code: the updates, the invariants and the
    functions of the environment, not the types and the initial values."""
    doc: dict
    functions: tuple[str, ...]
    code: tuple[str, ...]


# The kinds of Where whose FUNCTION gives a value, not code.
_VALUES = ("type", "initial")


def read(doc) -> ChecksData:
    """The checks data doc is, read through, refused when malformed."""
    named: list[tuple[str, Where]] = []
    _tables(doc, lambda f, where: named.append((f, where)))
    return ChecksData(doc, tuple(dict.fromkeys(f for f, _ in named)), tuple(dict.fromkeys(f for f, w in named if w[0] not in _VALUES)))


def parse(raw: bytes, path: str) -> ChecksData:
    """The checks data the bytes raw of the file at path are."""
    try:
        doc = _json(raw.removeprefix(_UTF8_BOM).decode("utf-8"))
    except (UnicodeDecodeError, ValueError) as e:
        raise ValueError(f"{path}: the checks data is JSON: {e}") from e
    return read(doc)


def load(path: str) -> ChecksData:
    """The checks data of the JSON file at path."""
    with open(path, "rb") as f:
        return parse(f.read(), path)


def load_checks_file(path: str, client) -> Checks:
    """The checks of the file at path, read once: the checks data when it
    looks like JSON (looks_like_json), its code asked of the glue client
    (checks_through), else the checks module (csdfbmc.checks.module_checks),
    whose types no glue reads: a type_values of the glue is refused."""
    with open(path, "rb") as f:
        raw = f.read()
    if looks_like_json(raw):
        return checks_through(parse(raw, path), client)
    return module_checks(path, raw.decode("utf-8"))


def _no_functions(function: str, where: Where) -> Callable:
    raise ValueError(f"the checks data names the function {function!r}, and nothing gives its code; give it in the DEFS of a glue")


# NO_FUNCTIONS gives no function: data read with it names none.
NO_FUNCTIONS: Functions = _no_functions


def _check_keys(data) -> None:
    if not isinstance(data, dict):
        raise ValueError(f"the checks data is a JSON object, not {data!r}")
    unknown = [k for k in data if k not in _KEYS]
    if unknown:
        raise ValueError(f"the checks data has the unknown keys {', '.join(map(repr, unknown))}; it has {', '.join(map(repr, _KEYS))}")
    if "csdf-checks" not in data:
        raise ValueError("the checks data says its version by 'csdf-checks'")
    if type(data["csdf-checks"]) is not int or data["csdf-checks"] != VERSION:
        raise ValueError(f"the checks data is of csdf-checks {data['csdf-checks']!r}, and this tool reads {VERSION}")
    if not isinstance(data.get("types"), dict):
        raise ValueError("the checks data gives 'types', an object of a type -> the FUNCTION giving its values")


def _fields(fields, what: str, resolve: Callable[[str], object]) -> dict:
    if not isinstance(fields, list) or not all(isinstance(f, dict) and f.keys() == {"name", "domain"} and isinstance(f["name"], str)
                                               for f in fields):
        raise ValueError(f"{what} lists its fields as [{{\"name\": FIELD, \"domain\": DOMAIN}}, ...]")
    names = [f["name"] for f in fields]
    if len(set(names)) != len(names):
        raise ValueError(f"{what} names a field twice")
    return {f["name"]: domain(f["domain"], f"{what}'s field {f['name']!r}", resolve) for f in fields}


def _values(values, what: str) -> list:
    if not isinstance(values, list):
        raise ValueError(f"{what} lists its values as [VALUE, ...]")
    return [freeze(from_wire(v)) for v in values]


def domain(d, what: str, resolve: Callable[[str], object]):
    """The values of a type DOMAIN gives, as csdfbmc.values builds them, a
    reference to a type given by resolve; what says where it is, for an
    error."""
    if not isinstance(d, dict) or len(d) != 1:
        raise ValueError(f"{what} is not a DOMAIN: {{\"values\": ...}}, {{\"sample\": ...}}, {{\"record\": ...}}, "
                         f"{{\"on_demand_record\": ...}}, {{\"partial_map\": ...}} or {{\"type\": TYPE}}")
    (kind, body), = d.items()
    if kind == "values":
        return _values(body, what)
    if kind == "type":
        if not isinstance(body, str):
            raise ValueError(f"{what} refers to a type by its name, not {body!r}")
        return resolve(body)
    if kind == "sample":
        if not isinstance(body, dict) or body.keys() != {"values", "beyond"}:
            raise ValueError(f"{what} is a sample of {{\"values\": [VALUE, ...], \"beyond\": DOMAIN}}")
        return sample(_values(body["values"], what), domain(body["beyond"], f"{what}'s beyond", resolve))
    if kind == "record":
        return record(**_fields(body, what, resolve))
    if kind == "on_demand_record":
        return on_demand_record(**_fields(body, what, resolve))
    if kind == "partial_map":
        if not isinstance(body, dict) or body.keys() != {"keys", "values", "size"}:
            raise ValueError(f"{what} is a partial_map of {{\"keys\": DOMAIN, \"values\": DOMAIN, \"size\": N | null}}")
        size = body["size"]
        if size is not None and (not isinstance(size, int) or isinstance(size, bool) or size < 0):
            raise ValueError(f"{what}'s size is a natural number or null, not {size!r}")
        return partial_map(domain(body["keys"], f"{what}'s keys", resolve), domain(body["values"], f"{what}'s values", resolve), size)
    return domain(None, what, resolve)


def domains(types) -> dict:
    """The values of each type of types, a type -> its DOMAIN, as the glue
    answers the checks request: a reference to a type resolved to the same
    values, a cycle of them refused."""
    if not isinstance(types, dict):
        raise ValueError(f"the glue answered checks with the types {types!r}, not an object of a type -> its DOMAIN")
    if ANY in types:
        raise ValueError(f"the glue answered checks with {ANY!r}, the type that constrains nothing, which has no values")
    built: dict = {}
    building: list[str] = []

    def resolve(name: str):
        """The values of the type name, the same values wherever it is
        referred to."""
        if name not in types:
            raise ValueError(f"a DOMAIN refers to the type {name!r}, but there is no type {name!r} among the types")
        if name in building:
            cycle = building[building.index(name):] + [name]
            raise ValueError(f"the types refer to themselves in a cycle: {' -> '.join(map(repr, cycle))}")
        if name not in built:
            building.append(name)
            built[name] = domain(types[name], f"the type {name!r}", resolve)
            building.pop()
        return built[name]
    return {t: resolve(t) for t in types}


def _wire_values(values) -> list:
    return [to_wire(freeze(v)) for v in values]


def domain_of(values) -> dict:
    """The DOMAIN of the values of a type, built by csdfbmc.values, as the
    glue answers the checks request: what domain reads back as the same
    values."""
    if isinstance(values, Sample):
        return {"sample": {"values": _wire_values(values), "beyond": {"values": _wire_values(values.beyond)}}}
    if isinstance(values, PartialMaps):
        return {"partial_map": {"keys": domain_of(values.parts["keys"]), "values": domain_of(values.parts["values"]), "size": values.max_size}}
    parts = record_parts(values)
    if parts is not None:
        kind = "on_demand_record" if isinstance(values, OnDemandRecord) else "record"
        return {kind: [{"name": n, "domain": domain_of(vs)} for n, vs in parts.items()]}
    if isinstance(values, (str, bytes, dict)) or not hasattr(values, "__iter__"):
        raise ValueError(f"{values!r} are no values of a type: a tuple of them, sample, record, on_demand_record or partial_map")
    return {"values": _wire_values(values)}


def _types(data: dict, code: Functions) -> dict:
    types = data["types"]
    if ANY in types:
        raise ValueError(f"the checks data's types declare {ANY!r}, the type that constrains nothing, which has no values")
    return {t: code(_function(f, f"the type {t!r}"), ("type", t)) for t, f in types.items()}


def _symmetric(data: dict) -> tuple[str, ...]:
    symmetric = data.get("symmetric", [])
    if not isinstance(symmetric, list) or not all(isinstance(t, str) for t in symmetric):
        raise ValueError("the checks data's symmetric lists the names of types")
    return tuple(sorted(symmetric))


def _function(name, what: str) -> str:
    if not isinstance(name, str):
        raise ValueError(f"{what} is named by the name of a function of the DEFS, not {name!r}")
    return name


def _ghosts(data: dict, code: Functions) -> dict:
    ghosts = data.get("ghosts", [])
    if not isinstance(ghosts, list):
        raise ValueError("the checks data's ghosts are a list")
    out = {}
    for g in ghosts:
        if not isinstance(g, dict) or g.keys() != {"name", "initial", "updates"} or not isinstance(g["name"], str):
            raise ValueError(f"a ghost is {{\"name\": NAME, \"initial\": FUNCTION, \"updates\": {{EVENT: FUNCTION, ...}}}}, not {g!r}")
        name, updates = g["name"], g["updates"]
        if name in out:
            raise ValueError(f"the checks data names the ghost {name!r} twice")
        if not isinstance(updates, dict):
            raise ValueError(f"the updates of the ghost {name!r} are an object of an event -> FUNCTION")
        out[name] = (code(_function(g["initial"], f"the initial value of the ghost {name!r}"), ("initial", name)),
                     {e: code(_function(f, f"the update of the ghost {name!r} on {e}"), ("ghost", name, e)) for e, f in updates.items()})
    return out


def _invariants(data: dict, code: Functions) -> dict:
    invariants = data.get("invariants", [])
    if not isinstance(invariants, list):
        raise ValueError("the checks data's invariants are a list")
    out = {}
    for i in invariants:
        if not isinstance(i, dict) or i.keys() != {"name", "holds"} or not isinstance(i["name"], str):
            raise ValueError(f"an invariant is {{\"name\": NAME, \"holds\": FUNCTION}}, not {i!r}")
        if i["name"] in out:
            raise ValueError(f"the checks data names the invariant {i['name']!r} twice")
        out[i["name"]] = code(_function(i["holds"], f"the invariant {i['name']!r}"), ("invariant", i["name"]))
    return out


def _given(name: str, given, code: Functions):
    if given is None:
        raise ValueError(f"the checks data's environment gives {name!r} null; give it "
                         "true, false, {\"decide\": FUNCTION} or {\"apply\": FUNCTION}, or define it in the DEFS of the glue and leave the key out")
    if isinstance(given, bool):
        return given
    if isinstance(given, dict) and len(given) == 1 and next(iter(given)) in ("decide", "apply"):
        (how, function), = given.items()
        return code(_function(function, f"the function of the environment {name!r}"), (how, name))
    raise ValueError(f"the checks data's environment gives {name!r} the value {given!r}; give true, false, "
                     "{\"decide\": FUNCTION} or {\"apply\": FUNCTION}")


def _environment(data: dict, code: Functions) -> dict:
    environment = data.get("environment", {})
    if not isinstance(environment, dict):
        raise ValueError("the checks data's environment is an object of the function of an atom -> how it is given")
    return {n: _given(n, g, code) for n, g in environment.items()}


@dataclasses.dataclass(frozen=True)
class _Tables:
    """The checks data read, each FUNCTION it names as code gave it."""
    types: dict
    symmetric: tuple[str, ...]
    ghosts: dict
    invariants: dict
    environment: dict


def _tables(data, code: Functions) -> _Tables:
    _check_keys(data)
    return _Tables(types=_types(data, code), symmetric=_symmetric(data), ghosts=_ghosts(data, code),
                   invariants=_invariants(data, code), environment=_environment(data, code))


def checks_of(data: ChecksData, functions: Functions, sources: list[tuple[str, str]]) -> Checks:
    """The checks the checks data gives, each FUNCTION it names the Python
    function functions gives, called here (csdfbmc.checks.local): a glue's
    DEFS, or NO_FUNCTIONS for data naming none; sources are those of the
    functions, which --symmetry reads."""
    t = _tables(data.doc, functions)
    return local(t.types, invariants=t.invariants, ghosts=t.ghosts, sources=sources, environment=t.environment, symmetric=t.symmetric)


def _reads(answer: dict, key: str, what: str) -> Reads:
    reads = answer.get(key)
    if reads is not None and not (isinstance(reads, list) and all(isinstance(n, str) for n in reads)):
        raise ValueError(f"the glue answered checks with {reads!r} for what {what} reads, not a list of names or null")
    return None if reads is None else frozenset(reads)


@dataclasses.dataclass(frozen=True)
class GlueCode:
    """The code of the checks data, the glue's DEFS, asked of the glue
    client: every binding in one request."""
    client: object

    def ghosts(self, event: str, envs: list[dict]) -> list[tuple]:
        return [tuple(r) for r in self.client.ghosts(event, envs)]

    def invariants(self, envs: list[dict]) -> list[list[str]]:
        return self.client.invariants(envs)

    def tells_apart(self, params: set[str], maps: set[str], groups: list, holding: dict) -> str | None:
        return self.client.module_symmetric(sorted(params), sorted(maps), [sorted(g) for g in groups], holding)


def checks_through(data, client) -> Checks:
    """The checks the checks data gives, its code given by the glue client
    answers: the data sent by the checks request, the types and the ghosts'
    initial values read from its answer, and every update, invariant and
    function of the environment asked of the glue. Data naming no function
    asks the glue nothing, and data naming none of code has no code to tell
    IDs apart."""
    if not data.functions:
        # The atoms may read the types by type_values, so a glue answering
        # checks is sent the data all the same.
        if "checks" in client.supports:
            client.checks(data.doc)
        t = _tables(data.doc, NO_FUNCTIONS)
        return Checks(types=t.types, symmetric=t.symmetric, ghosts=t.ghosts, invariants=t.invariants, environment=t.environment,
                      code=NO_CODE)
    answer = client.checks(data.doc)
    # Client.checks has refused an answer of another shape.
    types = domains(answer["types"])
    initials = {g["name"]: g["initial"] for g in answer["ghosts"] if "initial" in g}
    ghosts = {g["name"]: g["updates"] for g in answer["ghosts"]}
    invariants = {i["name"]: i for i in answer["invariants"]}

    def code(function: str, where: Where):
        kind, name = where[0], where[1]
        if kind == "type":
            if name not in types:
                raise ValueError(f"the glue answered checks without the type {name!r}")
            return types[name]
        if kind == "initial":
            if name not in initials:
                raise ValueError(f"the glue answered checks without the initial value of the ghost {name!r}")
            return freeze(initials[name])
        if kind == "ghost":
            what = f"the update of the ghost {name!r} on {where[2]}"
            if where[2] not in ghosts.get(name, {}):
                raise ValueError(f"the glue answered checks without {what}")
            return _reads(ghosts[name], where[2], what)
        if kind == "invariant":
            what = f"the invariant {name!r}"
            if name not in invariants:
                raise ValueError(f"the glue answered checks without {what}")
            return _reads(invariants[name], "reads", what)
        if answer["environment"].get(name) != "function":
            raise ValueError(f"the glue answered checks without the function of the environment {name!r}")
        ask = client.decide if kind == "decide" else client.apply
        return lambda *args: freeze(ask(name, [list(args)])[0])

    t = _tables(data.doc, code)
    return Checks(types=t.types, symmetric=t.symmetric, ghosts=t.ghosts, invariants=t.invariants, environment=t.environment,
                  code=GlueCode(client) if data.code else NO_CODE)
