"""csdfcspmir of CSPM_ja.md: the exploration of a process of a script by the firing rules, the names expanded with their
arguments evaluated, and the IR of what it reaches. A term is a tuple:

    ("STOP",) ("SKIP",) ("OMEGA",)              Ω, the process that has terminated, written ✓
    ("CALL", name, args)                       a name and the values of its arguments
    ("PREFIX", event, term)                    event: a name, or (channel, value) for c.v
    ("BIN", op, l, r)                          op: EXTERNAL_CHOICE, INTERNAL_CHOICE or SEQUENTIAL
    ("PAR", kind, l, r, sets)                  kind: INTERLEAVE, GEN_PARALLEL (sets: (sync,)) or ALPHA_PARALLEL (a, b)
    ("HIDE", term, set) ("RENAME", term, pairs)

A set is (text, frozenset of events); a value is a Python int or bool. A prefix with a receive field c?x (a nondeterministic one c$x) is the
external (internal) choice, folded from the left, of the prefixes c.v of the values v of c's type in ascending order,
each followed by the term of the rest with v for x."""
import re

from cspm import CspmError, parse, parse_process
from csdf_text import read, write

INT_MIN, INT_MAX = -2 ** 31 + 1, 2 ** 31 - 1  # FDR's Int
NAME = re.compile(r"[^\W\d]\w*")  # SYNTAX_ja.md's name
STOP, SKIP, OMEGA = ("STOP",), ("SKIP",), ("OMEGA",)
# The binding levels of the terms, as the table of CSPM_ja.md#文法 binds them: the higher the looser.
LEVELS = {"PREFIX": 13, "SEQUENTIAL": 14, "EXTERNAL_CHOICE": 17, "INTERNAL_CHOICE": 18, "GEN_PARALLEL": 19,
          "ALPHA_PARALLEL": 19, "INTERLEAVE": 20, "HIDE": 21, "RENAME": 1}
SYMBOL = {"EXTERNAL_CHOICE": "[]", "INTERNAL_CHOICE": "|~|", "SEQUENTIAL": ";"}
ARITH = {"ADD": lambda a, b: a + b, "SUB": lambda a, b: a - b, "MUL": lambda a, b: a * b,
         "DIV": lambda a, b: a // b, "MOD": lambda a, b: a - (a // b) * b}
ORDER = {"LT": lambda a, b: a < b, "LE": lambda a, b: a <= b, "GT": lambda a, b: a > b, "GE": lambda a, b: a >= b}


def is_int(v):
    return type(v) is int


def is_bool(v):
    return type(v) is bool


def checked(n):
    """The integer n, or CspmError(11) when it is out of FDR's Int."""
    if not INT_MIN <= n <= INT_MAX:
        raise CspmError(11, "%d is out of FDR's Int" % n)
    return n


class Script:
    def __init__(self, text, max_states):
        s = parse(text)
        self.defs = {d["name"]["name"]: d for d in s["decls"] if d["type"] == "DEFINITION"}
        self.max_states = max_states
        self.channels = {}  # a name to None, or to the values of its type
        for d in s["decls"]:
            if d["type"] == "CHANNEL":
                for n in d["names"]:
                    self.channels[n["name"]] = None if d["range"] is None else self.range(d["range"])
        for c in sorted(self.channels):
            if c == "tau" or "'" in c or not NAME.fullmatch(c):
                raise CspmError(5, "the channel %s is no event name of a diagram" % c)

    def range(self, r):
        low, high = self.integer(r["low"], {}, 0), self.integer(r["high"], {}, 0)
        if low > high:
            raise CspmError(12, "the type {%d..%d} of a channel is empty" % (low, high))
        return range(low, high + 1)

    def typed(self, c, env):
        """Whether c names a channel with a type (True), one without (False), or no channel (None)."""
        if c in env or c not in self.channels:
            return None
        return self.channels[c] is not None

    # What an expression is, without evaluating it: a value, a set, a process, an event or undefined.

    def kind(self, e, env, seen=frozenset()):
        t = e["type"]
        if t in ("INT", "BOOL", "NEG", "NOT", "ADD", "SUB", "MUL", "DIV", "MOD", "EQ", "NE", "LT", "LE", "GT", "GE",
                 "AND", "OR"):
            return "value"
        if t == "SET":
            return "set"
        if t == "PAREN":
            return self.kind(e["expr"], env, seen)
        if t == "IF":
            return self.kind(e["then"], env, seen)
        if t in ("NAME", "APPLY"):
            n = e["name"] if t == "NAME" else e["name"]["name"]
            if t == "NAME" and n in env:
                return "value"
            if n in self.defs:
                if n in seen:
                    return "process"
                return self.kind(self.defs[n]["body"], {p["name"]: None for p in self.defs[n]["params"]}, seen | {n})
            return "event" if n in self.channels else "undefined"
        return "process"

    def definition(self, n, args):
        """The definition of n applied to args, and the environment of its parameters."""
        if n not in self.defs:
            raise CspmError(3, "%s is not defined" % n)
        d = self.defs[n]
        if len(d["params"]) != len(args):
            raise CspmError(8, "%s takes %d arguments, given %d" % (n, len(d["params"]), len(args)))
        return d, {p["name"]: a for p, a in zip(d["params"], args)}

    # Values.

    def value(self, e, env, depth=0):
        t = e["type"]
        if depth > self.max_states:
            raise CspmError(4, "an expansion that does not end")
        if t == "INT":
            return checked(e["value"])
        if t == "BOOL":
            return e["value"]
        if t == "PAREN":
            return self.value(e["expr"], env, depth)
        if t in ("NAME", "APPLY"):
            n = e["name"] if t == "NAME" else e["name"]["name"]
            if t == "NAME" and n in env:
                return env[n]
            args = [] if t == "NAME" else [self.argument(a, env, depth) for a in e["args"]]
            d, inner = self.definition(n, args)
            if self.kind(d["body"], inner) != "value":
                raise CspmError(9, "%s is no value" % n)
            return self.value(d["body"], inner, depth + 1)
        if t == "IF":
            return self.value(e["then"] if self.boolean(e["cond"], env, depth) else e["else"], env, depth)
        if t == "NEG":
            return checked(-self.integer(e["expr"], env, depth))
        if t == "NOT":
            return not self.boolean(e["expr"], env, depth)
        if t in ARITH:
            a, b = self.integer(e["left"], env, depth), self.integer(e["right"], env, depth)
            if t in ("DIV", "MOD") and b == 0:
                raise CspmError(10, "a division by zero")
            return checked(ARITH[t](a, b))
        if t in ORDER:
            return ORDER[t](self.integer(e["left"], env, depth), self.integer(e["right"], env, depth))
        if t in ("EQ", "NE"):
            a, b = self.value(e["left"], env, depth), self.value(e["right"], env, depth)
            if type(a) is not type(b):
                raise CspmError(9, "%s compares an integer with a boolean" % t)
            return (a == b) == (t == "EQ")
        if t in ("AND", "OR"):
            a, b = self.boolean(e["left"], env, depth), self.boolean(e["right"], env, depth)
            return (a and b) if t == "AND" else (a or b)
        raise CspmError(9, "a %s is no value" % t)

    def integer(self, e, env, depth):
        v = self.value(e, env, depth)
        if not is_int(v):
            raise CspmError(9, "%r is no integer" % v)
        return v

    def boolean(self, e, env, depth):
        v = self.value(e, env, depth)
        if not is_bool(v):
            raise CspmError(9, "%r is no boolean" % v)
        return v

    def argument(self, e, env, depth=0):
        if self.kind(e, env) not in ("value", "undefined"):
            raise CspmError(9, "an argument is no integer and no boolean")
        return self.value(e, env, depth)

    # Sets.

    def set(self, e, env):
        t = e["type"]
        if t == "PAREN":
            return self.set(e["expr"], env)
        if t == "SET":
            names = [x["name"] for x in e["events"]]
            text = ("{| " + ", ".join(names) + " |}") if e["closure"] else "{" + ", ".join(names) + "}"
            events = set()
            for n in names:
                if self.typed(n, env) is None:
                    raise CspmError(9, "%s in a set is no channel" % n)
                if self.typed(n, env) and not e["closure"]:
                    raise CspmError(9, "the channel %s with a type is no event; {| %s |} is its events" % (n, n))
                events |= {(n, v) for v in self.channels[n]} if self.typed(n, env) else {n}
            return text, frozenset(events)
        if t == "NAME" and e["name"] not in env and e["name"] in self.defs and not self.defs[e["name"]]["params"]:
            return e["name"], self.set(self.defs[e["name"]]["body"], {})[1]
        raise CspmError(9, "an expression of %s is no set of events" % t)

    # Terms.

    def term(self, e, env):
        t = e["type"]
        if t == "PAREN":
            return self.term(e["expr"], env)
        if t in ("STOP", "SKIP"):
            return (t,)
        if t in ("NAME", "APPLY"):
            n = e["name"] if t == "NAME" else e["name"]["name"]
            if t == "NAME" and n in env:
                raise CspmError(9, "the parameter %s is no process" % n)
            args = [] if t == "NAME" else [self.argument(a, env) for a in e["args"]]
            d, _ = self.definition(n, args)
            k = self.kind(d["body"], {p["name"]: None for p in d["params"]}, frozenset({n}))
            if k == "set":
                raise CspmError(3, "%s is a set of events, no process" % n)
            if k == "value":
                raise CspmError(9, "%s is a value, no process" % n)
            return ("CALL", n, tuple(args))
        if t == "PREFIX":
            return self.prefix(e, env)
        if t == "GUARD":
            return self.term(e["proc"], env) if self.boolean(e["cond"], env, 0) else STOP
        if t == "IF":
            return self.term(e["then"] if self.boolean(e["cond"], env, 0) else e["else"], env)
        if t in SYMBOL:
            return ("BIN", t, self.term(e["left"], env), self.term(e["right"], env))
        if t == "INTERLEAVE":
            return ("PAR", t, self.term(e["left"], env), self.term(e["right"], env), ())
        if t == "GEN_PARALLEL":
            return ("PAR", t, self.term(e["left"], env), self.term(e["right"], env), (self.set(e["sync"], env),))
        if t == "ALPHA_PARALLEL":
            return ("PAR", t, self.term(e["left"], env), self.term(e["right"], env),
                    (self.set(e["alpha_left"], env), self.set(e["alpha_right"], env)))
        if t == "HIDE":
            return ("HIDE", self.term(e["proc"], env), self.set(e["set"], env))
        if t == "RENAME":
            pairs = tuple((p["from"]["name"], p["to"]["name"]) for p in e["pairs"])
            for f, b in pairs:
                if self.typed(f, env) is None or self.typed(b, env) is None:
                    raise CspmError(9, "%s <- %s renames no channel or to no channel" % (f, b))
                if self.typed(f, env) != self.typed(b, env):
                    raise CspmError(9, "%s <- %s renames between a channel with a type and one without" % (f, b))
            return ("RENAME", self.term(e["proc"], env), pairs)
        if t == "SET":
            raise CspmError(3, "a set of events is no process")
        raise CspmError(9, "a %s is no process" % t)

    def prefix(self, e, env):
        a, field = e["event"]["name"], e["field"]
        typed = self.typed(a, env)
        if typed is None or typed != (field is not None):
            raise CspmError(9, "%s is no channel %s a type" % (a, "with" if field is not None else "without"))
        if field is None:
            return ("PREFIX", a, self.term(e["proc"], env))
        if field["type"] == "SEND":
            v = self.value(field["expr"], env)
            if not is_int(v) or v not in self.channels[a]:
                raise CspmError(9, "%r is no value of the type of %s" % (v, a))
            return ("PREFIX", (a, v), self.term(e["proc"], env))
        x = field["name"]["name"]
        op = "EXTERNAL_CHOICE" if field["type"] == "RECEIVE" else "INTERNAL_CHOICE"
        t = None
        for v in self.channels[a]:
            p = ("PREFIX", (a, v), self.term(e["proc"], dict(env, **{x: v})))
            t = p if t is None else ("BIN", op, t, p)
        return t

    # The firing rules.

    def steps(self, t, expanding):
        """The steps (label, term) of t: a label is an event name, "tau" or "tick"."""
        k = t[0]
        if k in ("STOP", "OMEGA"):
            return []
        if k == "SKIP":
            return [("tick", OMEGA)]
        if k == "PREFIX":
            return [(t[1], t[2])]
        if k == "CALL":
            if (t[1], t[2]) in expanding or len(expanding) > self.max_states:
                raise CspmError(4, "%s expands to itself before an event" % show(t))
            d, env = self.definition(t[1], list(t[2]))
            return self.steps(self.term(d["body"], env), expanding | {(t[1], t[2])})
        if k == "BIN":
            op, l, r = t[1], t[2], t[3]
            if op == "INTERNAL_CHOICE":
                return [("tau", l), ("tau", r)]
            ls = self.steps(l, expanding)
            if op == "SEQUENTIAL":
                return [("tau", r) if a == "tick" else (a, ("BIN", op, x, r)) for a, x in ls]
            rs = self.steps(r, expanding)
            return ([(a, ("BIN", op, x, r) if a == "tau" else x) for a, x in ls] +
                    [(a, ("BIN", op, l, x) if a == "tau" else x) for a, x in rs])
        if k == "PAR":
            return self.par_steps(t, expanding)
        if k == "HIDE":
            return [(a if a == "tick" else "tau" if a in t[2][1] else a, x if a == "tick" else ("HIDE", x, t[2]))
                    for a, x in self.steps(t[1], expanding)]
        if k == "RENAME":
            out = []
            for a, x in self.steps(t[1], expanding):
                if a == "tick":
                    out.append((a, x))
                    continue
                tos = [self.renamed(b, a) for f, b in t[2] if f == (a if isinstance(a, str) else a[0])]
                out += [(b, ("RENAME", x, t[2])) for b in tos or [a]]
            return out
        raise ValueError(k)

    def renamed(self, b, a):
        """The event a renamed to the channel b."""
        if isinstance(a, str):
            return b
        if a[1] not in self.channels[b]:
            raise CspmError(9, "%d is no value of the type of %s" % (a[1], b))
        return b, a[1]

    def par_steps(self, t, expanding):
        _, kind, l, r, sets = t
        if l == OMEGA and r == OMEGA:
            return [("tick", OMEGA)]

        def takes(a):
            if kind == "GEN_PARALLEL":
                return True, True, a in sets[0][1]
            if kind == "ALPHA_PARALLEL":
                return a in sets[0][1], a in sets[1][1], a in sets[0][1] and a in sets[1][1]
            return True, True, False

        def w(x, y):
            return ("PAR", kind, x, y, sets)

        ls, rs = self.steps(l, expanding), self.steps(r, expanding)
        out = []
        for a, x in ls:
            if a == "tau":
                out.append((a, w(x, r)))
            elif a == "tick":
                out.append(("tau", w(OMEGA, r)))
            else:
                left, _, together = takes(a)
                if together:
                    out += [(a, w(x, y)) for b, y in rs if b == a]
                elif left:
                    out.append((a, w(x, r)))
        for b, y in rs:
            if b == "tau":
                out.append((b, w(l, y)))
            elif b == "tick":
                out.append(("tau", w(l, OMEGA)))
            else:
                _, right, together = takes(b)
                if right and not together:
                    out.append((b, w(l, y)))
        return out


def show(t, max_level=None):
    """The term t written in CSPm, with the parentheses its operators need and no more; Ω is written ✓."""
    k = t[0]
    if k in ("STOP", "SKIP"):
        s, level = k, 0
    elif k == "OMEGA":
        s, level = "✓", 0
    elif k == "CALL":
        args = ["true" if a is True else "false" if a is False else str(a) for a in t[2]]
        s, level = t[1] + ("(" + ", ".join(args) + ")" if args else ""), 0
    elif k == "PREFIX":
        level = LEVELS["PREFIX"]
        s = event_text(t[1]) + " -> " + show(t[2], level)
    elif k == "BIN":
        level = LEVELS[t[1]]
        s = show(t[2], level) + " " + SYMBOL[t[1]] + " " + show(t[3], level - 1)
    elif k == "PAR":
        level = LEVELS[t[1]]
        if t[1] == "INTERLEAVE":
            s = show(t[2], level) + " ||| " + show(t[3], level - 1)
        elif t[1] == "GEN_PARALLEL":
            s = show(t[2], level - 1) + " [| " + t[4][0][0] + " |] " + show(t[3], level - 1)
        else:
            s = show(t[2], level - 1) + " [" + t[4][0][0] + " || " + t[4][1][0] + "] " + show(t[3], level - 1)
    elif k == "HIDE":
        level = LEVELS["HIDE"]
        s = show(t[1], level) + " \\ " + t[2][0]
    else:
        level = LEVELS["RENAME"]
        s = show(t[1], level) + "[[" + ", ".join(f + " <- " + b for f, b in t[2]) + "]]"
    return "(" + s + ")" if max_level is not None and level > max_level else s


def event_text(a):
    """The event a as CSPm writes it: a name, or c.v."""
    return a if isinstance(a, str) else "%s.%d" % a


def event_key(a):
    """The order of the events: by the name, then by the value."""
    return (a,) if isinstance(a, str) else a


def has_name(e):
    """Whether the expression e has a name in it."""
    if isinstance(e, list):
        return any(has_name(x) for x in e)
    if not isinstance(e, dict):
        return False
    return e.get("type") == "NAME" or any(has_name(v) for k, v in e.items() if k != "name")


def explore(script, process):
    """The states (terms, in the order reached) and the edges (src, label, dst) between their indices, labels being
    event names, "tau", or "tick" with dst None: a ✓ from a term with another step out is a τ to SKIP instead and
    the end edge of SKIP, so that no state but SKIP's takes both."""
    e = parse_process(process)
    if has_name(e.get("args")) or (e["name"] if e["type"] == "NAME" else e["name"]["name"]) not in script.defs:
        raise CspmError(2, "-process %s names no definition or has a name in its arguments" % process)
    states, index, edges = [], {}, []

    def add(t):
        key = show(t)
        if key not in index:
            if len(states) >= script.max_states:
                raise CspmError(6, "more than %d states" % script.max_states)
            index[key] = len(states)
            states.append(t)
        return index[key]

    add(script.term(e, {}))
    i = 0
    while i < len(states):
        ss = script.steps(states[i], frozenset())
        ticks = any(a == "tick" for a, _ in ss)
        others = [(a, x) for a, x in ss if a != "tick"]
        if ticks and others:
            others.append(("tau", SKIP))
        visible = sorted({(a, show(x)): x for a, x in others if a != "tau"}.items(),
                         key=lambda kv: (event_key(kv[0][0]), kv[0][1]))
        tau = sorted({show(x): x for a, x in others if a == "tau"}.items())
        for (a, _), x in visible:
            edges.append((i, a, add(x)))
        for _, x in tau:
            edges.append((i, "tau", add(x)))
        if ticks and not others:
            edges.append((i, "tick", None))
        i += 1
    return states, edges


def csdfcspmir(text, process, langs, max_states=10000, int_type=None):
    """The IR JSON csdfcspmir writes for the process of the script text, in the languages langs, Int being the type
    named int_type[k] in the k-th language."""
    if not langs:
        raise CspmError(7, "no -langs")
    script = Script(text, max_states)
    states, edges = explore(script, process)
    channels = sorted({a[0] for _, a, _ in edges if isinstance(a, tuple)})
    if channels and (int_type is None or len(int_type) != len(langs)):
        raise CspmError(13, "an event c.v and -int-type of no name for each of -langs")
    empty = [""] * len(langs)
    m = {"version": "1.0.0", "langs": list(langs),
         "states": {"s%d" % i: {"name": show(t), "parent": None, "vars": []} for i, t in enumerate(states)},
         "channels": {c: {"name": c, "field_type": {"type": "NAME", "name": list(int_type)}} for c in channels},
         "start_edge": {"type": "START_EDGE", "id": "s0", "name": None, "dst": "s0", "post": list(empty)},
         "edges": [], "end_edges": [], "promotes": {}, "syncs": [], "raw": ""}
    for src, a, dst in edges:
        if a == "tick":
            m["end_edges"].append({"type": "END_EDGE", "id": "t%d" % len(m["end_edges"]), "name": None,
                                   "src": "s%d" % src, "pattern": {"type": "TICK"}})
        else:
            event = ({"type": "TAU", "original": None} if a == "tau" else
                     {"type": "EVENT", "name": a} if isinstance(a, str) else
                     {"type": "CHAN", "name": a[0], "literal": [str(a[1])] * len(langs)})
            m["edges"].append({"type": "EDGE", "id": "e%d" % len(m["edges"]), "name": None, "src": "s%d" % src,
                               "dst": "s%d" % dst, "pattern": event, "guard": list(empty), "post": list(empty),
                               "hints": {"reads": None, "writes": None}})
    return named(m)


def named(m):
    """m with the edge names csdfir gives the diagram written from it (CSPM_ja.md's condition 12)."""
    r = read(write(dict(m, start_edge=dict(m["start_edge"], name={}), edges=[dict(e, name={}) for e in m["edges"]],
                        end_edges=[dict(e, name={}) for e in m["end_edges"]])))
    key = lambda e: (e["src"], json_key(e.get("pattern")), e.get("dst"))
    names = {key(e): e["name"] for e in r["edges"] + r["end_edges"]}
    m["start_edge"]["name"] = r["start_edge"]["name"]
    for e in m["edges"] + m["end_edges"]:
        e["name"] = names[key(e)]
    return m


def json_key(event):
    return event["type"], event.get("name"), tuple(event.get("literal", ()))
