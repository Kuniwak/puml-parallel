"""7. Prototypes of the drivers of DRIVER_ja.md that link DEFS definitions (finite mode), each written from its
section's text. A driver takes a typed model (typed.py) and the DEFS it links, and returns what it writes.
"""
import json

import load  # noqa: F401  (the import path)
import testgen
from failures import initials, stable
from model import TICK, pattern_events_finite, internal, out_edges
from step import step, terminates
from traces import tau_closure
from typed import event_json, event_of, state_json, state_of, unbound


def utf16(text):
    return text.encode("utf-16-be")


def after(m, trace):
    """The states the model may be in after the visible events of trace (✓ left out)."""
    ss = tau_closure(m, m.init())
    for b in trace:
        ss = tau_closure(m, {s2 for s in ss for _, b2, s2 in step(m, s) if b2 == b})
    return ss


def stands_for(m, e, s, b):
    """Whether the event pattern of e stands for the event b, a value given by hand included."""
    u = m.label(e)[1]
    if u == TICK or len(u) == 1:
        return b == u
    if b == TICK or len(b) != 2 or b[0] != u[0]:
        return False
    return u[1] == "?" or b[1] == (m.send(e, s, ()) if len(u) == 2 else u[2])


# アニメーションドライバー

def animation(t, defs, session):
    """Answers each request: ("INIT",) the initial states, ("MOVES",) the transitions from the current state,
    ("FIRE", VisibleEvent) the post-states of an event given by hand, moving to the first, and ("SET", state) a
    state given by hand."""
    m, out, s = t.model, [], None
    for req in session:
        if req[0] == "INIT":
            s = m.init()[0]
            out.append([state_json(t, defs, q) for q in m.init()])
        elif req[0] == "MOVES":
            out.append([[event_json(t, defs, b), state_json(t, defs, q)] for _, b, q in step(m, s)])
        elif req[0] == "FIRE":
            b = event_of(t, defs, req[1])
            posts = [q for e in out_edges(m, s) if stands_for(m, e, s, b) and m.guard(e, s, b)
                     for q in m.trans(e, s, b)]
            s = posts[0] if posts else s
            out.append([state_json(t, defs, q) for q in posts])
        else:
            s = state_of(t, defs, req[1])
            out.append(state_json(t, defs, s))
    return out


# 有界モデル検査ドライバー

def bmc(t, defs, monitor, check_unbound=False):
    """(exit status, lines written). Breadth first from the initial states; the monitor monitor_<monitor> says
    whether a state is bad. A counterexample is written as a trace (GUARD_JUDGE_JSON_ja.md's Trace), an unbound
    post-state as {"edges": the edge names from an initial state to it, "unbound": its unbound state variables}."""
    m = t.model
    bad = defs("monitor_" + monitor)
    defs.has("monitor_reads_" + monitor)  # the reductions may use these; this search is a full one
    for ty in sorted(set(t.channel_types.values()) | {ty for vs in t.var_types.values() for ty in vs.values()}):
        defs.has("is_symmetric_" + ty)
    level = [(s, (), ()) for s in m.init()]
    seen = {s for s, _, _ in level}
    while level:
        nxt = []
        for s, events, names in level:
            if bad(s):
                return 1, [json.dumps({"version": 1, "events": [event_json(t, defs, b) for b in events]})]
            for e, b, s2 in step(m, s):
                path = names + (m.label(e)[0],)
                if check_unbound and unbound(t, s2):
                    return 2, [json.dumps({"edges": list(path), "unbound": unbound(t, s2)})]
                if s2 not in seen:
                    seen.add(s2)
                    nxt.append((s2, events if internal(b) else events + (b,), path))
        level = nxt
    return 0, []


# ガード網羅判定ドライバー

def guard_coverage(t, defs, trace, mode="all", tau_bound=4, after_last=True):
    """For a Trace, each edge's guard tree with the leaves' values the edge sequences matching it evaluate: at each
    state a sequence passes, the guards of the edges out of it for the internal events and for the trace's next
    event. A sequence may go on with internal events after the trace's last event; after_last=False, which the spec
    rules out, ends it there. "all" keeps the values every sequence evaluates, "some" those some sequence does."""
    m = t.model
    events = [event_of(t, defs, j) for j in trace["events"]]
    runs = []

    def evaluations(s, i):
        out = set()
        for e in out_edges(m, s):
            u = m.label(e)[1]
            for b in [TICK] if u == TICK else pattern_events_finite(m, u, lambda ks: m.send(e, s, ks)):
                if internal(b) or (i < len(events) and b == events[i]):
                    out.add((e, tuple(m.leaves(e, s, b))))
        return out

    def go(s, i, taus, acc):
        acc = acc | evaluations(s, i)
        if i == len(events):
            runs.append(acc)
        for e, b, s2 in step(m, s):
            if internal(b) and taus < tau_bound and (after_last or i < len(events)):
                go(s2, i, taus + 1, acc)
            elif i < len(events) and b == events[i]:
                go(s2, i + 1, 0, acc)
        if i == len(events) - 1 and events[i] == TICK and terminates(m, s):
            runs.append(acc)

    for s in m.init():
        go(s, 0, 0, frozenset())
    if not runs:
        return {"no_match": True}
    got = frozenset.intersection(*runs) if mode == "all" else frozenset.union(*runs)
    return {e: (m.guard_tree(e), sorted(ls for e2, ls in got if e2 == e)) for e in sorted({e for e, _ in got})}


# 差分テストドライバー

def difftest(t, defs, req):
    """Answers ("INIT",), ("INPUT", channel) and ("TRANS", edge name, state, VisibleEvent) in JSON."""
    m = t.model
    if req[0] == "INIT":
        return [state_json(t, defs, s) for s in m.init()]
    if req[0] == "INPUT":
        return [defs("to_json_" + t.channel_types[req[1]])(v) for v in m.inputs[req[1]]]
    e = next(e for _, e, _ in m.edges if m.label(e)[0] == req[1])
    return [state_json(t, defs, q) for q in m.trans(e, state_of(t, defs, req[2]), event_of(t, defs, req[3]))]


# トレースバリデーションドライバー

def trace_validation(t, defs, query):
    m = t.model
    trace = [event_of(t, defs, j) for j in query["events"]]
    ended = trace[-1:] == [TICK]
    ss = after(m, trace[:-1] if ended else trace)
    if query["type"] == "TRACE":
        member = bool(ss) and (not ended or any(terminates(m, s) for s in ss))
    else:
        refused = {event_of(t, defs, j) for j in query["refusals"]}
        member = any(stable(m, s) and not refused & initials(m, s) for s in ss)
    return {"version": 1, "member": member}


# トレース標本ドライバー

def tracesamp(t, defs, depth):
    """The traces of at most depth events, ✓ ending some, shortest first, as lists of VisibleEvent."""
    m, out = t.model, []
    level = {(): tau_closure(m, m.init())}
    for n in range(depth + 1):
        nxt = {}
        for trace in sorted(level, key=lambda tr: utf16(json.dumps([event_json(t, defs, b) for b in tr]))):
            out.append([event_json(t, defs, b) for b in trace])
            if n < depth and any(terminates(m, s) for s in level[trace]):
                out.append([event_json(t, defs, b) for b in trace + (TICK,)])
            for s in level[trace]:
                for _, b, s2 in step(m, s):
                    if n < depth and not internal(b):
                        nxt.setdefault(trace + (b,), set()).add(s2)
        level = {tr: tau_closure(m, ss) for tr, ss in nxt.items()}
    return out


# 拒否集合ドライバー

def refusals(t, defs, traces, alphabet):
    """For each trace (a list of VisibleEvent), a pair (trace, refusal) per subset-maximal distinct refusal R_q of the
    stable states q after it, R_q the elements of alphabet q has no transition for; the empty set is not written."""
    m, out = t.model, []
    for trace in traces:
        ss = after(m, [event_of(t, defs, j) for j in trace])
        rs = {frozenset(b for b in alphabet if b not in initials(m, q)) for q in ss if stable(m, q)}
        for r in sorted((r for r in rs if r and not any(r < r2 for r2 in rs)), key=lambda r: [alphabet.index(b) for b in r]):
            out.append((trace, [event_json(t, defs, b) for b in alphabet if b in r]))
    return out


# 遷移表ドライバー

def transtable(t, defs, max_states=10000):
    m = t.model
    order, todo = list(m.init()), list(m.init())
    while todo:
        for _, _, s2 in step(m, todo.pop(0)):
            if s2 not in order:
                order.append(s2)
                todo.append(s2)
    if len(order) > max_states:
        raise RuntimeError("too many states")
    events = {b for s in order for _, b, _ in step(m, s) if not internal(b)}
    events |= {TICK} if any(terminates(m, s) for s in order) else set()
    heads = sorted(((json.dumps(event_json(t, defs, b)), b) for b in events), key=lambda h: utf16(h[0]))
    rows = [["row", "state"] + [h for h, _ in heads]]
    for i, s in enumerate(order, 1):
        closure = tau_closure(m, {s})
        cells = []
        for _, b in heads:
            if b == TICK:
                lines = ["✓"] if any(terminates(m, q) for q in closure) else []
            else:
                posts = {order.index(s2) + 1 for q in closure for _, b2, s2 in step(m, q) if b2 == b}
                lines = ["→ %d" % n for n in sorted(posts)]
            if any(stable(m, q) and b not in initials(m, q) for q in closure):
                lines.append("×")
            cells.append("\n".join(lines))
        rows.append([str(i), json.dumps(state_json(t, defs, s))] + cells)
    return rows


# 実装ドライバー

def impl(t, defs, lines, outputs=()):
    """(exit status, lines written) for the input lines."""
    m, s, out, lines = t.model, t.model.init()[0], [], list(lines)

    def first(wanted):
        for e in out_edges(m, s):
            u = m.label(e)[1]
            for b in [TICK] if u == TICK else pattern_events_finite(m, u, lambda ks: m.send(e, s, ks)):
                if wanted(b) and m.guard(e, s, b):
                    if b == TICK:
                        return b, None
                    posts = m.trans(e, s, b)
                    if posts:
                        return b, posts[0]
        return None

    while True:
        got = first(internal) or first(lambda b: b != TICK and not internal(b) and b[0] in outputs)
        if got:
            if not internal(got[0]):
                out.append(json.dumps(event_json(t, defs, got[0])))
            s = got[1]
            continue
        if lines:
            b = event_of(t, defs, json.loads(lines.pop(0)))
            got = first(lambda b2: b2 == b and b2 != TICK)
            if not got:
                return 1, out
            out.append(json.dumps(event_json(t, defs, b)))
            s = got[1]
            continue
        if first(lambda b: b == TICK):
            out.append(json.dumps({"end": True}))
            return 0, out
        return 2, out


# テスト生成ドライバー

def testgen_driver(t, defs, objective, budget):
    f = defs("objective_" + objective)
    return [json.dumps({"observe": True} if st == testgen.OBSERVE else event_json(t, defs, st.event))
            for st in testgen.generate(t.model, f, budget)]


# テストドライバー

class Unbound(Exception):
    def __init__(self, edge, names):
        self.edge, self.names = edge, names


def test_driver(t, defs, adapter, steps, alphabet, check_unbound=True):
    """Drives the adapter by steps (the test generation driver's lines) instead of a seed. Returns (exit status,
    records): a record is ("safety", π^<e>), ("liveness", π, R) or, on an unbound post-state, the JSON line
    {"trace": π, "edges": [the edge name], "unbound": the state variables} with exit status 2."""
    m, records, pi = t.model, [], []

    def moves(ss, b):
        out = set()
        for s in ss:
            for e, b2, s2 in step(m, s):
                if b2 == b or (b is None and internal(b2)):
                    if check_unbound and unbound(t, s2):
                        raise Unbound(m.label(e)[0], unbound(t, s2))
                    out.add(s2)
        return out

    def closure(ss):
        ss = set(ss)
        while True:
            more = moves(ss, None) - ss
            if not more:
                return ss
            ss |= more

    def trace_json(evs):
        return [event_json(t, defs, b) for b in evs]

    try:
        adapter.reset()
        spec = closure(m.init())
        for line in steps:
            answer = adapter.query()
            refused = {event_of(t, defs, j) for j in answer["refusals"]}
            enabled = {b for s in spec for b in initials(m, s)}
            for b in alphabet:
                if b not in refused and b not in enabled:
                    records.append(("safety", trace_json(pi + [b])))
            if answer["stable"] and not any(stable(m, s) and not refused & initials(m, s) for s in spec):
                records.append(("liveness", trace_json(pi), sorted(answer["refusals"], key=json.dumps)))
            step_json = json.loads(line)
            if step_json.get("observe"):
                continue
            b = event_of(t, defs, step_json)
            if b in enabled and adapter.fire(step_json):
                if b == TICK:
                    break
                spec = closure(moves(spec, b))
                pi.append(b)
    except Unbound as u:
        return 2, records + [json.dumps({"trace": trace_json(pi), "edges": [u.edge], "unbound": u.names})]
    return 0, records


class ModelAdapter:
    """A test adapter over an implementation given as a typed model: it takes its internal transitions before it
    answers, so it is always stable when asked."""

    def __init__(self, t, alphabet):
        self.t, self.alphabet, self.s = t, alphabet, None

    def _json(self, b):
        return event_json(self.t, lambda name: (lambda v: v), b)

    def reset(self):
        self.s = self.t.model.init()[0]

    def _settle(self):
        while True:
            taus = [s2 for _, b, s2 in step(self.t.model, self.s) if internal(b)]
            if not taus:
                return
            self.s = taus[0]

    def query(self):
        self._settle()
        can = initials(self.t.model, self.s)
        return {"stable": True, "refusals": [self._json(b) for b in self.alphabet if b not in can]}

    def fire(self, j):
        self._settle()
        for _, b, s2 in step(self.t.model, self.s):
            if self._json(b) == j:
                self.s = s2
                return True
        return j.get("end", False) and terminates(self.t.model, self.s)
