"""The product of the values of fields enumerated depth first, a prefix
dropped as soon as a step of it fails, asked as asking every complete
tuple would (csdfbmc.explore, the received fields of an event)."""
from __future__ import annotations

from collections.abc import Callable, Iterator

from csdfbmc.values import kind_key

# A step of the prefixes of one length: given the prefix and what the
# steps of the shorter prefixes bound, what it binds besides; when it
# rejects the prefix, the kind of what rejected it (explore.conjunct_kind),
# or None.
Step = Callable[[tuple, dict], "dict | str | None"]


def pruned_product(levels: list[Callable[[tuple], list]], steps: list[Step | None],
                   on_prune: Callable[[tuple, str], None] = lambda prefix, kind: None,
                   on_level: Callable[[tuple, list], None] = lambda prefix, values: None) -> Iterator[tuple[tuple, dict]]:
    """The tuples of the product levels give, in order, each with what the
    steps bound of it: levels[d] gives the values at depth d after the
    prefix so far. steps[d], when not None, is asked of the prefixes of
    length d, with what the steps of the shorter ones bound; it is asked of
    a prefix once, at the first complete tuple below it, the shallowest
    first, so that the steps are asked in the order asking them of every
    complete tuple would, but not again, and never of a prefix no complete
    tuple extends. A prefix it rejects is told on_prune, with the kind the
    step gave ("" for None), and nothing below it is enumerated further.
    on_level is told the values a level gave after a prefix once every
    tuple below it was enumerated, when no step rejected it or a shorter
    one."""
    n = len(levels)
    # verdicts[d]: None unasked, False rejected, else what steps[d] bound;
    # kinds[d]: the kind of what rejected the prefix of length d.
    verdicts: list = [None] * (n + 1)
    kinds: list = [""] * (n + 1)
    prefix: list = []

    def bound_at() -> tuple[int | None, dict]:
        bound: dict = {}
        for d in range(n + 1):
            if steps[d] is None:
                continue
            if verdicts[d] is None:
                got = steps[d](tuple(prefix[:d]), dict(bound))
                if got is None or isinstance(got, str):
                    verdicts[d], kinds[d] = False, got or ""
                else:
                    verdicts[d] = got
            if verdicts[d] is False:
                return d, bound
            bound.update(verdicts[d])
        return None, bound

    def grow(d: int) -> Iterator[tuple[tuple, dict]]:
        if d == n:
            at, bound = bound_at()
            if at is None:
                yield tuple(prefix), bound
            else:
                on_prune(tuple(prefix[:at]), kinds[at])
            return
        values = levels[d](tuple(prefix))
        for v in values:
            prefix.append(v)
            verdicts[d + 1] = None
            yield from grow(d + 1)
            prefix.pop()
            if False in verdicts[:d + 1]:
                return
        if False not in verdicts[:d + 1]:
            on_level(tuple(prefix), values)

    yield from grow(0)


def keys_among(values: list, m) -> list:
    """The values m has as keys, in values' order; the first of values
    when it has none, so that a step reading the level still meets one
    value and can reject it (csdfbmc.explore, a level drawn from a map)."""
    return [v for v in values if v in m] or values[:1]


def joined(given: list[tuple[tuple, list]]) -> list[dict]:
    """The natural join of the valuations of given, each the depths it
    gives and its valuations, each a value per depth: every entry, a map of
    depths to values, made of one valuation of each that agree on the
    depths more than one gives, values told apart by kind_key; a
    duplicate is one entry. With none given, the one empty entry."""
    entries: list[dict] = [{}]
    for depths, valuations in given:
        out: dict = {}
        for e in entries:
            for v in valuations:
                if all(d not in e or kind_key(e[d]) == kind_key(x) for d, x in zip(depths, v)):
                    entry = {**e, **dict(zip(depths, v))}
                    out.setdefault(kind_key(tuple(sorted(entry.items()))), entry)
        entries = list(out.values())
    return entries


def entry_levels(values: dict[int, list], entries) -> dict[int, Callable[[tuple], list]]:
    """The levels values names, by their depths, drawn from entries: each
    entry gives a value at every one of those depths, and the level at a
    depth gives, after a prefix, the values of its list that the entries
    agreeing with the prefix at the shallower of those depths give, in the
    list's order; the first of its list when none does, so that a step
    reading the level still meets one value and can reject it. A value an
    entry gives outside the list of its depth makes the entry give none.
    Values are told apart by kind_key."""
    ordered = sorted(values)
    at = {d: {kind_key(v): n for n, v in enumerate(values[d])} for d in ordered}
    places = set()
    for got in entries:
        p = tuple(at[d].get(kind_key(got[d])) for d in ordered)
        if None not in p:
            places.add(p)

    def level(s: int) -> Callable[[tuple], list]:
        vs = values[ordered[s]]

        def of(prefix: tuple) -> list:
            head = tuple(at[d][kind_key(prefix[d])] for d in ordered[:s])
            return [vs[n] for n in sorted({p[s] for p in places if p[:s] == head})] or vs[:1]
        return of
    return {d: level(s) for s, d in enumerate(ordered)}
