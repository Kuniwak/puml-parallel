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


# Builtins whose result holds no ID whatever they are given.
COUNTING = frozenset({"len", "sum", "abs", "all", "any", "bool", "at"})
# Builtins whose result holds an ID when what they are given does.
BUILDING = frozenset({"set", "frozenset", "tuple", "list", "dict", "FrozenMap", "range"})
# Builtins that order what they are given.
ORDERING = frozenset({"sorted", "min", "max"})
# Builtins that tell an ID by what it is: its spelling, its code or its hash.
TELLING = frozenset({"ord", "chr", "hash", "id", "str", "repr", "ascii", "format", "int", "float", "bytes"})
# Methods whose result holds no ID, and those whose result holds an ID when
# their object or what they are given does.
COUNTING_METHODS = frozenset({"issubset", "issuperset", "isdisjoint", "count"})
BUILDING_METHODS = frozenset({"values", "keys", "items", "get", "union", "intersection", "difference", "symmetric_difference", "copy"})

# What a name may hold: an ID (CARRY), or a map keyed by IDs (MAP).
CARRY, MAP = "carry", "map"


def definitions(trees) -> dict[str, ast.FunctionDef]:
    """The functions defined at the top of the modules trees, by name."""
    return {n.name: n for tree in trees for n in getattr(tree, "body", []) if isinstance(n, ast.FunctionDef)}


def tells_apart(tree: ast.AST, params: set[str], maps: set[str], groups: list[frozenset],
                defs: dict[str, ast.FunctionDef] | None = None) -> tuple[int, str] | None:
    """Where and how tree tells two IDs of a group apart, the params ranging
    over them and the maps keyed by them; None when it does not.

    A constant naming one ID does, unless it is in a literal listing every
    ID of its group, as a domain does. So does ordering (<, <=, >, >=,
    sorted, min, max) what may hold an ID, reading it with a builtin that
    tells an ID by its spelling, code or hash (ord, hash, str, int, a
    format, ...), and giving it to a function that is neither a definition
    nor a builtin that keeps the IDs. What may hold an ID is a param, a map,
    an element or entry of what may, and what is built of them without a
    call; a value a map holds and a field read by its name (r.x, r["x"])
    do not, as a key is not itself ordered. A call of a definition, one of defs, gives what may hold an ID
    when what it returns may, given which of its arguments may; its body is
    read by these rules, a recursion to a fixed point, and tells the IDs
    apart when it does. A call of len, sum, abs, all, any or bool gives no
    ID."""
    return _Reader(groups, defs or {}).tells(tree, {**{m: MAP for m in maps}, **{p: CARRY for p in params}})


class _Reader:
    def __init__(self, groups: list[frozenset], defs: dict[str, ast.FunctionDef]):
        self.groups = groups
        self.values = frozenset().union(*groups) if groups else frozenset()
        self.defs = defs
        self.summaries: dict = {}
        self.reading: set = set()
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

    def carrier(self, e: ast.AST, env: dict) -> str | None:
        """The name through which e may hold an ID, or None."""
        if isinstance(e, ast.Name):
            return e.id if e.id in env else None
        if isinstance(e, ast.Subscript):
            if isinstance(e.value, ast.Name) and env.get(e.value.id) == MAP or _field_name(e.slice):
                return None
            return self.carrier(e.value, env)
        if isinstance(e, ast.Attribute):
            return None
        if isinstance(e, (ast.Starred, ast.NamedExpr)):
            return self.carrier(e.value, env)
        if isinstance(e, ast.Call):
            return self._call_carrier(e, env)
        if isinstance(e, ast.UnaryOp) and not isinstance(e.op, ast.Not):
            return self.carrier(e.operand, env)
        if isinstance(e, ast.BinOp):
            return self.carrier(e.left, env) or self.carrier(e.right, env)
        if isinstance(e, ast.IfExp):
            return self.carrier(e.body, env) or self.carrier(e.orelse, env)
        if isinstance(e, (ast.Tuple, ast.List, ast.Set)):
            return self._first(e.elts, env)
        if isinstance(e, ast.Dict):
            return self._first([k for k in e.keys if k is not None] + e.values, env)
        if isinstance(e, (ast.ListComp, ast.SetComp, ast.GeneratorExp)):
            return self.carrier(e.elt, self._bind(e.generators, env))
        if isinstance(e, ast.DictComp):
            inner = self._bind(e.generators, env)
            return self.carrier(e.key, inner) or self.carrier(e.value, inner)
        return None

    def _first(self, es, env: dict) -> str | None:
        return next((n for n in (self.carrier(e, env) for e in es) if n is not None), None)

    def _bind(self, generators, env: dict) -> dict:
        """env with the targets of generators, holding an ID when what they
        iterate may."""
        env = dict(env)
        for g in generators:
            if self.carrier(g.iter, env) is not None:
                env.update({n.id: CARRY for n in ast.walk(g.target) if isinstance(n, ast.Name)})
        return env

    def _call_carrier(self, e: ast.Call, env: dict) -> str | None:
        args = [*e.args, *(k.value for k in e.keywords)]
        if isinstance(e.func, ast.Name):
            name = e.func.id
            if name in env:
                return None
            if name in self.defs:
                if not self._summary(name, self._kinds(name, e, env))[1]:
                    return None
                return self._first(args, env) or name
            if name in BUILDING or name in ORDERING:
                return self._first(args, env)
            return None
        if isinstance(e.func, ast.Attribute) and e.func.attr in BUILDING_METHODS:
            obj = e.func.value
            if e.func.attr in ("values", "get") and isinstance(obj, ast.Name) and env.get(obj.id) == MAP:
                return None
            return self.carrier(obj, env) or self._first(args, env)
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

    def _how(self, node: ast.AST, env: dict) -> str | None:
        if isinstance(node, ast.Constant) and isinstance(node.value, str) and node.value in self.values:
            return f"the constant {node.value!r} names one symmetric ID"
        if isinstance(node, ast.Compare) and any(isinstance(op, (ast.Lt, ast.LtE, ast.Gt, ast.GtE)) for op in node.ops):
            n = self._first([node.left, *node.comparators], env)
            if n is not None:
                return f"{n} is ordered"
        if isinstance(node, ast.Call):
            return self._call_how(node, env)
        if isinstance(node, ast.JoinedStr):
            n = self._first([v.value for v in node.values if isinstance(v, ast.FormattedValue)], env)
            if n is not None:
                return _told(n)
        if isinstance(node, ast.BinOp) and isinstance(node.op, (ast.Add, ast.Mod)):
            for a, b in ((node.left, node.right), (node.right, node.left)):
                if isinstance(a, ast.Constant) and isinstance(a.value, str) and (n := self.carrier(b, env)) is not None:
                    return _told(n)
        return None

    def _call_how(self, e: ast.Call, env: dict) -> str | None:
        n = self._first([*e.args, *(k.value for k in e.keywords)], env)
        if isinstance(e.func, ast.Name) and e.func.id not in env:
            name = e.func.id
            if name in ORDERING:
                return None if n is None else f"{name} orders {n}"
            if name in TELLING:
                return None if n is None else _told(n)
            if name in self.defs:
                found = self._summary(name, self._kinds(name, e, env))[0]
                return None if found is None else f"{name} tells the IDs apart: {found}"
            if name in COUNTING or name in BUILDING:
                return None
            return None if n is None else _unread(n, name)
        if isinstance(e.func, ast.Attribute):
            if e.func.attr in COUNTING_METHODS or e.func.attr in BUILDING_METHODS:
                return None
            n = self.carrier(e.func.value, env) or n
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
            if isinstance(a, ast.Name) and env.get(a.id) == MAP:
                return MAP
            return CARRY if self.carrier(a, env) is not None else None
        everything = tuple((p, CARRY) for p in params)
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

    def _summary(self, name: str, kinds: tuple) -> tuple[str | None, bool]:
        """How the body of the definition name tells the IDs apart (or
        None), and whether what it returns may hold an ID, its parameters
        holding what kinds says; a recursion is read to a fixed point, from
        a body that tells nothing apart and returns no ID."""
        key = (name, kinds)
        if key in self.summaries:
            return self.summaries[key]
        self.summaries[key] = (None, False)
        known = len(self.summaries)
        while True:
            read = self._read(self.defs[name], {p: k for p, k in kinds if k is not None})
            if read == self.summaries[key]:
                return read
            self.summaries[key] = read
            # What was read since assumed what key gave before.
            for later in list(self.summaries)[known:]:
                del self.summaries[later]

    def _read(self, fn: ast.FunctionDef, env: dict) -> tuple[str | None, bool]:
        self._list(fn)
        grown = True
        while grown:
            before = len(env)
            for node in ast.walk(fn):
                if isinstance(node, (ast.Assign, ast.AugAssign, ast.AnnAssign)) and node.value is not None:
                    targets = node.targets if isinstance(node, ast.Assign) else [node.target]
                    if self.carrier(node.value, env) is not None:
                        env.update({n.id: CARRY for t in targets for n in ast.walk(t) if isinstance(n, ast.Name)})
                elif isinstance(node, (ast.For, ast.comprehension)) and self.carrier(node.iter, env) is not None:
                    env.update({n.id: CARRY for n in ast.walk(node.target) if isinstance(n, ast.Name)})
            grown = len(env) != before
        found = next((f for f in (self._tells(s, env) for s in fn.body) if f is not None), None)
        returns = any(isinstance(n, ast.Return) and n.value is not None and self.carrier(n.value, env) is not None
                      for n in ast.walk(fn))
        return (None if found is None else found[1]), returns


def _field_name(key: ast.AST) -> bool:
    """Whether key names a field: a string constant."""
    return isinstance(key, ast.Constant) and isinstance(key.value, str)


def _told(name: str) -> str:
    return f"{name} is read by what tells an ID by its spelling, code or hash"


def _unread(name: str, fn: str) -> str:
    return f"{name} is given to {fn}, which is neither a definition nor a builtin that keeps the IDs"
