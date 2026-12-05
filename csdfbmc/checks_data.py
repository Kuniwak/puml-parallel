"""The checks data (docs/GLUE_COMMANDS.md, Checks data and checks code):
the checks of a walk as one JSON file of no language, its functions named
and given by the glue's DEFS.

    {"csdf-checks": 1,
     "types": {TYPE: DOMAIN, ...},
     "symmetric": [TYPE, ...],
     "ghosts": [{"name": NAME, "initial": VALUE, "updates": {EVENT: FUNCTION, ...}}, ...],
     "invariants": [{"name": NAME, "holds": FUNCTION}, ...],
     "environment": {ATOM-FUNCTION: true | false | null | {"decide": FUNCTION} | {"apply": FUNCTION}, ...}}

    DOMAIN = {"values": [VALUE, ...]}
           | {"sample": {"values": [VALUE, ...], "beyond": DOMAIN}}
           | {"record": [{"name": FIELD, "domain": DOMAIN}, ...]}
           | {"on_demand_record": [{"name": FIELD, "domain": DOMAIN}, ...]}
           | {"partial_map": {"keys": DOMAIN, "values": DOMAIN, "size": N | null}}
           | {"type": TYPE}

A VALUE is written as the evaluator protocol writes it (csdfbmc.protocol).
checks_of reads the data as Checks, each FUNCTION it names given by code:
the glue's DEFS in the glue (csdfbmc.checks_requests.checks_code_handle),
and the requests to the glue in the walk (checks_through).
"""
from __future__ import annotations

import dataclasses
import inspect
import json
from typing import Callable

from csdfbmc.checks import ANY, Checks
from csdfbmc.protocol import from_wire
from csdfbmc.values import freeze, on_demand_record, partial_map, record, sample

# The version of the schema this reader reads.
VERSION = 1

_KEYS = ("csdf-checks", "types", "symmetric", "ghosts", "invariants", "environment")

# Where a FUNCTION is named: ("ghost", NAME, EVENT), ("invariant", NAME),
# ("decide", ATOM-FUNCTION) or ("apply", ATOM-FUNCTION).
Where = tuple

# Code gives the function FUNCTION names where the data names it.
Code = Callable[[str, Where], Callable]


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


def load(path: str) -> dict:
    """The checks data the JSON file at path holds, unchecked."""
    with open(path, "rb") as f:
        raw = f.read()
    try:
        return _json(raw.removeprefix(_UTF8_BOM).decode("utf-8"))
    except (UnicodeDecodeError, ValueError) as e:
        raise ValueError(f"{path}: the checks data is JSON: {e}") from e


def _no_code(function: str, where: Where) -> Callable:
    raise ValueError(f"the checks data names the function {function!r}, and nothing gives its code; give it in the DEFS of a glue")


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
        raise ValueError("the checks data gives 'types', an object of a type -> its DOMAIN")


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


def _types(types: dict) -> dict:
    if ANY in types:
        raise ValueError(f"the checks data's types declare {ANY!r}, the type that constrains nothing, which has no values")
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


def _symmetric(data: dict) -> tuple[str, ...]:
    symmetric = data.get("symmetric", [])
    if not isinstance(symmetric, list) or not all(isinstance(t, str) for t in symmetric):
        raise ValueError("the checks data's symmetric lists the names of types")
    return tuple(sorted(symmetric))


def _function(name, what: str) -> str:
    if not isinstance(name, str):
        raise ValueError(f"{what} is named by the name of a function of the DEFS, not {name!r}")
    return name


def _ghosts(data: dict, code: Code) -> dict:
    ghosts = data.get("ghosts", [])
    if not isinstance(ghosts, list):
        raise ValueError("the checks data's ghosts are a list")
    out = {}
    for g in ghosts:
        if not isinstance(g, dict) or g.keys() != {"name", "initial", "updates"} or not isinstance(g["name"], str):
            raise ValueError(f"a ghost is {{\"name\": NAME, \"initial\": VALUE, \"updates\": {{EVENT: FUNCTION, ...}}}}, not {g!r}")
        name, updates = g["name"], g["updates"]
        if name in out:
            raise ValueError(f"the checks data names the ghost {name!r} twice")
        if not isinstance(updates, dict):
            raise ValueError(f"the updates of the ghost {name!r} are an object of an event -> FUNCTION")
        out[name] = (freeze(from_wire(g["initial"])),
                     {e: code(_function(f, f"the update of the ghost {name!r} on {e}"), ("ghost", name, e)) for e, f in updates.items()})
    return out


def _invariants(data: dict, code: Code) -> dict:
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


def _given(name: str, given, code: Code):
    if given is None or isinstance(given, bool):
        return given
    if isinstance(given, dict) and len(given) == 1 and next(iter(given)) in ("decide", "apply"):
        (how, function), = given.items()
        return code(_function(function, f"the function of the environment {name!r}"), (how, name))
    raise ValueError(f"the checks data's environment gives {name!r} the value {given!r}; give true, false, null, "
                     "{\"decide\": FUNCTION} or {\"apply\": FUNCTION}")


def _environment(data: dict, code: Code) -> dict:
    environment = data.get("environment", {})
    if not isinstance(environment, dict):
        raise ValueError("the checks data's environment is an object of the function of an atom -> how it is given")
    return {n: _given(n, g, code) for n, g in environment.items()}


def checks_of(data, code: Code = _no_code, sources: list[tuple[str, str]] = ()) -> Checks:
    """The checks the checks data gives, each FUNCTION it names given by
    code; sources are those of the code, which --symmetry reads."""
    _check_keys(data)
    return Checks(types=_types(data["types"]), symmetric=_symmetric(data), ghosts=_ghosts(data, code),
                  invariants=_invariants(data, code), environment=_environment(data, code), sources=list(sources))


def functions(data: dict) -> list[str]:
    """The FUNCTIONs the checks data names, in the order it names them,
    each once: none when it has no code."""
    named: list[str] = []
    checks_of(data, lambda f, where: named.append(f) or (lambda: None))
    return list(dict.fromkeys(named))


def _reading(reads, what: str) -> Callable:
    """A function that reads the names reads, any name when None, which
    only says so: the glue computes it, never this function."""
    def asked(**_):
        raise RuntimeError(f"{what} is computed by the glue, not here")
    kind = inspect.Parameter.POSITIONAL_OR_KEYWORD
    params = [inspect.Parameter("_", inspect.Parameter.VAR_KEYWORD)] if reads is None else [inspect.Parameter(n, kind) for n in reads]
    asked.__signature__ = inspect.Signature(params)
    return asked


def _reads(answer: dict, key: str, what: str) -> list | None:
    reads = answer.get(key)
    if reads is not None and not (isinstance(reads, list) and all(isinstance(n, str) for n in reads)):
        raise ValueError(f"the glue answered checks with {reads!r} for what {what} reads, not a list of names or null")
    return reads


def checks_through(data, client) -> Checks:
    """The checks the checks data gives, its code given by the glue client
    answers: the data sent by the checks request, and every update, invariant
    and function of the environment asked of the glue. A glue answering
    checks is sent the data even when it names no function, which then has
    no code to tell IDs apart."""
    if not functions(data):
        # The atoms may read the types by type_values, so a glue answering
        # checks is sent the data all the same.
        if "checks" in client.supports:
            client.checks(data)
        return dataclasses.replace(checks_of(data), tells_apart=lambda params, maps, groups, holding: None)
    answer = client.checks(data)
    ghosts = {g.get("name"): g.get("updates", {}) for g in answer["ghosts"] if isinstance(g, dict)}
    invariants = {i.get("name"): i for i in answer["invariants"] if isinstance(i, dict)}

    def code(function: str, where: Where) -> Callable:
        kind, name = where[0], where[1]
        if kind == "ghost":
            what = f"the update of the ghost {name!r} on {where[2]}"
            if where[2] not in ghosts.get(name, {}):
                raise ValueError(f"the glue answered checks without {what}")
            return _reading(_reads(ghosts[name], where[2], what), what)
        if kind == "invariant":
            what = f"the invariant {name!r}"
            if name not in invariants:
                raise ValueError(f"the glue answered checks without {what}")
            return _reading(_reads(invariants[name], "reads", what), what)
        if answer["environment"].get(name) != "function":
            raise ValueError(f"the glue answered checks without the function of the environment {name!r}")
        ask = client.decide if kind == "decide" else client.apply
        return lambda *args: freeze(ask(name, [list(args)])[0])

    checks = checks_of(data, code)

    def read_by(fns) -> set[str] | None:
        """The names fns read, None when one reads any name."""
        names: set[str] = set()
        for fn in fns:
            params = inspect.signature(fn).parameters.values()
            if any(p.kind is inspect.Parameter.VAR_KEYWORD for p in params):
                return None
            names |= {p.name for p in params}
        return names

    def bound(names: set[str] | None, env: dict) -> dict:
        return dict(env) if names is None else {n: env[n] for n in names if n in env}

    def after(event: str, envs: list[dict]) -> list[tuple]:
        updates = [fn for _, (_, by_event) in checks.ghosts.items() for e, fn in by_event.items() if e == event]
        if not updates:
            return [tuple(env[g] for g in checks.ghosts) for env in envs]
        names = read_by(updates)
        names = None if names is None else names | set(checks.ghosts)
        return [tuple(freeze(v) for v in r) for r in client.ghosts(event, [bound(names, env) for env in envs])]

    def broken(envs: list[dict]) -> list[list[str]]:
        if not checks.invariants:
            return [[] for _ in envs]
        names = read_by(checks.invariants.values())
        return client.invariants([bound(names, env) for env in envs])

    def tells_apart(params: set, maps: set, groups: list, holding: dict) -> str | None:
        return client.module_symmetric(sorted(params), sorted(maps), [sorted(g) for g in groups], holding)

    return dataclasses.replace(checks, after=after, broken=broken, tells_apart=tells_apart)
