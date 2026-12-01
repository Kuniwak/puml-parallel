"""What a formal expression may use besides its holes: a few pure
builtins. An instance of a family reaches an expression as the map of its
fields; a glue reads the views it is at with at(r, VIEW, ...)."""
from __future__ import annotations

import ast

from csdfbmc.values import FrozenMap

# What a formal expression may call besides the names of the step.
FORMAL_GLOBALS = {
    "__builtins__": {},
    "len": len, "all": all, "any": any, "sum": sum, "min": min, "max": max, "abs": abs,
    "sorted": sorted, "set": set, "frozenset": frozenset, "tuple": tuple, "range": range,
    "FrozenMap": FrozenMap,
}


def free_names(tree: ast.AST) -> set[str]:
    """The names tree reads that it does not bind itself, in a comprehension
    or a lambda."""
    loaded, bound = set(), set()
    for node in ast.walk(tree):
        if isinstance(node, ast.Name):
            (loaded if isinstance(node.ctx, ast.Load) else bound).add(node.id)
        elif isinstance(node, ast.arg):
            bound.add(node.arg)
    return loaded - bound



# Builtins whose result holds no ID whatever they are given (len refuses an
# ID itself, whose length is its spelling's).
COUNTING = frozenset({"len", "sum", "abs", "all", "any", "bool", "at", "range"})
# Builtins whose result is a collection of what they are given holds.
BUILDING = frozenset({"set", "frozenset", "tuple", "list", "dict", "FrozenMap"})
# Builtins that iterate their first argument, which reads an ID itself by
# its letters.
ITERATING = frozenset({"any", "all", "set", "frozenset", "tuple", "list", "dict"})
# Builtins that order what they are given.
ORDERING = frozenset({"sorted", "min", "max"})
# Builtins that tell an ID by what it is: its spelling, its code or its hash.
TELLING = frozenset({"ord", "chr", "hash", "id", "str", "repr", "ascii", "format", "int", "float", "bytes"})
# Methods whose result holds no ID, and those whose result holds an ID when
# their object or what they are given does.
COUNTING_METHODS = frozenset({"issubset", "issuperset", "isdisjoint", "count"})
BUILDING_METHODS = frozenset({"values", "keys", "items", "get", "union", "intersection", "difference", "symmetric_difference", "copy"})
# Operators that keep the IDs of collections: set algebra and concatenation.
COLLECTING = (ast.Add, ast.Sub, ast.BitOr, ast.BitAnd, ast.BitXor)

# What a name may hold: an ID itself (SCALAR); IDs inside a collection or a
# record, whose element may be one (CARRY); records holding IDs, whose
# element is a record (RECORDS); IDs as the keys of a map whose values hold
# none (MAP), whose values may be an ID (VALUED), or whose values are
# records holding IDs (RECORD_VALUED).
SCALAR, CARRY, RECORDS = "scalar", "carry", "records"
MAP, VALUED, RECORD_VALUED = "map", "valued", "record valued"
MAPS = (MAP, VALUED, RECORD_VALUED)

# What an element, a value and the values of what holds a kind hold.
# The items of a map keyed by IDs, a collection of pairs, and such a pair:
# an ID and a value of the map, of its kind.
ITEMS = {MAP: "items of a map", VALUED: "items of a valued map", RECORD_VALUED: "items of a record valued map"}
PAIR = {MAP: "pair of a map", VALUED: "pair of a valued map", RECORD_VALUED: "pair of a record valued map"}
_SECOND = {PAIR[MAP]: None, PAIR[VALUED]: SCALAR, PAIR[RECORD_VALUED]: CARRY}

_ELEMENT = {SCALAR: SCALAR, CARRY: SCALAR, RECORDS: CARRY, MAP: SCALAR, VALUED: SCALAR, RECORD_VALUED: SCALAR,
            **{ITEMS[m]: PAIR[m] for m in MAPS}, **{PAIR[m]: SCALAR for m in MAPS}}
_VALUE = {SCALAR: SCALAR, CARRY: SCALAR, RECORDS: CARRY, MAP: None, VALUED: SCALAR, RECORD_VALUED: CARRY,
          **{ITEMS[m]: PAIR[m] for m in MAPS}, **{PAIR[m]: SCALAR for m in MAPS}}
_VALUES = {SCALAR: CARRY, CARRY: CARRY, RECORDS: RECORDS, MAP: None, VALUED: CARRY, RECORD_VALUED: RECORDS,
           **{ITEMS[m]: CARRY for m in MAPS}, **{PAIR[m]: CARRY for m in MAPS}}


def _at(h: "Held", i: int, what: str) -> "Held | None":
    """What the i-th of what h holds holds: of a pair of a map, its key or
    its value."""
    if h.kind in _SECOND:
        kind = SCALAR if i == 0 else _SECOND[h.kind] if i == 1 else None
        return None if kind is None else Held(h.name, kind, f"{what}, where {h.why}")
    return _derived(h, _VALUE, f"{what}, where {h.why}")


class Held(tuple):
    """What may hold an ID: the name it is read through, what it holds,
    and why it may hold one."""
    __slots__ = ()

    def __new__(cls, name: str, kind: str, why: str):
        return tuple.__new__(cls, (name, kind, why))

    name = property(lambda self: self[0])
    kind = property(lambda self: self[1])
    why = property(lambda self: self[2])


def definitions(trees) -> dict[str, ast.FunctionDef]:
    """The functions defined at the top of the modules trees, by name."""
    return {n.name: n for tree in trees for n in getattr(tree, "body", []) if isinstance(n, ast.FunctionDef)}


def tells_apart(tree: ast.AST, params: set[str], maps: set[str], groups: list[frozenset],
                defs: dict[str, ast.FunctionDef], *, fields, valued, scalars, scalar_fields, records) -> tuple[int, str] | None:
    """Where and how tree tells two IDs of a group apart, the params ranging
    over them and the maps keyed by them; None when it does not.

    What may hold an ID admits ==, !=, membership, use as a map key, and
    being passed and built into a collection; anything else tells the IDs
    apart. So a constant naming one ID does, unless it is in a literal
    listing every ID of its group, as a domain does; so does ordering
    (<, <=, >, >=, sorted, min, max) what may hold an ID, computing with
    it (arithmetic; set algebra and concatenation of collections keep the
    IDs), reading an ID itself by its spelling, code or hash (ord, hash,
    str, int, a format, len, `in`, indexing or iterating it), and giving
    what may hold one to a function that is neither a definition nor a
    builtin that keeps the IDs.

    What may hold an ID: a param (an ID itself when in scalars, every param
    when scalars is None, a collection or a record holding IDs otherwise);
    a map, whose values may hold one when in valued (every map when valued
    is None), records holding them when also in records; an element or a
    value of either; a field of either named in fields (every field when
    None), an ID itself when in scalar_fields (every field of fields when
    None); and what is built of them. A call of a definition, one of defs,
    gives what may hold an ID when what it returns may, given what its
    arguments may hold; its body is read by these rules, a recursion to a
    fixed point. None for fields, valued, scalars, scalar_fields or
    records is a table the request left out, taken at its safe side. A
    refusal names the expression and why what it reads may
    hold an ID."""
    env = {}
    for m in maps:
        if valued is not None and m not in valued:
            env[m] = Held(m, MAP, f"{m} is a map keyed by IDs")
        elif records is not None and m in records:
            env[m] = Held(m, RECORD_VALUED, f"{m} is a map keyed by IDs whose values are records that may hold one")
        else:
            env[m] = Held(m, VALUED, f"{m} is a map keyed by IDs whose values may be one" + ("" if valued is not None else ", as nothing says not"))
    for p in params:
        if scalars is None or p in scalars:
            env[p] = Held(p, SCALAR, f"{p} may be an ID" + ("" if scalars is not None else ", as nothing says not"))
        else:
            env[p] = Held(p, CARRY, f"{p} may hold an ID")
    return _Reader(groups, defs, fields, scalar_fields).tells(tree, env)


def function_tells_apart(fn: ast.FunctionDef | ast.Lambda, kinds: list, groups: list[frozenset],
                         defs: dict[str, ast.FunctionDef], *, fields, scalar_fields) -> str | None:
    """How the function fn tells two IDs of a group apart, its parameters
    holding what kinds says in order (SCALAR, CARRY, RECORDS, MAP, VALUED,
    RECORD_VALUED or None), read by the rules of tells_apart; None when it
    does not."""
    params = [a.arg for a in fn.args.posonlyargs + fn.args.args]
    return _Reader(groups, defs, fields, scalar_fields)._summary_of(fn, tuple(zip(params, kinds)))[0]


def _join(found, name=None, why=None) -> Held | None:
    """What holds an ID of found: a map keyed by IDs when every one of them
    is one (its values the most any of theirs may hold), else the most an
    ID itself any of them is."""
    found = [f for f in found if f is not None]
    if not found:
        return None
    kinds = {f.kind for f in found}
    if len(kinds) == 1 and not kinds & ({SCALAR, CARRY, RECORDS} | set(MAPS)):
        return Held(name or found[0].name, found[0].kind, why or found[0].why)
    if kinds <= set(MAPS):
        kind = next(k for k in (VALUED, RECORD_VALUED, MAP) if k in kinds)
        first = next(f for f in found if f.kind == kind)
        return Held(name or first.name, kind, why or first.why)
    kind = SCALAR if SCALAR in kinds else CARRY if kinds - {RECORDS} else RECORDS
    first = next((f for f in found if f.kind == kind), found[0])
    return Held(name or first.name, kind, why or first.why)


def _text(node: ast.AST) -> str:
    return ast.unparse(node)


class _Reader:
    def __init__(self, groups: list[frozenset], defs: dict[str, ast.FunctionDef], fields, scalar_fields):
        self.groups = groups
        self.values = frozenset().union(*groups) if groups else frozenset()
        self.defs = defs
        self.fields = None if fields is None else frozenset(fields)
        self.scalar_fields = None if scalar_fields is None else frozenset(scalar_fields)
        self.summaries: dict = {}
        self.skip: set = set()
        self.listed: set = set()

    def _list(self, tree: ast.AST) -> None:
        """Skips the constants of a literal listing every ID of a group."""
        if id(tree) in self.listed:
            return
        self.listed.add(id(tree))
        for node in ast.walk(tree):
            if isinstance(node, (ast.List, ast.Tuple, ast.Set)):
                listed = {e.value for e in node.elts if isinstance(e, ast.Constant)}
                if any(g <= listed for g in self.groups):
                    self.skip |= set(map(id, node.elts))

    # -- what may hold an ID -------------------------------------------------

    def carrier(self, e: ast.AST, env: dict) -> Held | None:
        """What e may hold an ID through, or None."""
        if isinstance(e, ast.Name):
            return env.get(e.id)
        if isinstance(e, ast.Subscript):
            base = self.carrier(e.value, env)
            if base is None:
                return None
            if _field_name(e.slice):
                return self._field(base, e.slice.value)
            if isinstance(e.slice, ast.Constant) and type(e.slice.value) is int:
                return _at(base, e.slice.value, f"{_text(e)} is a part of {_text(e.value)}")
            return _derived(base, _VALUE, f"{_text(e)} is a value of {_text(e.value)}")
        if isinstance(e, ast.Attribute):
            base = self.carrier(e.value, env)
            return None if base is None else self._field(base, e.attr)
        if isinstance(e, (ast.Starred, ast.NamedExpr)):
            return self.carrier(e.value, env)
        if isinstance(e, ast.Call):
            return self._call_carrier(e, env)
        if isinstance(e, ast.UnaryOp) and not isinstance(e.op, ast.Not):
            return self.carrier(e.operand, env)
        if isinstance(e, ast.BinOp):
            return _join([self.carrier(e.left, env), self.carrier(e.right, env)])
        if isinstance(e, ast.IfExp):
            return _join([self.carrier(e.body, env), self.carrier(e.orelse, env)])
        if isinstance(e, (ast.Tuple, ast.List, ast.Set)):
            return self._collection(e.elts, env)
        if isinstance(e, ast.Dict):
            return self._collection([k for k in e.keys if k is not None] + e.values, env)
        if isinstance(e, (ast.ListComp, ast.SetComp, ast.GeneratorExp)):
            return self._collection([e.elt], self._bind(e.generators, env))
        if isinstance(e, ast.DictComp):
            return self._collection([e.key, e.value], self._bind(e.generators, env))
        return None

    def _field(self, base: Held, name: str) -> Held | None:
        """What the field name of what base holds may hold: an ID, or IDs,
        as fields and scalar_fields say."""
        if base.kind in MAPS or self.fields is not None and name not in self.fields:
            return None
        said = " (TYPES)" if self.fields is not None else ", as nothing says which fields hold none"
        if self.scalar_fields is None or name in self.scalar_fields:
            return Held(base.name, SCALAR, f"{base.why}, and its field {name} may be an ID{said}")
        return Held(base.name, CARRY, f"{base.why}, and its field {name} may hold an ID{said}")

    def _collection(self, es, env: dict) -> Held | None:
        h = _join([self.carrier(e, env) for e in es])
        if h is None:
            return None
        return Held(h.name, CARRY if h.kind == SCALAR else RECORDS, h.why)

    def _first(self, es, env: dict) -> Held | None:
        return next((c for c in (self.carrier(e, env) for e in es) if c is not None), None)

    def _bind(self, generators, env: dict) -> dict:
        """env with the targets of generators, each holding what an element
        of what it iterates may."""
        env = dict(env)
        for g in generators:
            self._bind_target(g.target, g.iter, env)
        return env

    def _bind_target(self, target: ast.AST, iterated: ast.AST, env: dict) -> None:
        h = self.carrier(iterated, env)
        if h is None:
            return
        names = [n.id for n in ast.walk(target) if isinstance(n, ast.Name)]
        element = Held(h.name, _ELEMENT[h.kind], h.why)
        if isinstance(target, ast.Name):
            env[target.id] = Held(target.id, element.kind, f"{target.id} is an element of {_text(iterated)}, where {h.why}")
            return
        parts = target.elts if isinstance(target, (ast.Tuple, ast.List)) else []
        for i, part in enumerate(parts):
            if isinstance(part, ast.Name) and (p := _at(element, i, f"{part.id} is a part of an element of {_text(iterated)}")) is not None:
                env[part.id] = Held(part.id, p.kind, p.why)
        for n in names:
            env.setdefault(n, Held(n, SCALAR, f"{n} is in an element of {_text(iterated)}, where {h.why}"))

    def _call_carrier(self, e: ast.Call, env: dict) -> Held | None:
        args = [*e.args, *(k.value for k in e.keywords)]
        if isinstance(e.func, ast.Name):
            name = e.func.id
            if name in env:
                return None
            if name in self.defs:
                kind = self._summary(name, self._kinds(name, e, env))[1]
                if kind is None:
                    return None
                first = self._first(args, env)
                return Held(first.name if first else name, kind, f"{name} returns what may hold an ID")
            if name in BUILDING or name == "sorted":
                if len(args) == 1 and (h := self.carrier(args[0], env)) is not None:
                    return Held(h.name, RECORDS if _ELEMENT[h.kind] == CARRY else CARRY, h.why)
                return self._collection(args, env)
            if name in ("min", "max"):
                h = _join([self.carrier(a, env) for a in args])
                return None if h is None else _derived(h, _ELEMENT, f"{_text(e)} is an element of what it orders")
            return None
        if isinstance(e.func, ast.Attribute) and e.func.attr in BUILDING_METHODS:
            obj = self.carrier(e.func.value, env)
            method = e.func.attr
            if obj is None:
                return self._collection(args, env)
            if method == "get":
                if args and _field_name(args[0]):
                    return _join([self._field(obj, args[0].value), *(self.carrier(a, env) for a in args[1:])])
                return _derived(obj, _VALUE, f"{_text(e)} is a value of {_text(e.func.value)}")
            if method == "values":
                return _derived(obj, _VALUES, f"{_text(e)} are the values of {_text(e.func.value)}")
            if method == "items" and obj.kind in MAPS:
                return Held(obj.name, ITEMS[obj.kind], f"{_text(e)} are the items of {_text(e.func.value)}, where {obj.why}")
            if method in ("keys", "items"):
                return Held(obj.name, CARRY, obj.why)
            return obj
        return None

    # -- what tells the IDs apart ---------------------------------------------

    def tells(self, node: ast.AST, env: dict) -> tuple[int, str] | None:
        self._list(node)
        return self._tells(node, env)

    def _tells(self, node: ast.AST, env: dict) -> tuple[int, str] | None:
        if id(node) in self.skip:
            return None
        how = self._how(node, env)
        if how is not None:
            return getattr(node, "lineno", 0), how
        if isinstance(node, (ast.ListComp, ast.SetComp, ast.GeneratorExp, ast.DictComp)):
            env = self._bind(node.generators, env)
        for child in ast.iter_child_nodes(node):
            found = self._tells(child, env)
            if found is not None:
                return found
        return None

    def _scalar(self, e: ast.AST, env: dict) -> Held | None:
        """What e may be an ID itself through, or None."""
        c = self.carrier(e, env)
        return c if c is not None and c.kind == SCALAR else None

    def _how(self, node: ast.AST, env: dict) -> str | None:
        if isinstance(node, ast.Constant) and isinstance(node.value, str) and node.value in self.values:
            return f"the constant {node.value!r} names one symmetric ID"
        if isinstance(node, ast.Compare):
            operands = [node.left, *node.comparators]
            for i, op in enumerate(node.ops):
                if isinstance(op, (ast.Lt, ast.LtE, ast.Gt, ast.GtE)) and (h := self._first(operands[i:i + 2], env)) is not None:
                    return _ordered(h, node)
                if isinstance(op, (ast.In, ast.NotIn)) and (h := self._scalar(operands[i + 1], env)) is not None:
                    return _told(h, node)
        if isinstance(node, ast.Call):
            return self._call_how(node, env)
        if isinstance(node, ast.JoinedStr):
            h = self._first([v.value for v in node.values if isinstance(v, ast.FormattedValue)], env)
            if h is not None:
                return _told(h, node)
        if isinstance(node, ast.BinOp):
            found = [c for c in (self.carrier(node.left, env), self.carrier(node.right, env)) if c is not None]
            if found and (not isinstance(node.op, COLLECTING) or any(h.kind == SCALAR for h in found)):
                return _computed(next((h for h in found if h.kind == SCALAR), found[0]), node)
        if isinstance(node, ast.UnaryOp) and not isinstance(node.op, ast.Not) and (h := self.carrier(node.operand, env)) is not None:
            return _computed(h, node)
        if isinstance(node, ast.Subscript) and not _field_name(node.slice) and (h := self._scalar(node.value, env)) is not None:
            return _told(h, node)
        if isinstance(node, (ast.ListComp, ast.SetComp, ast.GeneratorExp, ast.DictComp)):
            inner = dict(env)
            for g in node.generators:
                if (h := self._scalar(g.iter, inner)) is not None:
                    return _told(h, g.iter)
                self._bind_target(g.target, g.iter, inner)
        if isinstance(node, ast.For) and (h := self._scalar(node.iter, env)) is not None:
            return _told(h, node.iter)
        return None

    def _call_how(self, e: ast.Call, env: dict) -> str | None:
        args = [*e.args, *(k.value for k in e.keywords)]
        h = self._first(args, env)
        if isinstance(e.func, ast.Name) and e.func.id not in env:
            name = e.func.id
            if name in ORDERING:
                return None if h is None else _sorted(name, h, e)
            if name in TELLING:
                return None if h is None else _told(h, e)
            if name in ITERATING and args and (s := self._scalar(args[0], env)) is not None:
                return _told(s, e)
            if name == "len":
                s = next((s for s in (self._scalar(a, env) for a in args) if s is not None), None)
                return None if s is None else _told(s, e)
            if name in self.defs:
                found = self._summary(name, self._kinds(name, e, env))[0]
                return None if found is None else f"{name} tells the IDs apart: {found}"
            if name in COUNTING or name in BUILDING:
                return None
            return None if h is None else _unread(h, name, e)
        if isinstance(e.func, ast.Attribute):
            if e.func.attr in COUNTING_METHODS or e.func.attr in BUILDING_METHODS:
                return None
            h = self.carrier(e.func.value, env) or h
            return None if h is None else _unread(h, e.func.attr, e)
        return None if h is None else _unread(h, _text(e.func), e)

    # -- the definitions ----------------------------------------------------------

    def _kinds(self, name: str, e: ast.Call, env: dict) -> tuple:
        """What each parameter of the definition name may hold, given what
        the arguments of the call e may."""
        fn = self.defs[name]
        params = [a.arg for a in fn.args.posonlyargs + fn.args.args]
        kinds = dict.fromkeys(params)

        def kind(a):
            c = self.carrier(a, env)
            return None if c is None else c.kind
        everything = tuple((p, SCALAR) for p in params)
        for i, a in enumerate(e.args):
            if isinstance(a, ast.Starred) or i >= len(params):
                if kind(a) is not None:
                    return everything
                continue
            kinds[params[i]] = kind(a)
        for k in e.keywords:
            if k.arg in kinds:
                kinds[k.arg] = kind(k.value)
            elif kind(k.value) is not None:
                return everything
        return tuple(kinds.items())

    def _summary(self, name: str, kinds: tuple) -> tuple[str | None, str | None]:
        return self._summary_of(self.defs[name], kinds)

    def _summary_of(self, fn, kinds: tuple) -> tuple[str | None, str | None]:
        """How the body of the function fn tells the IDs apart (or None),
        and what what it returns may hold (or None), its parameters holding
        what kinds says; a recursion is read to a fixed point, from a body
        that tells nothing apart and returns no ID."""
        key = (id(fn), kinds)
        if key in self.summaries:
            return self.summaries[key]
        self.summaries[key] = (None, None)
        known = len(self.summaries)
        while True:
            read = self._read(fn, {p: Held(p, k, f"{p} is given what may hold an ID") for p, k in kinds if k is not None})
            if read == self.summaries[key]:
                return read
            self.summaries[key] = read
            # What was read since assumed what key gave before.
            for later in list(self.summaries)[known:]:
                del self.summaries[later]

    def _read(self, fn, env: dict) -> tuple[str | None, str | None]:
        self._list(fn)
        if isinstance(fn, ast.Lambda):
            found = self._tells(fn.body, env)
            returned = self.carrier(fn.body, env)
            return (None if found is None else found[1]), (None if returned is None else returned.kind)
        grown = True
        while grown:
            before = {n: h.kind for n, h in env.items()}
            for node in ast.walk(fn):
                if isinstance(node, (ast.Assign, ast.AugAssign, ast.AnnAssign)) and node.value is not None:
                    targets = node.targets if isinstance(node, ast.Assign) else [node.target]
                    c = self.carrier(node.value, env)
                    if c is not None:
                        for n in (n for t in targets for n in ast.walk(t) if isinstance(n, ast.Name)):
                            j = _join([env.get(n.id), c])
                            env[n.id] = Held(n.id, j.kind, f"{n.id} is set to {_text(node.value)}, where {c.why}")
                elif isinstance(node, (ast.For, ast.comprehension)):
                    self._bind_target(node.target, node.iter, env)
            grown = {n: h.kind for n, h in env.items()} != before
        found = next((f for f in (self._tells(s, env) for s in fn.body) if f is not None), None)
        returned = _join([self.carrier(n.value, env) for n in ast.walk(fn) if isinstance(n, ast.Return) and n.value is not None])
        return (None if found is None else found[1]), (None if returned is None else returned.kind)


def _derived(base: Held, table: dict, what: str) -> Held | None:
    """What a part of base table names holds, or None."""
    kind = table[base.kind]
    return None if kind is None else Held(base.name, kind, f"{what}, where {base.why}")


def _field_name(key: ast.AST) -> bool:
    """Whether key names a field: a string constant."""
    return isinstance(key, ast.Constant) and isinstance(key.value, str)


def _ordered(h: Held, node: ast.AST) -> str:
    return f"{h.name} is ordered by {_text(node)}; {h.why}"


def _sorted(fn: str, h: Held, node: ast.AST) -> str:
    return f"{fn} orders {h.name} in {_text(node)}; {h.why}"


def _told(h: Held, node: ast.AST) -> str:
    return f"{h.name} is read by what tells an ID by its spelling, code or hash, in {_text(node)}; {h.why}"


def _computed(h: Held, node: ast.AST) -> str:
    return f"{h.name} is computed with, as a number is, in {_text(node)}; {h.why}"


def _unread(h: Held, fn: str, node: ast.AST) -> str:
    return f"{h.name} is given to {fn}, which is neither a definition nor a builtin that keeps the IDs, in {_text(node)}; {h.why}"
