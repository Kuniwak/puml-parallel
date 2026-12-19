"""Symmetry reduction as DRIVER_ja.md lets a bounded model checker do it (DEFS_ja.md#対称判定子).

The driver splits the values of a symmetric type it knows (from the inputs and the initial states) into classes by the
symmetry predicate, and records one state of those a renaming within the classes maps onto each other. The renaming
is applied to the language's values (the glue's permuter), never to JSON.
"""
from itertools import permutations, product

from step import step


def judge(ty, named):
    """The symmetry judge of the type ty, a type name or ("tuple", a, b) or ("dict", k, v); named gives the judge of a
    type name, the one DEFS names. A tuple's values are judged in place; two dicts, by some bijection of their keys
    under which each key and its value are judged true with those they are mapped to."""
    if isinstance(ty, tuple) and ty[0] == "tuple":
        a, b = judge(ty[1], named), judge(ty[2], named)
        return lambda v, w: a(v[0], w[0]) and b(v[1], w[1])
    if isinstance(ty, tuple) and ty[0] == "dict":
        k, x = judge(ty[1], named), judge(ty[2], named)

        def dicts(d, e):
            keys = list(d)
            return len(d) == len(e) and any(all(k(a, f) and x(d[a], e[f]) for a, f in zip(keys, p))
                                            for p in permutations(list(e)))
        return dicts
    return named(ty)


def classes(values, is_symmetric):
    """The values split into classes by the predicate, each class in the order its values first appear."""
    out = []
    for v in values:
        for c in out:
            if is_symmetric(c[0], v):
                c.append(v)
                break
        else:
            out.append([v])
    return out


def renamings(cs):
    """Every renaming that maps each class onto itself, as a dict."""
    for perms in product(*(permutations(c) for c in cs)):
        yield {v: w for c, p in zip(cs, perms) for v, w in zip(c, p)}


def canonical(s, cs, permute):
    """The least of the states a renaming within the classes maps s onto (by repr, a total order on the examples)."""
    return min((permute(r, s) for r in renamings(cs)), key=repr)


def reachable(m, permute=None, cs=()):
    """The states BMC visits from the initial states, recording one state per renaming class when permute is given."""
    norm = (lambda s: canonical(s, cs, permute)) if permute else (lambda s: s)
    seen = {norm(s) for s in m.init()}
    todo = list(seen)
    while todo:
        s = todo.pop()
        for _, _, t in step(m, s):
            t = norm(t)
            if t not in seen:
                seen.add(t)
                todo.append(t)
    return seen
