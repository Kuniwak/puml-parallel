"""Symmetry reduction: a state is stored by one representative of its
renamings of the values of the types the checks module declares SYMMETRIC
(docs/CLAUSE_DESIGN.md, Q2 and O10).

The values of each symmetric type are a group of IDs, strings, that the
diagram never tells apart: renaming them in a reachable state gives a
reachable state with the same findings. The walk stores a state by the
least of its renamings, and still expands the state it first met, not a
renamed copy, so every trace it reports is a run of the diagram.

The declaration is refused when anything could tell two IDs apart:

- a type whose values are not closed under renaming the IDs (a type that
  holds some of them only);
- an atom the glue says tells them apart: every atom is asked, its
  arguments that may hold an ID and those that are maps keyed by IDs named
  (the evaluator protocol's symmetric request); a glue that does not answer
  it is refused;
- a function of the environment one of whose arguments may hold an ID,
  unless it is given a constant, by a body of the checks module (a
  function or a lambda) that tells no IDs apart, read as an atom is, or
  otherwise as Python that commutes with renaming: for every renaming of
  the IDs and every value of its arguments' types, renaming the arguments
  renames the result, and leaves a truth value as it is (tried at load; an
  argument with no type to list is refused);
- a literal of a clause holding an ID, which names it as a constant;
- the checks module's source, the ghosts, the invariants and the functions
  it gives, naming an ID as a constant (a literal listing every ID of its
  group, as a type does, names none), or doing anything but compare, look
  up, key by and pass what may hold an ID; a function of the module it
  calls is read by the same rules (csdfbmc.formal.tells_apart). Which
  fields, which maps' values and which arguments may hold an ID, or be
  one, is told from the types and sent with the requests.

The builtins and ∃ are the checker's and never tell IDs apart: @eq and @ne
compare, @in, @notin, @at, @frame and @update look up, and ∃ ranges over a
whole type. What may hold an ID is read from the types and the builtins: a
name whose type holds one, a field of a record that does, the map of a
family whose key (the promote directive's ID parameter) is of a symmetric
type, another map an ID indexes, and what a builtin of a post gives from any of them, followed to a
fixed point. What an atom gives is the glue's, which the tools do not read,
so every state the walk meets is checked instead: a variable, a field of an
instance or a ghost that holds an ID where none was foreseen is refused,
since the atoms reading it were not asked with it.
"""
from __future__ import annotations

import ast
import itertools
import os
from collections.abc import Mapping, Set as AbstractSet

from csdfbmc import formal
from csdfbmc.checks import Checks
from csdfbmc.environment import Environment
from csdfbmc.model import App, Atom, Bound, Builtin, Diagram, Field, Free, Index, Lit, conjuncts, is_primed, root, terms
from csdfbmc.protocol import ClientLike
from csdfbmc.values import FrozenMap, FrozenSet, Rec, Strict, freeze, listable, record_parts, same_value


class Symmetry:
    def __init__(self, d: Diagram, checks: Checks, client: ClientLike, environment: Environment):
        if not checks.symmetric:
            raise ValueError("--symmetry needs the checks module to declare SYMMETRIC, the types whose values may be renamed")
        groups: list[frozenset] = []
        for t in checks.symmetric:
            if t not in checks.types:
                raise ValueError(f"SYMMETRIC names {t!r}, which TYPES does not declare")
            if not listable(checks.types[t]):
                raise ValueError(f"SYMMETRIC names {t!r}, an on_demand_record; a symmetric type lists its IDs, strings "
                                 "(TYPES = {\"ID\": [\"a\", \"b\"]}): name the type of the record's ID part in SYMMETRIC instead")
            values = frozenset(checks.types[t])
            if not all(isinstance(v, str) for v in values):
                raise ValueError(f"SYMMETRIC names {t!r}, whose values are not all strings; an ID that is a number cannot be told from a count")
            for g in groups:
                if g & values and g != values:
                    raise ValueError(f"the values of {t!r} overlap those of another symmetric type without being the same")
            if values not in groups:
                groups.append(values)
        self.groups = groups
        self.values = frozenset().union(*groups)
        self.perms = [dict(itertools.chain.from_iterable(zip(sorted(g), perm) for g, perm in zip(groups, combo)))
                      for combo in itertools.product(*(itertools.permutations(sorted(g)) for g in groups))]
        self.d = d
        self.name_types = d.name_types()
        self._check_literals(d)
        self._check_types(checks)
        self.id_types = {t for t, values in checks.types.items() if self._may_hold(values)}
        self.ids, self.fields, self.maps = self._holding(d, checks)
        self._checked: set = set()
        environment.check_decided(d.applied())
        self._check_atoms(d, checks, client, environment)
        self._check_sources(checks)

    # -- what may hold an ID -------------------------------------------------------

    def _holds(self, v) -> bool:
        if isinstance(v, str):
            return v in self.values
        if isinstance(v, Rec):
            return self._holds(v.fields)
        if isinstance(v, Mapping):
            return any(self._holds(k) or self._holds(x) for k, x in v.items())
        if isinstance(v, (tuple, AbstractSet)):
            return any(self._holds(x) for x in v)
        return False

    def _may_hold(self, values) -> bool:
        """Whether a value of a type may hold an ID: an on_demand_record's,
        told by its parts, which are never listed as records."""
        if not listable(values):
            return any(self._may_hold(part) for part in record_parts(values).values())
        return any(self._holds(v) for v in values)

    def _holding(self, d: Diagram, checks: Checks) -> tuple[set[str], set[str], set[str]]:
        """The names that may hold an ID, the fields that may, and the maps
        an ID indexes. A name may hold an ID when a value of a type it is
        declared of holds one; a type of no values to list, any or one TYPES
        does not give, holds none it could rename. A family's map is keyed by
        IDs iff the type of its IDs, which its promote title declares, is
        symmetric; any other map is found from the clauses: one a term that
        may hold an ID indexes."""
        ids: set[str] = set()
        fields: set[str] = set()
        self.scalar_fields: set[str] = set()
        for name, types in d.name_types().items():
            for t in types:
                values = checks.types.get(_value_type(t), checks.types.get(t))
                if values is None:
                    continue
                if t in checks.types and self._may_hold(values):
                    ids.add(name)
                self._fields_of(values, fields)
        for family in d.families.values():
            for v, t in family.types.items():
                if t in checks.types and self._may_hold(checks.types[t]):
                    fields.add(v)
                    if self._may_be_id(checks.types[t]):
                        self.scalar_fields.add(v)
        keyed = {m: f.key_type in checks.symmetric for m, f in d.families.items()}
        maps: set[str] = {m for m, by_ids in keyed.items() if by_ids}
        # Read by _scalar while they grow.
        self.maps, self.fields = maps, fields
        ids |= maps
        clauses = [d.start_post] + [c for e in d.edges for c in (e.guard, e.post)] + [x.guard for x in d.ends]
        grown = True
        while grown:
            before = (len(ids), len(fields), len(maps))
            for clause in clauses:
                for c, types in conjuncts(clause, ()):
                    for t in terms(c):
                        if (isinstance(t, Index) and isinstance(t.map, Free) and t.map.name not in keyed
                                and self._carries(t.key, types, ids, fields)):
                            maps.add(t.map.name)
                    ids |= maps
                    sources = [a for a in c.args if not is_primed(a) and self._carries(a, types, ids, fields)] if isinstance(c, Builtin) else []
                    if sources:
                        # What a builtin puts after the step is an ID itself
                        # only when what it puts it from may be one.
                        scalar = any(self._scalar(a, types, checks) for a in sources)
                        for a in c.args:
                            if is_primed(a):
                                ids.add(root(a).name)
                                if isinstance(a, Field):
                                    fields.add(a.name)
                                    if scalar:
                                        self.scalar_fields.add(a.name)
            grown = (len(ids), len(fields), len(maps)) != before
        return ids, fields, maps

    def _fields_of(self, values, fields: set[str]) -> None:
        """Adds to fields the fields of the records among values, a type,
        that may hold an ID, at any depth, and to scalar_fields those that
        may be one: of an on_demand_record by its parts, of listed records
        by their values."""
        parts = record_parts(values)
        if parts is not None:
            for f, part in parts.items():
                if isinstance(f, str) and self._may_hold(part):
                    fields.add(f)
                    if self._may_be_id(part):
                        self.scalar_fields.add(f)
                    self._fields_of(part, fields)
            return
        if not listable(values):
            return
        for v in values:
            if isinstance(v, Rec):
                v = v.fields
            if not isinstance(v, Mapping):
                continue
            for f, x in v.items():
                if isinstance(f, str) and self._holds(x):
                    fields.add(f)
                    if isinstance(x, str):
                        self.scalar_fields.add(f)
                    self._fields_of([x], fields)

    def _may_be_id(self, values) -> bool:
        """Whether a value of a type may be an ID itself."""
        return listable(values) and any(isinstance(v, str) and v in self.values for v in values)

    def _carries(self, t, types: tuple, ids: set[str], fields: set[str]) -> bool:
        """Whether the term t may hold an ID; types are those of the
        enclosing ∃s, innermost last, a bound variable holding one when
        a value of its type does."""
        if isinstance(t, Free):
            return t.name in ids
        if isinstance(t, Bound):
            return types[len(types) - 1 - t.index] in self.id_types
        if isinstance(t, Index):
            return self._carries(t.map, types, ids, fields)
        if isinstance(t, Field):
            return t.name in fields
        if isinstance(t, App):
            return any(self._carries(a, types, ids, fields) for a in t.args)
        return False

    def _scalar(self, t, types: tuple, checks: Checks) -> bool:
        """Whether the term t may be an ID itself, not a collection or a
        record holding one: a name or a bound variable when a value of its
        type is one, of a type of no values to list when it is a name; any
        other term may."""
        if isinstance(t, Free):
            declared = self.name_types.get(t.name)
        elif isinstance(t, Bound):
            declared = [types[len(types) - 1 - t.index]]
        elif isinstance(t, Field):
            return t.name in self.scalar_fields
        elif isinstance(t, Index) and isinstance(t.map, Free) and self._is_map(t.map.name):
            return self._map_kind(t.map.name, checks) == formal.VALUED
        else:
            return True
        if not declared:
            return True
        declared = [u for u in declared if "⇸" not in u]
        return any(u not in checks.types or listable(checks.types[u]) and any(v in self.values for v in checks.types[u] if isinstance(v, str))
                   for u in declared)

    def _kind(self, t, types: tuple, checks: Checks):
        """What the argument t may hold, as csdfbmc.formal reads a
        parameter: a map keyed by IDs (whose values may hold one or not),
        an ID itself, a collection or a record holding one, or None."""
        if isinstance(t, Free) and self._holding_map(t.name):
            return self._map_kind(t.name, checks)
        if not self._carries(t, types, self.ids, self.fields):
            return None
        return formal.SCALAR if self._scalar(t, types, checks) else formal.CARRY

    def _holding_map(self, m: str) -> bool:
        """Whether m is a map that may hold an ID: one keyed by IDs, or a
        map that holds one in its keys or values, which the request names
        as a map so that a value of it is read as what the map's values
        are."""
        return m in self.maps or m in self.ids and self._is_map(m)

    def _is_map(self, m: str) -> bool:
        """Whether m is a map: one keyed by IDs, a family's, or a name
        declared only as K ⇸ V."""
        declared = self.name_types.get(m) or set()
        return m in self.maps or m in self.d.families or bool(declared) and all("⇸" in u for u in declared)

    def _map_kind(self, m: str, checks: Checks) -> str:
        """What a value of the map m, keyed by IDs, may hold: none (MAP), an
        ID itself (VALUED), or IDs in a record or a collection
        (RECORD_VALUED). An instance of a family is a record holding one
        when a field of it may; a value of a map declared K ⇸ V is of V;
        a value of any other map may be an ID."""
        family = self.d.families.get(m)
        if family is not None:
            return formal.RECORD_VALUED if any(v in self.fields for vs in family.vars.values() for v in vs) else formal.MAP
        kinds = set()
        for t in self.name_types.get(m) or [""]:
            values = checks.types.get(_value_type(t))
            if values is None:
                return formal.VALUED
            if self._may_be_id(values):
                return formal.VALUED
            kinds.add(formal.RECORD_VALUED if self._may_hold(values) else formal.MAP)
        return formal.RECORD_VALUED if formal.RECORD_VALUED in kinds else formal.MAP

    def _valued(self, m: str, checks: Checks) -> bool:
        return self._map_kind(m, checks) != formal.MAP

    def _named(self, v):
        """An ID v holds, or None."""
        if isinstance(v, str):
            return v if v in self.values else None
        if isinstance(v, Mapping):
            v = [x for kv in v.items() for x in kv]
        if isinstance(v, (tuple, list, AbstractSet)):
            return next((i for i in map(self._named, v) if i is not None), None)
        return None

    # -- the checks --------------------------------------------------------------

    def _check_literals(self, d: Diagram) -> None:
        """Refuses a literal of a clause that holds an ID: it names one ID
        as a constant, which renaming would not follow."""
        clauses = [d.start_post] + [c for e in d.edges for c in (e.guard, e.post)] + [x.guard for x in d.ends]
        for t in (t for clause in clauses for t in terms(clause)):
            if isinstance(t, Lit) and (i := self._named(t.value)) is not None:
                raise ValueError(f"the literal {t.text} names the symmetric ID {i!r}, which tells the IDs apart; "
                                 "drop its type from SYMMETRIC or change the clause")

    def _check_types(self, checks: Checks) -> None:
        for t, values in checks.types.items():
            if not self._closed(values):
                raise ValueError(f"the values of {t!r} are not closed under renaming the symmetric IDs, so they are not interchangeable")

    def _closed(self, values) -> bool:
        """Whether renaming the symmetric IDs keeps the values of a type
        among them: an on_demand_record's when its parts' do, its records
        being every product of them."""
        if not listable(values):
            return all(self._closed(part) for part in record_parts(values).values())
        held = FrozenSet(values)
        return all(FrozenSet(rename(v, perm) for v in held) == held for perm in self.perms)

    def _check_atoms(self, d: Diagram, checks: Checks, client: ClientLike, environment: Environment) -> None:
        asked: set = set()
        groups = [sorted(g) for g in self.groups]
        for clause in [d.start_post] + [c for e in d.edges for c in (e.guard, e.post)] + [x.guard for x in d.ends]:
            for c, types in conjuncts(clause, ()):
                for t in terms(c):
                    if isinstance(t, App) and any(self._carries(a, types, self.ids, self.fields) for a in t.args):
                        self._check_given(t.fn, environment.given[t.fn], t.args, types, checks)
                if not isinstance(c, Atom):
                    continue
                maps = [i for i, a in enumerate(c.args) if isinstance(a, Free) and self._holding_map(a.name)]
                params = [i for i, a in enumerate(c.args) if i not in maps and self._carries(a, types, self.ids, self.fields)]
                if c.function in environment.declared:
                    if params or maps:
                        self._check_given(c.function, environment.given[c.function], c.args, types, checks)
                    continue
                holding = {"fields": sorted(self.fields), "scalar_fields": sorted(self.scalar_fields & self.fields),
                           "valued": [i for i in maps if self._valued(c.args[i].name, checks)],
                           "records": [i for i in maps if self._map_kind(c.args[i].name, checks) == formal.RECORD_VALUED],
                           "scalars": [i for i in params if self._scalar(c.args[i], types, checks)]}
                key = (c.function, tuple(c.primed), tuple(params), tuple(maps), tuple(holding["valued"]), tuple(holding["records"]),
                       tuple(holding["scalars"]))
                if key in asked:
                    continue
                asked.add(key)
                why = client.symmetric(c.wire, params, maps, groups, holding)
                if why is not None:
                    raise ValueError(f"the atom {c.function!r} tells the symmetric IDs apart: {why}; drop its type from SYMMETRIC or change the atom")

    def _check_given(self, name: str, given, args: tuple, types: tuple, checks: Checks) -> None:
        """Refuses a function of the environment reading an ID unless it is
        given a constant, or a function that renaming the IDs of its
        arguments renames the IDs of its result: f(π x) = π f(x) for every
        renaming π and every value x of its arguments, so a truth value
        does not change. Environment.check_decided has refused one given
        nothing, and a truth value for one a term applies."""
        if isinstance(given, bool):
            return
        key = (name, args, types)
        if key in self._checked:
            return
        self._checked.add(key)
        body = _body(given, checks)
        if body is not None:
            fn, defs = body
            how = formal.function_tells_apart(fn, [self._kind(a, types, checks) for a in args], self.groups, defs, fields=sorted(self.fields),
                                              scalar_fields=sorted(self.scalar_fields & self.fields))
            if how is not None:
                raise ValueError(f"the function of the environment {name!r} given in ENVIRONMENT tells the symmetric IDs apart: {how}; "
                                 "drop its type from SYMMETRIC or change the function")
            return
        domains = [self._values(name, a, types, checks) for a in args]
        for xs in itertools.product(*domains):
            out = freeze(given(*xs))
            for perm in self.perms:
                renamed = tuple(rename(x, perm) for x in xs)
                if not same_value(freeze(given(*renamed)), rename(out, perm)):
                    raise ValueError(f"the function of the environment {name!r} given in ENVIRONMENT tells the symmetric IDs apart: "
                                     f"of {list(xs)!r} it gives {out!r}, of {list(renamed)!r} not {rename(out, perm)!r}; "
                                     "drop its type from SYMMETRIC or change the function")

    def _values(self, name: str, t, types: tuple, checks: Checks) -> list:
        """The values the argument t of the function of the environment
        name ranges over, for checking it: those of its type."""
        try:
            if isinstance(t, Free) and t.name in self.name_types:
                return [freeze(v) for u in sorted(self.name_types[t.name]) for v in checks.carrier(u)]
            if isinstance(t, Bound):
                return [freeze(v) for v in checks.carrier(types[len(types) - 1 - t.index])]
        except KeyError:
            pass
        raise ValueError(f"the function of the environment {name!r} reads a symmetric ID, and --symmetry checks a function given "
                         "by trying every value of its arguments, but an argument has no type to list them (it is of any, or of a type TYPES does not give); give it a constant, "
                         "pass it a typed name, or drop its type from SYMMETRIC")

    def _check_sources(self, checks: Checks) -> None:
        names = {n for n in self.ids if not self._holding_map(n)}
        holding = {"fields": sorted(self.fields), "scalar_fields": sorted(self.scalar_fields & self.fields),
                   "valued": sorted(m for m in self.ids - names if self._valued(m, checks)),
                   "records": sorted(m for m in self.ids - names if self._map_kind(m, checks) == formal.RECORD_VALUED),
                   "scalars": sorted(n for n in names if self._scalar(Free(n), (), checks))}
        why = module_tells_apart(checks, names, self.ids - names, self.groups, holding)
        if why is not None:
            raise ValueError(f"{why}; drop its type from SYMMETRIC or change the checks module")

    # -- the walk ----------------------------------------------------------------

    def check(self, state) -> None:
        """Refuses a state holding an ID where nothing foresaw one: the atoms
        reading it were asked whether they tell IDs apart without it."""
        sid, values, ghosts = state
        for name, v in zip(self.d.vars[sid], values):
            if name not in self.ids and self._holds(v):
                self._unforeseen(f"{name} holds {v!r}", state)
            if name in self.maps and isinstance(v, Mapping):
                for x in v.values():
                    fields = x.fields if isinstance(x, Rec) else {}
                    for f, fv in fields.items():
                        if f not in self.fields and self._holds(fv):
                            self._unforeseen(f"the field {f} of an instance in {name} holds {fv!r}", state)
        for g in ghosts:
            if self._holds(g):
                self._unforeseen(f"a ghost holds {g!r}", state)

    def _unforeseen(self, what: str, state) -> None:
        raise ValueError(f"at {state[0]}, {what}, an ID of a symmetric type that no type or builtin puts there, so the atoms reading it "
                         "were not asked whether they tell the IDs apart; give it through a builtin or a typed name, or drop the type from SYMMETRIC")

    def canonical(self, state):
        """The representative of state's renamings: the least under a fixed
        order of values. A state holding an ID where nothing foresaw one is
        refused (check), a ghost holding one among them, so the ghosts hold
        none and are kept as they are."""
        self.check(state)
        sid, values, ghosts = state
        return min((Strict((sid, rename(values, p), ghosts)) for p in self.perms), key=lambda s: _order_key(s[1]))


def module_tells_apart(checks: Checks, params: set[str], maps: set[str], groups: list[frozenset],
                       holding: dict) -> str | None:
    """Where and how the source of the checks module tells two IDs of a
    group apart, the names params holding them and the maps keyed by them,
    holding saying more of what may hold one (the protocol's
    module_symmetric request) (csdfbmc.formal.tells_apart), or None. A module given no source is
    refused: nothing could be read of it. Code a glue gives is asked how it
    does (Checks.tells_apart)."""
    if checks.tells_apart is not None:
        return checks.tells_apart(params, maps, groups, holding)
    if not checks.sources:
        raise ValueError("--symmetry reads the checks module to check SYMMETRIC, and none was given as source")
    trees = [(path, ast.parse(source, filename=path)) for path, source in checks.sources]
    defs = formal.definitions(tree for _, tree in trees)
    for path, tree in trees:
        found = formal.tells_apart(tree, params, maps, groups, defs, fields=holding.get("fields"),
                                   valued=_set(holding.get("valued")), scalars=_set(holding.get("scalars")),
                                   scalar_fields=holding.get("scalar_fields"), records=_set(holding.get("records")))
        if found is not None:
            line, how = found
            return f"{path}:{line}: {how}, so the IDs are not interchangeable"
    return None


def _body(given, checks: Checks):
    """The source of the function given, a function of the checks module
    or a lambda in it, and the functions of the module, or None when it
    has none to read (a function defined elsewhere). A lambda that shares
    its line with another is refused: which it is cannot be told."""
    code = getattr(given, "__code__", None)
    if code is None:
        return None
    for path, source in checks.sources:
        if os.path.realpath(code.co_filename) != os.path.realpath(path):
            continue
        tree = ast.parse(source, filename=path)
        defs = formal.definitions([tree])
        if given.__name__ in defs:
            return defs[given.__name__], defs
        if given.__name__ == "<lambda>":
            lambdas = [n for n in ast.walk(tree) if isinstance(n, ast.Lambda) and n.lineno == code.co_firstlineno]
            if len(lambdas) > 1:
                raise ValueError(f"{path}:{code.co_firstlineno}: --symmetry reads the body of a function of the environment, and "
                                 f"{len(lambdas)} lambdas share its line, so which it is cannot be told; write it on a line of its own")
            if lambdas:
                return lambdas[0], defs
    return None


def _value_type(t: str) -> str:
    """The type of the values of a map declared t, K ⇸ V, or t."""
    return t.split("⇸", 1)[1].strip() if "⇸" in t else t


def _set(names):
    return None if names is None else set(names)


def rename(v, perm: dict):
    if isinstance(v, Rec):
        return Rec(v.state, rename(v.fields, perm))
    if isinstance(v, FrozenMap):
        return FrozenMap((rename(k, perm), rename(x, perm)) for k, x in v.items())
    if isinstance(v, tuple):
        return tuple(rename(x, perm) for x in v)
    if isinstance(v, AbstractSet):
        return FrozenSet(rename(x, perm) for x in v)
    if isinstance(v, str):
        return perm.get(v, v)
    return v


def _order_key(v):
    if isinstance(v, Rec):
        return (2, v.state, _order_key(v.fields))
    if isinstance(v, Mapping):
        return (3, tuple(sorted((_order_key(k), _order_key(x)) for k, x in v.items())))
    if isinstance(v, tuple):
        return (4, tuple(_order_key(x) for x in v))
    if isinstance(v, AbstractSet):
        return (5, tuple(sorted(_order_key(x) for x in v)))
    return (0, type(v).__name__, repr(v))
