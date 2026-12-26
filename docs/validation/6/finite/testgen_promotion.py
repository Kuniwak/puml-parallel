"""A prototype: planning tests for a promoted diagram without exploring the places of the whole.

The places of the whole grow as the product of what the instances can be. Their parts do not: each edge of a local diagram
and each state it could wrongly lead to is met by one instance, and what a Promotion adds concerns two instances at a time.
So the planner lists items of these two sorts, and searches the sequences of the whole that cover them. A sequence is one
the whole can take: a sync or a constrain that is in the way is met by moving the instances it asks about first.

The items, for a dictionary d, a local state q, a local event e and the local state t that e leads to from q:
  edge d q e       e is taken from q
  pair d q e x     after it, something can be done in t and not in x, or the reverse: t is not mistaken for x
  beside d q e     e is taken from q with another instance in d: it is still there after it
  twin d q e       e is taken from q with another instance in d that could take e: it stays where it is
and for an event c of the whole:
  half c i         the other parts of the sync c have instances that take it, and the part i has one that does not
  apart c          the parts of c have instances that take it, of keys that differ where c asks for one key
  held c           instances take every part of c, and the constrain on c does not hold
What it misses: a fault that needs three instances. Limits of the prototype: a local diagram is deterministic, and the
search brings one instance after another to where it is needed, so that it gives up an item, which stays in left, when only
another order leads there.
"""
import random
from collections import deque
from itertools import product

WAYS = 3   # how many ways to a goal are tried
DEPTH = 3  # how many syncs and constrains in the way of one another are followed


class System:
    """A global state gives the local state of each instance, None for no instance: that of key k in dictionary d is at
    d * keys + k. locals_[d] gives of each local state the local events it takes and where they lead.

    events gives of each event c of the whole its parts, a (dictionary, local event) each: more than one is a sync. An
    event that happens is (c, the key of each part); two parts of one dictionary take different keys. groups gives of
    the events whose keys are not all free the lists of the parts that take one key. constrains gives the dictionary an
    event looks at, and the states its instance of the first part's key may be in."""

    def __init__(self, locals_, events, groups, constrains, keys):
        self.locals, self.events, self.constrains, self.keys = locals_, events, constrains, keys
        self.tied = set(groups)
        self.groups = {c: groups.get(c) or [[i] for i in range(len(parts))] for c, parts in events.items()}
        self.uses = {}  # of each (dictionary, local event), the (event, part) it is
        for c, parts in events.items():
            for i, part in enumerate(parts):
                self.uses.setdefault(part, []).append((c, i))
        self.initial = (None,) * (len(locals_) * keys)

    def takes(self, g, c, i, k):
        d, e = self.events[c][i]
        return e in self.locals[d][g[d * self.keys + k]]

    def holds(self, g, c, k):
        if c not in self.constrains:
            return True
        d, states = self.constrains[c]
        return g[d * self.keys + k] in states

    def choices(self, g, c, fixed=None, but=None, free=False):
        """The keys whose instances take every part of c, the constrain aside: with the key fixed[1] for the part fixed[0],
        with an instance that does not take the part but, and, if free, whether or not the keys agree where they must."""
        parts = self.events[c]
        groups = [[i] for i in range(len(parts))] if free else self.groups[c]
        each = [[k for k in (range(self.keys) if fixed is None or fixed[0] not in group else (fixed[1],))
                 if all(self.takes(g, c, i, k) != (i == but) for i in group)] for group in groups]
        for chosen in product(*each):
            keys = [0] * len(parts)
            for group, k in zip(groups, chosen):
                for i in group:
                    keys[i] = k
            if self.distinct(c, keys):
                yield tuple(keys)

    def distinct(self, c, keys):
        instances = [(d, k) for (d, _), k in zip(self.events[c], keys)]
        return len(set(instances)) == len(instances)

    def agree(self, c, keys):
        return all(len({keys[i] for i in group}) == 1 for group in self.groups[c])

    def can(self, g, event):
        c, keys = event
        return (self.distinct(c, keys) and self.agree(c, keys) and self.holds(g, c, keys[0])
                and all(self.takes(g, c, i, k) for i, k in enumerate(keys)))

    def possible(self, g, d, e, k):
        """Whether the instance k of d can take e in some event of the whole."""
        return e in self.locals[d][g[d * self.keys + k]] and any(
            self.holds(g, c, keys[0]) for c, i in self.uses.get((d, e), ()) for keys in self.choices(g, c, (i, k)))

    def fire(self, g, event):
        c, keys = event
        g = list(g)
        for (d, e), k in zip(self.events[c], keys):
            i = d * self.keys + k
            g[i] = self.locals[d][g[i]][e]
        return tuple(g)


class Planner:
    """extend() adds the best way it finds to an item, on the sequence at hand or on a new one, until none is found."""

    def __init__(self, system, sample=10, seed=0):
        self.system, self.sample = system, sample
        self.paths = [{q: self._paths(g, q) for q in g} for g in system.locals]
        self.looking = [[c for c, (e, _) in system.constrains.items() if e == d] for d in range(len(system.locals))]
        self.items = set(self._items())
        self.meetings = {item for item in self.items if item[0] in ("half", "apart", "held")}
        self.left = set(self.items)       # not covered; at the end, those no way was found to
        queue = sorted(self.items, key=repr)
        random.Random(seed).shuffle(queue)
        self.queue = deque(sorted(queue, key=lambda item: item[0] == "pair"))
        self.sequences, self.events = [[]], 0
        self.at, self.open = system.initial, []
        self.left -= self._seen_at(self.at, [])[0]

    def _items(self):
        s = self.system
        for d, g in enumerate(s.locals):
            for q, out in g.items():
                for c, t in out.items():
                    yield "edge", d, q, c
                    for x in g:
                        if self._telling(d, t, x) is not None:
                            yield "pair", d, q, c, x
                    if s.keys > 1:
                        yield "beside", d, q, c
                        if q is not None:
                            yield "twin", d, q, c
        for c, parts in s.events.items():
            if len(parts) > 1:
                yield from (("half", c, i) for i in range(len(parts)))
        if s.keys > 1:
            yield from (("apart", c) for c in s.tied)
        for c in s.constrains:
            yield "held", c

    @staticmethod
    def _paths(g, q, blocked=()):
        """The shortest events from q to each local state, without the blocked edges (state, event)."""
        paths, queue = {q: ()}, deque([q])
        while queue:
            x = queue.popleft()
            for c, t in g[x].items():
                if t not in paths and (x, c) not in blocked:
                    paths[t] = paths[x] + (c,)
                    queue.append(t)
        return paths

    def _telling(self, d, t, x):
        """The shortest events both states can take after which they can do different things, and one of these."""
        g, seen, queue = self.system.locals[d], {(t, x)}, deque([(t, x, ())])
        while queue:
            a, b, path = queue.popleft()
            different = g[a].keys() ^ g[b].keys()
            if different:
                return path, min(different)
            for c in g[a]:
                after = g[a][c], g[b][c]
                if after not in seen:
                    seen.add(after)
                    queue.append((*after, path + (c,)))
        return None

    def edges_left(self):
        """How many edges are left, by the first that holds: no path of the local diagram leads to their source, they are
        of a sync, they are under a constrain, neither."""
        count = {"cut off": 0, "sync": 0, "constrain": 0, "other": 0}
        for item in self.left:
            if item[0] == "edge":
                _, d, q, e = item
                uses = [c for c, _ in self.system.uses.get((d, e), ())]
                count["cut off" if q not in self.paths[d][None] else "sync" if any(len(self.system.events[c]) > 1 for c in uses)
                      else "constrain" if any(c in self.system.constrains for c in uses) else "other"] += 1
        return count

    # What a sequence covers.

    def _seen_at(self, g, open_):
        """The items seen covered by what can be done at g, and the pairs still open. An open pair is (item, dictionary,
        key, the local state the instance would be in)."""
        s, got, still = self.system, set(), []
        for pair in open_:
            item, d, k, x = pair
            i = d * s.keys + k
            mistaken = g[:i] + (x,) + g[i + 1:]
            changed = s.locals[d][x].keys() ^ s.locals[d][g[i]].keys()
            if any(s.possible(g, d, e, k) != s.possible(mistaken, d, e, k) for e in changed) \
                    or any(s.holds(g, c, k) != s.holds(mistaken, c, k) and any(s.choices(g, c, (0, k))) for c in self.looking[d]):
                got.add(item)
            else:
                still.append(pair)
        for item in self.meetings & self.left:
            c = item[1]
            if item[0] == "half":
                seen = any(s.choices(g, c, but=item[2]))
            elif item[0] == "apart":
                seen = any(not s.agree(c, keys) for keys in s.choices(g, c, free=True))
            else:
                seen = any(not s.holds(g, c, keys[0]) for keys in s.choices(g, c))
            if seen:
                got.add(item)
        return got, still

    def _take(self, g, event, open_):
        """(the state after the event, the items covered, the pairs then open)."""
        s, (c, keys) = self.system, event
        moved = {(d, k): e for (d, e), k in zip(s.events[c], keys)}
        after, got, pairs = s.fire(g, event), set(), []
        for item, d, k, x in open_:
            if (d, k) in moved:
                x = s.locals[d][x].get(moved[d, k], self)
                if x is self:  # the other state does not take it: the sequence says nothing more of the pair
                    continue
            pairs.append((item, d, k, x))
        for (d, k), e in moved.items():
            q = g[d * s.keys + k]
            got.add(("edge", d, q, e))
            pairs += [(("pair", d, q, e, x), d, k, x) for x in s.locals[d] if ("pair", d, q, e, x) in self.left]
            for other in (g[d * s.keys + j] for j in range(s.keys) if (d, j) not in moved):
                if other is not None:
                    got.add(("beside", d, q, e))
                    if e in s.locals[d][other]:
                        got.add(("twin", d, q, e))
        told, pairs = self._seen_at(after, pairs)
        return after, got | told, pairs

    # Ways to an item: each returns (the state it leads to, the events), or None when it finds none.

    def _bring(self, g, d, k, goal, busy, depth):
        """Brings the instance k of d into a state of goal; the busy instances are not moved on purpose. When an edge on
        the shortest way cannot be taken, it looks for a way without it."""
        q, blocked = g[d * self.system.keys + k], set()
        for _ in range(WAYS):
            paths = self._paths(self.system.locals[d], q, blocked) if blocked else self.paths[d][q]
            path = min((paths[t] for t in goal if t in paths), key=len, default=None)
            if path is None:
                return None
            at, events, x = g, [], q
            for c in path:
                way = self._do(at, c, d, k, busy, depth)
                if way is None:
                    blocked.add((x, c))
                    break
                at, x = way[0], self.system.locals[d][x][c]
                events += way[1]
            else:
                return at, events
        return None

    def _takers(self, c, i):
        d, e = self.system.events[c][i]
        return {q for q, out in self.system.locals[d].items() if e in out}

    def _gather(self, g, c, fixed, goals, busy, depth, constrain=None, apart=False):
        """Brings an instance for each part of c into its goal: that of the part fixed[0] has the key fixed[1], the others
        are chosen, the nearest first; if apart, with keys that differ. constrain is the goal for the instance the
        constrain looks at. It returns the keys as well."""
        s, parts, events, keys = self.system, self.system.events[c], [], {}
        groups = [[i] for i in range(len(parts))] if apart else s.groups[c]

        def far(d, k, goal):
            return min((len(p) for t, p in self.paths[d][g[d * s.keys + k]].items() if t in goal), default=None)

        for group in sorted(groups, key=lambda group: fixed[0] not in group):  # so that no other is moved in vain
            chosen = None
            near = []
            for k in ([fixed[1]] if fixed[0] in group else range(s.keys)):
                fars = [far(parts[i][0], k, goals[i]) for i in group]
                if None not in fars and not (apart and k in keys.values()) \
                        and all((parts[i][0], k) not in busy or n == 0 and i == fixed[0] for i, n in zip(group, fars)):
                    near.append((sum(fars), k))
            for _, k in sorted(near):
                at, more, held = g, [], busy
                for i in group:
                    d = parts[i][0]
                    way = (at, []) if at[d * s.keys + k] in goals[i] else self._bring(at, d, k, goals[i], held, depth)
                    if way is None:
                        break
                    at, more, held = way[0], more + way[1], held | {(d, k)}
                else:
                    chosen = at, more, held, k
                    break
            if chosen is None:
                return None
            g, more, busy, k = chosen
            events = events + more
            keys.update((i, k) for i in group)
        if constrain is not None:
            d, states = constrain
            if g[d * s.keys + keys[0]] not in states:
                way = None if (d, keys[0]) in busy else self._bring(g, d, keys[0], states, busy, depth)
                if way is None:
                    return None
                g, events = way[0], events + way[1]
        return g, events, tuple(keys[i] for i in range(len(parts)))

    def _do(self, g, e, d, k, busy, depth):
        """Does e by the instance k of d, which is in a state that takes it."""
        s = self.system
        uses = s.uses.get((d, e), ())
        for c, i in uses:
            for keys in s.choices(g, c, (i, k)):
                others = {(p[0], j) for p, j in zip(s.events[c], keys)} - {(d, k)}
                if s.holds(g, c, keys[0]) and not others & busy:
                    return s.fire(g, (c, keys)), [(c, keys)]
        for c, i in uses if depth else ():
            way = self._gather(g, c, (i, k), [self._takers(c, j) for j in range(len(s.events[c]))], busy | {(d, k)}, depth - 1,
                               s.constrains.get(c))
            if way is not None and s.can(way[0], (c, way[2])):
                return s.fire(way[0], (c, way[2])), way[1] + [(c, way[2])]
        return None

    def _way(self, g, item, k):
        """The events from g that cover the item by the instance k."""
        s, kind, none = self.system, item[0], frozenset()
        if item in self.meetings:
            c, constrain = item[1], None
            goals = [self._takers(c, i) for i in range(len(s.events[c]))]
            if kind == "half":
                d = s.events[c][item[2]][0]
                goals[item[2]] = s.locals[d].keys() - goals[item[2]]
            elif kind == "held":
                d, states = s.constrains[c]
                constrain = d, s.locals[d].keys() - states
            way = self._gather(g, c, (0, k), goals, none, DEPTH, constrain, kind == "apart")
            return way and way[1]
        d, q, e = item[1:4]
        events = []
        if kind in ("beside", "twin"):
            others = [x for x, out in s.locals[d].items() if x is not None and (kind == "beside" or e in out)]
            other = (k + 1) % s.keys
            if g[d * s.keys + other] not in others:
                way = self._bring(g, d, other, others, none, DEPTH)
                if way is None:
                    return None
                g, events = way
        way = self._bring(g, d, k, [q], none, DEPTH)
        done = way and self._do(way[0], e, d, k, none, DEPTH)
        if done is None:
            return None
        g, events = done[0], events + way[1] + done[1]
        return events + self._tell(g, d, k, item[4]) if kind == "pair" else events

    def _tell(self, g, d, k, x):
        """The events after which the instance k of d is seen not to be in x, as far as a way is found."""
        s, events = self.system, []
        path, last = self._telling(d, g[d * s.keys + k], x)
        for e in path:
            way = self._do(g, e, d, k, frozenset(), DEPTH - 1)
            if way is None:
                return events
            g = way[0]
            events += way[1]
        for c, i in s.uses.get((d, last), ()):  # the other parts take it, so that whether this one does is seen
            goals = [self._takers(c, j) for j in range(len(s.events[c]))]
            goals[i] = {g[d * s.keys + k]}
            way = self._gather(g, c, (i, k), goals, frozenset([(d, k)]), DEPTH - 1, s.constrains.get(c))
            if way is not None:
                return events + way[1]
        return events

    def extend(self):
        """Adds the best of the ways to a few of the items left. Whether it did."""
        s = self.system
        while self.left:
            best, tried = None, []
            while self.queue and len(tried) < self.sample:
                item = self.queue.popleft()
                if item in self.left:
                    tried.append(item)
            if not tried:
                return False
            for item in tried:
                found = False
                for g, open_, new in ((self.at, self.open, False), (s.initial, [], True)):
                    if new and not self.sequences[-1]:
                        continue
                    for k in range(s.keys):
                        events = self._way(g, item, k)
                        if not events:
                            continue
                        at, pairs, got = g, open_, set()
                        for event in events:
                            at, covered, pairs = self._take(at, event, pairs)
                            got |= covered
                        got &= self.left
                        found = found or item in got
                        value = len(got) / (len(events) + new), -len(events)
                        if got and (best is None or value > best[0]):
                            best = value, events, new, at, pairs, got
                if found:
                    self.queue.append(item)  # an item no way covers is given up: it stays in left
            if best:
                _, events, new, self.at, self.open, got = best
                if new:
                    self.sequences.append([])
                self.sequences[-1] += events
                self.events += len(events)
                self.left -= got
                return True
        return False
