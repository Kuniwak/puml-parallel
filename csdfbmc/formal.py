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
# Builtins whose result is a collection holding an ID when what they are
# given holds one.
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

# What a name may hold: an ID itself (SCALAR), IDs inside a collection or a
# record (CARRY), IDs as the keys of a map whose values hold none (MAP), or
# IDs as its keys and in its values (VALUED).
SCALAR, CARRY, MAP, VALUED = "scalar", "carry", "map", "valued"


def definitions(trees) -> dict[str, ast.FunctionDef]:
    """The functions defined at the top of the modules trees, by name."""
    return {n.name: n for tree in trees for n in getattr(tree, "body", []) if isinstance(n, ast.FunctionDef)}


def tells_apart(tree: ast.AST, params: set[str], maps: set[str], groups: list[frozenset],
                defs: dict[str, ast.FunctionDef] | None = None, fields=None, valued=None, scalars=None) -> tuple[int, str] | None:
    """Where and how tree tells two IDs of a group apart, the params ranging
    over them and the maps keyed by them; None when it does not.

    What may hold an ID admits ==, !=, membership, use as a map key, and
    being passed and built into a collection; anything else tells the IDs
    apart. So a constant naming one ID does, unless it is in a literal
    listing every ID of its group, as a domain does; so does ordering
    (<, <=, >, >=, sorted, min, max) what may hold an ID, computing with
    it (arithmetic; set algebra and concatenation of collections keep the
    IDs), reading it by its spelling, code or hash (ord, hash, str, int, a
    format, len of an ID, indexing or iterating an ID, `in` an ID), and
    giving it to a function that is neither a definition nor a builtin that
    keeps the IDs.

    What may hold an ID: a param (an ID itself when in scalars, every param
    when scalars is None, a collection holding IDs otherwise), a map (whose
    values hold one when in valued, every map when valued is None), an
    element of either, a field of either named in fields (every field when
    fields is None), and what is built of them. A call of a definition, one
    of defs, gives what may hold an ID when what it returns may, given what
    its arguments may hold; its body is read by these rules, a recursion to
    a fixed point."""
    env = {m: VALUED if valued is None or m in valued else MAP for m in maps}
    env.update({p: SCALAR if scalars is None or p in scalars else CARRY for p in params})
    return _Reader(groups, defs or {}, fields).tells(tree, env)


def function_tells_apart(fn: ast.FunctionDef | ast.Lambda, kinds: list, groups: list[frozenset],
                         defs: dict[str, ast.FunctionDef] | None = None, fields=None) -> str | None:
    """How the function fn tells two IDs of a group apart, its parameters
    holding what kinds says in order (SCALAR, CARRY, MAP, VALUED or None),
    read by the rules of tells_apart; None when it does not."""
    params = [a.arg for a in fn.args.posonlyargs + fn.args.args]
    return _Reader(groups, defs or {}, fields)._summary_of(fn, tuple(zip(params, kinds)))[0]


def _join(found) -> tuple[str, str] | None:
    """What holds an ID of found: the first name, an ID itself when any may
    be one."""
    found = [f for f in found if f is not None]
    if not found:
        return None
    return found[0][0], SCALAR if any(k == SCALAR for _, k in found) else CARRY


class _Reader:
    def __init__(self, groups: list[frozenset], defs: dict[str, ast.FunctionDef], fields):
        self.groups = groups
        self.values = frozenset().union(*groups) if groups else frozenset()
        self.defs = defs
        self.fields = None if fields is None else frozenset(fields)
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

    def carrier(self, e: ast.AST, env: dict) -> tuple[str, str] | None:
        """The name through which e may hold an ID, and what it holds, or
        None."""
        if isinstance(e, ast.Name):
            return (e.id, env[e.id]) if e.id in env else None
        if isinstance(e, ast.Subscript):
            base = self.carrier(e.value, env)
            if base is None:
                return None
            if _field_name(e.slice):
                return self._field(base, e.slice.value)
            return None if base[1] == MAP else (base[0], SCALAR)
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

    def _field(self, base: tuple[str, str], name: str) -> tuple[str, str] | None:
        """What the field name of what base holds may hold: an ID, when
        fields names it."""
        return (base[0], SCALAR) if self.fields is None or name in self.fields else None

    def _collection(self, es, env: dict) -> tuple[str, str] | None:
        n = self._first(es, env)
        return None if n is None else (n, CARRY)

    def _first(self, es, env: dict) -> str | None:
        return next((c[0] for c in (self.carrier(e, env) for e in es) if c is not None), None)

    def _bind(self, generators, env: dict) -> dict:
        """env with the targets of generators, each an ID when what they
        iterate may hold one."""
        env = dict(env)
        for g in generators:
            if self.carrier(g.iter, env) is not None:
                env.update({n.id: SCALAR for n in ast.walk(g.target) if isinstance(n, ast.Name)})
        return env

    def _call_carrier(self, e: ast.Call, env: dict) -> tuple[str, str] | None:
        args = [*e.args, *(k.value for k in e.keywords)]
        if isinstance(e.func, ast.Name):
            name = e.func.id
            if name in env:
                return None
            if name in self.defs:
                kind = self._summary(name, self._kinds(name, e, env))[1]
                return None if kind is None else (self._first(args, env) or name, kind)
            if name in BUILDING or name == "sorted":
                return self._collection(args, env)
            if name in ("min", "max"):
                n = self._first(args, env)
                return None if n is None else (n, SCALAR)
            return None
        if isinstance(e.func, ast.Attribute) and e.func.attr in BUILDING_METHODS:
            obj = self.carrier(e.func.value, env)
            method = e.func.attr
            if method in ("values", "get") and obj is not None and obj[1] == MAP:
                return None
            n = obj[0] if obj is not None else self._first(args, env)
            if n is None:
                return None
            return n, SCALAR if method == "get" else CARRY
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

    def _scalar(self, e: ast.AST, env: dict) -> str | None:
        """The name through which e may be an ID itself, or None."""
        c = self.carrier(e, env)
        return c[0] if c is not None and c[1] == SCALAR else None

    def _how(self, node: ast.AST, env: dict) -> str | None:
        if isinstance(node, ast.Constant) and isinstance(node.value, str) and node.value in self.values:
            return f"the constant {node.value!r} names one symmetric ID"
        if isinstance(node, ast.Compare):
            operands = [node.left, *node.comparators]
            for i, op in enumerate(node.ops):
                if isinstance(op, (ast.Lt, ast.LtE, ast.Gt, ast.GtE)):
                    n = self._first(operands[i:i + 2], env)
                    if n is not None:
                        return f"{n} is ordered"
                if isinstance(op, (ast.In, ast.NotIn)) and (n := self._scalar(operands[i + 1], env)) is not None:
                    return _told(n)
        if isinstance(node, ast.Call):
            return self._call_how(node, env)
        if isinstance(node, ast.JoinedStr):
            n = self._first([v.value for v in node.values if isinstance(v, ast.FormattedValue)], env)
            if n is not None:
                return _told(n)
        if isinstance(node, ast.BinOp):
            found = [c for c in (self.carrier(node.left, env), self.carrier(node.right, env)) if c is not None]
            if found and (not isinstance(node.op, COLLECTING) or any(k == SCALAR for _, k in found)):
                return _computed(found[0][0])
        if isinstance(node, ast.UnaryOp) and not isinstance(node.op, ast.Not) and (c := self.carrier(node.operand, env)) is not None:
            return _computed(c[0])
        if isinstance(node, ast.Subscript) and not _field_name(node.slice) and (n := self._scalar(node.value, env)) is not None:
            return _told(n)
        if isinstance(node, (ast.ListComp, ast.SetComp, ast.GeneratorExp, ast.DictComp)):
            inner = dict(env)
            for g in node.generators:
                if (n := self._scalar(g.iter, inner)) is not None:
                    return _told(n)
                inner = self._bind([g], inner)
        if isinstance(node, ast.For) and (n := self._scalar(node.iter, env)) is not None:
            return _told(n)
        return None

    def _call_how(self, e: ast.Call, env: dict) -> str | None:
        args = [*e.args, *(k.value for k in e.keywords)]
        n = self._first(args, env)
        if isinstance(e.func, ast.Name) and e.func.id not in env:
            name = e.func.id
            if name in ORDERING:
                return None if n is None else f"{name} orders {n}"
            if name in TELLING:
                return None if n is None else _told(n)
            if name in ITERATING and args and (s := self._scalar(args[0], env)) is not None:
                return _told(s)
            if name == "len":
                s = next((s for s in (self._scalar(a, env) for a in args) if s is not None), None)
                return None if s is None else _told(s)
            if name in self.defs:
                found = self._summary(name, self._kinds(name, e, env))[0]
                return None if found is None else f"{name} tells the IDs apart: {found}"
            if name in COUNTING or name in BUILDING:
                return None
            return None if n is None else _unread(n, name)
        if isinstance(e.func, ast.Attribute):
            if e.func.attr in COUNTING_METHODS or e.func.attr in BUILDING_METHODS:
                return None
            obj = self.carrier(e.func.value, env)
            n = obj[0] if obj is not None else n
            return None if n is None else _unread(n, e.func.attr)
        if isinstance(e.func, ast.Name):
            return None if n is None else _unread(n, e.func.id)
        return None if n is None else _unread(n, "a function")

    # -- the definitions ----------------------------------------------------------

    def _kinds(self, name: str, e: ast.Call, env: dict) -> tuple:
        """What each parameter of the definition name may hold, given what
        the arguments of the call e may."""
        fn = self.defs[name]
        params = [a.arg for a in fn.args.posonlyargs + fn.args.args]
        kinds = dict.fromkeys(params)

        def kind(a):
            c = self.carrier(a, env)
            return None if c is None else c[1]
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
            read = self._read(fn, {p: k for p, k in kinds if k is not None})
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
            return (None if found is None else found[1]), (None if returned is None else returned[1])
        grown = True
        while grown:
            before = dict(env)
            for node in ast.walk(fn):
                if isinstance(node, (ast.Assign, ast.AugAssign, ast.AnnAssign)) and node.value is not None:
                    targets = node.targets if isinstance(node, ast.Assign) else [node.target]
                    c = self.carrier(node.value, env)
                    if c is not None:
                        for n in (n for t in targets for n in ast.walk(t) if isinstance(n, ast.Name)):
                            env[n.id] = SCALAR if SCALAR in (c[1], env.get(n.id)) else c[1]
                elif isinstance(node, (ast.For, ast.comprehension)) and self.carrier(node.iter, env) is not None:
                    env.update({n.id: SCALAR for n in ast.walk(node.target) if isinstance(n, ast.Name)})
            grown = env != before
        found = next((f for f in (self._tells(s, env) for s in fn.body) if f is not None), None)
        returned = _join([self.carrier(n.value, env) for n in ast.walk(fn) if isinstance(n, ast.Return) and n.value is not None])
        return (None if found is None else found[1]), (None if returned is None else returned[1])


def _field_name(key: ast.AST) -> bool:
    """Whether key names a field: a string constant."""
    return isinstance(key, ast.Constant) and isinstance(key.value, str)


def _told(name: str) -> str:
    return f"{name} is read by what tells an ID by its spelling, code or hash"


def _computed(name: str) -> str:
    return f"{name} is computed with, as a number is"


def _unread(name: str, fn: str) -> str:
    return f"{name} is given to {fn}, which is neither a definition nor a builtin that keeps the IDs"
