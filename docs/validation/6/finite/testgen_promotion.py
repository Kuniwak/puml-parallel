"""A prototype: planning tests for a promoted diagram without exploring the places of the whole.

The places of the whole grow as the product of what the instances can be. Their parts do not: each edge of a local diagram
and each state it could wrongly lead to is met by one instance, and what a Promotion adds concerns two instances at a time.
So the planner lists items of these two sorts, and searches the sequences of the whole that cover them. A sequence is one
the whole can take: a sync or a constrain that is in the way is met by moving the instances it asks about first.

The items, for a dictionary d, a local state q, an event c and the local state t that c leads to from q:
  edge d q c       c is taken from q
  pair d q c x     after it, something can be done in t and not in x, or the reverse: t is not mistaken for x
  half c d         each other dictionary of the sync c has an instance that takes c, and d has one that does not
  held c           an instance of each dictionary of c takes it, and the constrain on c does not hold
  beside d q c     c is taken from q with another instance in d: it is still there after it
  twin d q c       c is taken from q with another instance in d that could take c: it stays where it is
What it misses: a fault that needs three instances. Limits of the prototype: a local diagram is deterministic, and the
search brings one instance after another to where it is needed, so that it gives up an item, which stays in left, when only
another order leads there.
"""
import random
from collections import deque

WAYS = 3   # how many ways to a goal are tried
DEPTH = 3  # how many syncs and constrains in the way of one another are followed


class System:
    """A global state gives the local state of each instance, None for no instance: that of key k in dictionary d is at
    d * keys + k. An event is (name, the key of each dictionary that takes it). locals_[d] gives of each local state the
    events it takes and where they lead, syncs the dictionaries that take an event together, and constrains the dictionary
    an event looks at, and the states its instance of the event's first key may be in."""

    def __init__(self, locals_, syncs, constrains, keys):
        self.locals, self.syncs, self.constrains, self.keys = locals_, syncs, constrains, keys
        self.parts = {c: (d,) for d, g in enumerate(locals_) for out in g.values() for c in out}
        self.parts.update(syncs)
        self.initial = (None,) * (len(locals_) * keys)

    def takes(self, g, c, d, k):
        return c in self.locals[d][g[d * self.keys + k]]

    def holds(self, g, c, k):
        if c not in self.constrains:
            return True
        d, states = self.constrains[c]
        return g[d * self.keys + k] in states

    def can(self, g, event):
        c, ks = event
        return self.holds(g, c, ks[0]) and all(self.takes(g, c, d, k) for d, k in zip(self.parts[c], ks))

    def choice(self, g, c, d, k):
        """The keys with which c can be done by the instance k of d, or None."""
        each = [[k] if e == d else [j for j in range(self.keys) if self.takes(g, c, e, j)] for e in self.parts[c]]
        if not self.takes(g, c, d, k) or not all(each):
            return None
        first = next((j for j in each[0] if self.holds(g, c, j)), None)
        return None if first is None else (first, *(js[0] for js in each[1:]))

    def fire(self, g, event):
        c, ks = event
        g = list(g)
        for d, k in zip(self.parts[c], ks):
            i = d * self.keys + k
            g[i] = self.locals[d][g[i]][c]
        return tuple(g)


class Planner:
    """extend() adds the best way it finds to an item, on the sequence at hand or on a new one, until none is found."""

    def __init__(self, system, sample=10, seed=0):
        self.system, self.sample = system, sample
        self.paths = [{q: self._paths(g, q) for q in g} for g in system.locals]
        self.looking = [[c for c, (e, _) in system.constrains.items() if e == d] for d in range(len(system.locals))]
        self.items = set(self._items())
        self.meetings = {item for item in self.items if item[0] in ("half", "held")}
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
        for c, ds in s.syncs.items():
            for d in ds:
                yield "half", c, d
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
                _, d, q, c = item
                count["cut off" if q not in self.paths[d][None] else "sync" if c in self.system.syncs
                      else "constrain" if c in self.system.constrains else "other"] += 1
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
            if any((s.choice(g, c, d, k) is None) != (s.choice(mistaken, c, d, k) is None) for c in changed) \
                    or any(s.holds(g, c, k) != s.holds(mistaken, c, k) and self._all_take(g, c, k) for c in self.looking[d]):
                got.add(item)
            else:
                still.append(pair)
        for item in self.meetings & self.left:
            c = item[1]
            if item[0] == "half":
                taking = {d: [s.takes(g, c, d, k) for k in range(s.keys)] for d in s.syncs[c]}
                if not all(taking[item[2]]) and all(any(ks) for d, ks in taking.items() if d != item[2]):
                    got.add(item)
            elif any(not s.holds(g, c, k) and self._all_take(g, c, k) for k in range(s.keys)):
                got.add(item)
        return got, still

    def _all_take(self, g, c, k):
        """Whether c could be done with the first key k if its constrain held."""
        s, (first, *others) = self.system, self.system.parts[c]
        return s.takes(g, c, first, k) and all(any(s.takes(g, c, d, j) for j in range(s.keys)) for d in others)

    def _take(self, g, event, open_):
        """(the state after the event, the items covered, the pairs then open)."""
        s, (c, ks) = self.system, event
        key = dict(zip(s.parts[c], ks))
        after, got, pairs = s.fire(g, event), set(), []
        for item, d, j, x in open_:
            if key.get(d) == j:
                if c not in s.locals[d][x]:
                    continue
                x = s.locals[d][x][c]
            pairs.append((item, d, j, x))
        for d, k in key.items():
            q = g[d * s.keys + k]
            got.add(("edge", d, q, c))
            pairs += [(("pair", d, q, c, x), d, k, x) for x in s.locals[d] if ("pair", d, q, c, x) in self.left]
            for other in (g[d * s.keys + j] for j in range(s.keys) if j != k):
                if other is not None:
                    got.add(("beside", d, q, c))
                    if c in s.locals[d][other]:
                        got.add(("twin", d, q, c))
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

    def _bring_one(self, g, d, goal, busy, depth):
        """Brings some instance of d that is not busy into a state of goal: one that is there, or else the nearest."""
        s = self.system
        at = {k: g[d * s.keys + k] for k in range(s.keys) if (d, k) not in busy}
        far = {k: min((len(p) for t, p in self.paths[d][q].items() if t in goal), default=None) for k, q in at.items()}
        for k in sorted((k for k in at if far[k] is not None), key=lambda k: far[k]):
            way = (g, []) if at[k] in goal else self._bring(g, d, k, goal, busy, depth)
            if way is not None:
                return way, k
        return None

    def _takers(self, d, c):
        return {q for q, out in self.system.locals[d].items() if c in out}

    def _gather(self, g, c, d, k, goals, busy, depth):
        """Brings an instance of each dictionary of c into its goal: that of d is k, the others are chosen. The constrain's
        goal is for the instance of the first key. It returns the keys as well."""
        s, events, keys = self.system, [], {}
        goals = dict(goals)
        for e in sorted(s.parts[c], key=lambda e: e != d):  # d's first, so that no other instance is moved in vain
            if e == d and g[e * s.keys + k] not in goals[e]:
                found = None if (e, k) in busy else (self._bring(g, e, k, goals[e], busy, depth), k)
            else:
                found = ((g, []), k) if e == d else self._bring_one(g, e, goals[e], busy, depth)
            if found is None or found[0] is None:
                return None
            (g, more), keys[e] = found
            events, busy = events + more, busy | {(e, keys[e])}
        if "constrain" in goals:
            e, states = goals["constrain"]
            first = keys[s.parts[c][0]]
            if g[e * s.keys + first] not in states:
                way = None if (e, first) in busy else self._bring(g, e, first, states, busy, depth)
                if way is None:
                    return None
                g, events = way[0], events + way[1]
        return g, events, tuple(keys[e] for e in s.parts[c])

    def _do(self, g, c, d, k, busy, depth):
        """Does c by the instance k of d, which is in a state that takes it."""
        s = self.system
        keys, events = s.choice(g, c, d, k), []
        if keys is None:
            if not depth:
                return None
            goals = {e: self._takers(e, c) for e in s.parts[c]}
            if c in s.constrains:
                goals["constrain"] = s.constrains[c]
            way = self._gather(g, c, d, k, goals, busy | {(d, k)}, depth - 1)
            if way is None or not s.can(way[0], (c, way[2])):
                return None
            g, events, keys = way
        elif any((e, j) in busy for e, j in zip(s.parts[c], keys) if (e, j) != (d, k)):
            return None
        return s.fire(g, (c, keys)), events + [(c, keys)]

    def _way(self, g, item, k):
        """The events from g that cover the item by the instance k."""
        s, kind, none = self.system, item[0], frozenset()
        if kind in ("half", "held"):
            c = item[1]
            goals = {e: self._takers(e, c) for e in s.parts[c]}
            if kind == "half":
                goals[item[2]] = s.locals[item[2]].keys() - goals[item[2]]
            else:
                e, states = s.constrains[c]
                goals["constrain"] = e, s.locals[e].keys() - states
            way = self._gather(g, c, s.parts[c][0], k, goals, none, DEPTH)
            return way and way[1]
        d, q, c = item[1:4]
        events = []
        if kind in ("beside", "twin"):
            others = [x for x, out in s.locals[d].items() if x is not None and (kind == "beside" or c in out)]
            other = (k + 1) % s.keys
            if g[d * s.keys + other] not in others:
                way = self._bring(g, d, other, others, none, DEPTH)
                if way is None:
                    return None
                g, events = way
        way = self._bring(g, d, k, [q], none, DEPTH)
        done = way and self._do(way[0], c, d, k, none, DEPTH)
        if done is None:
            return None
        g, events = done[0], events + way[1] + done[1]
        return events + self._tell(g, d, k, item[4]) if kind == "pair" else events

    def _tell(self, g, d, k, x):
        """The events after which the instance k of d is seen not to be in x, as far as a way is found."""
        busy, events = frozenset([(d, k)]), []
        path, last = self._telling(d, g[d * self.system.keys + k], x)
        for c in path:
            way = self._do(g, c, d, k, frozenset(), DEPTH - 1)
            if way is None:
                return events
            g = way[0]
            events += way[1]
        for e in self.system.parts[last]:  # the others take it, so that whether d does is seen
            if e != d:
                found = self._bring_one(g, e, self._takers(e, last), busy, DEPTH - 1)
                if found is None:
                    return events
                (g, more), _ = found
                events += more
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
