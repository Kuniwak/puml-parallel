"""Symmetry reduction as DRIVER_ja.md lets a bounded model checker do it (DEFS_ja.md#対称判定子).

The driver records one state of those the maps of the model's permuter map onto each other. The permuter, which the glue
writes from the symmetry judges of DEFS, permutes the values of a symmetric type within the classes the judge splits
them into; it works on the language's values, never on JSON.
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


def rename_state(r, s):
    """The state s, a pair of a state ID and the value of its one state variable, with the renaming r applied."""
    return (s[0], r.get(s[1], s[1]))


def rename_event(r, b):
    """The visible event b with the renaming r applied to its field, if it has one."""
    return b[:1] + tuple(r.get(v, v) for v in b[1:])


def permuter(values, is_symmetric, permute_state, permute_event):
    """The permuter (perms_finite of Model_Spec) a glue gives a model whose symmetric type has the values: every
    permutation within the classes, the identity among them, as the pair of a map of states and a map of visible events.
    permute_state and permute_event apply a renaming of the values to a state and to a visible event."""
    maps = [(lambda s, r=r: permute_state(r, s), lambda b, r=r: permute_event(r, b))
            for r in renamings(classes(values, is_symmetric))]
    return lambda s: maps


def canonical(x, maps):
    """The least of x and what the maps map it onto (by repr, a total order on the examples)."""
    return min([x] + [f(x) for f in maps], key=repr)


def reachable(m, perms=lambda s: []):
    """The states BMC visits from the initial states, recording one state of those the permuter perms maps onto each
    other; a permuter that gives no maps leaves the search a full one."""
    norm = lambda s: canonical(s, [f for f, _ in perms(s)])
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
