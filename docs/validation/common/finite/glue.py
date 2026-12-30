"""Glues for the internal representation of ir.py: render an IST, write the IR JSON, write an Isabelle term,
and read an IR whose guards and posts are Python as a finite-mode model (model.Model).

Three renderings of an IST:
  isabelle: the isabelle glue's string (infinite mode); the JSON of the examples holds it;
  python:   a Python expression in finite mode: a guard is a bool, a post a list of partial post-states;
  predicate: a Python expression in infinite mode: a guard or a post is a bool over the pre-state, the channel
            parameters and the post-state _post. It stands in for an infinite-mode language in the D4 check.
The builtins of BUILTIN_ja.md have one definition per rendering below.
"""
import ast
import re
from dataclasses import fields

from ir import C, constructor_name, recv_vars_of, empty_text, State, Edge, StartEdge, EndEdge, LocalStartEdge, LocalEndEdge, Local, Promote, IR
from model import And, Hidden, Implies, Leaf, Model, Not, Or, TAU, TICK


# The builtins.

class fdict(dict):
    """A dictionary value of a state variable: a dict that can be part of a state, which must be hashable."""

    def __hash__(self):
        if not hasattr(self, "_hash"):  # a value is not changed once it is made
            self._hash = hash(frozenset(self.items()))
        return self._hash


def conjoin(ps):
    out = [{}]
    for p in ps:
        out = [{**a, **b} for a in out for b in p]
    return out


def poststate(**values):
    return values


def renamevars(p, names):
    return [{names.get(v, v): x for v, x in s.items()} for s in p]


def keepvars(v, pre):
    return [{v: pre}]


def putvars(d, pre, k, s, local):
    return [{d: fdict({**pre, k: (s, fdict(r))})} for r in local]


def removevars(d, pre, k):
    return [{d: fdict({x: y for x, y in pre.items() if x != k})}]


def atlocal(d, k, s):
    return k in d and d[k][0] == s


def absent(d, k):
    return k not in d


def others_eq(post, pre, k):
    """The instances of the keys other than k are equal in post and in pre."""
    return {x: y for x, y in post.items() if x != k} == {x: y for x, y in pre.items() if x != k}


BUILTINS = {"fdict": fdict, "poststate": poststate, "conjoin": conjoin, "renamevars": renamevars, "keepvars": keepvars, "putvars": putvars,
            "removevars": removevars, "atlocal": atlocal, "absent": absent, "others_eq": others_eq}


# The top level of an isabelle text. A conjunction there, spelled as render spells it so that a render of a parse gives
# back the text, splits the text into conjuncts; an operator looser than the conjunction there makes the text no
# conjunction; a binder, if, let or case there takes the rest of the text.

_STRING = r"''.*?''|\"[^\"]*\""
_TOKEN = re.compile(_STRING + r"|\\<[A-Za-z]+>|-->|<->|==>|[A-Za-z_][A-Za-z0-9_']*|\s+|.", re.S)
_OPEN = {"(", "[", "{", "\\<lparr>", "\\<lbrakk>", "\u2987"}
_CLOSE = {")", "]", "}", "\\<rparr>", "\\<rbrakk>", "\u2988"}
_CONJ = {"\\<and>"}
_LOOSER = {"|", "\\<or>", "\u2228", "-->", "\\<longrightarrow>", "\u27f6", "<->", "\\<longleftrightarrow>", "\u27f7",
           "==>", "\\<Longrightarrow>", "\u27f9", "\\<equiv>", "\u2261"}
_SCOPES = {"\\<forall>", "\u2200", "ALL", "\\<exists>", "\u2203", "EX", "\\<lambda>", "\u03bb", "%", "THE", "SOME",
           "if", "let", "case"}


def _top_level(text):
    """The spans of the conjunctions at the top level of text, whether an operator looser than the conjunction is
    there, and whether a binder, if, let or case there takes the rest of the text."""
    depth, spans = 0, []
    for m in _TOKEN.finditer(text):
        t = m.group(0)
        if t in _OPEN:
            depth += 1
        elif t in _CLOSE:
            depth -= 1
        elif depth == 0 and t in _SCOPES:
            return spans, False, True
        elif depth == 0 and t in _LOOSER:
            return [], True, False
        elif depth == 0 and t in _CONJ:
            spans.append(m.span())
    return spans, False, False


def _conjunct(text, last) -> bool:
    """Whether text needs no parentheses as a conjunct: nothing looser than the conjunction is at its top level, and a
    binder, if, let or case there takes no conjunct after it (last is whether text is the last conjunct)."""
    _, looser, scoped = _top_level(text)
    return not looser and (last or not scoped)


# Rendering.

def _atomic(e):
    if e.tag in ("RecvVar", "PreVar", "PostVar", "Tuple", "Typed"):
        return True
    if e.tag == "RenameVars":
        return _atomic(e[1])
    if e.tag in ("Conj", "Conjoin") and len(e[1]) == 1:
        return _atomic(e[1][0])
    if e.tag == "Opaque" and len(e[1]) == 1:
        p = e[1][0]
        return p.tag == "Constructor" or (p.tag != "Sub" and " " not in p[1].strip()) or (p.tag == "Sub" and _atomic(p[1]))
    return False


# A type name that needs no parentheses beside a type operator.
_WORD = re.compile(r"[\w.']+")


def type_isabelle(t):
    """The type t in Isabelle's text: the pairs and the partial maps that render_isabelle writes."""
    def component(u):
        text = type_isabelle(u)
        return "(" + text + ")" if u.tag == "TyName" and not _WORD.fullmatch(text) else text

    if t.tag == "TyName":
        return t[1]
    return "(" + component(t[1]) + {"TyTuple": " \\<times> ", "TyDict": " \\<rightharpoonup> "}[t.tag] + component(t[2]) + ")"


def render_isabelle(e):
    r, t = render_isabelle, e.tag

    def a(x):
        return r(x) if _atomic(x) else "(" + r(x) + ")"

    def c(x, last):
        return r(x) if x.tag == "Opaque" and _conjunct(r(x), last) else a(x)

    if t == "Opaque":
        return "".join(a(p[1]) if p.tag == "Sub" else p[1] for p in e[1])
    if t in ("Conj", "Conjoin"):
        return " \\<and> ".join(c(g, i == len(e[1]) - 1) for i, g in enumerate(e[1])) if e[1] else "True"
    if t in ("RecvVar", "PreVar", "PostVar"):
        return e[1] + ("'" if t == "PostVar" else "")
    if t == "Member":
        return e[2] + " " + a(e[1])
    if t == "Subscript":
        return "the (" + a(e[1]) + " " + a(e[2]) + ")"
    if t in ("Fst", "Snd"):
        return t.lower() + " " + a(e[1])
    if t == "Tuple":
        return "(" + r(e[1]) + ", " + r(e[2]) + ")"
    if t == "Typed":
        text = r(e[1])
        # A binder, if, let or case would take the type into its body.
        value = "(" + text + ")" if any(m.group(0) in _SCOPES for m in _TOKEN.finditer(text)) else text
        return "(" + value + " :: " + type_isabelle(e[2]) + ")"
    if t == "AtLocal":
        return "at " + a(e[1]) + " " + a(e[2]) + " ''" + e[3] + "''"
    if t in ("Equal", "KeepVars"):
        x, y = (e[1], e[2]) if t == "Equal" else (e[2], e[3])
        return a(x) + " = " + a(y)
    if t == "Implies":
        return a(e[1]) + " \\<longrightarrow> " + a(e[2])
    if t == "Absent":
        return "absent " + a(e[1]) + " " + a(e[2])
    if t == "RenameVars":
        return r(e[1])
    if t == "PutVars":
        return "putvars " + a(e[2]) + " " + a(e[3]) + " " + a(e[4]) + " ''" + e[5] + "'' " + a(e[6])
    if t == "RemoveVars":
        return "removevars " + a(e[2]) + " " + a(e[3]) + " " + a(e[4])
    raise ValueError(t)


def render_python(e, predicate=False):
    """The python rendering, or the predicate rendering when predicate is true. It writes an identifier by its name,
    the name evaluate binds."""
    def r(x):
        return render_python(x, predicate)

    def a(x):
        return r(x) if _atomic(x) else "(" + r(x) + ")"

    t = e.tag
    if t == "Opaque":
        return "".join(a(p[1]) if p.tag == "Sub" else constructor_name(p[1]) if p.tag == "Constructor" else p[1] for p in e[1])
    if t == "Conj" or (predicate and t == "Conjoin"):
        return " and ".join(a(g) for g in e[1]) if e[1] else "True"
    if t in ("RecvVar", "PreVar"):
        return e[1]
    if t == "PostVar":
        return "_post[" + repr(e[1]) + "]"
    if t == "Member":
        return a(e[1]) + "[" + repr(e[2]) + "]"
    if t == "Subscript":
        return a(e[1]) + "[" + r(e[2]) + "]"
    if t in ("Fst", "Snd"):
        return a(e[1]) + ("[0]" if t == "Fst" else "[1]")
    if t == "Tuple":
        return "(" + r(e[1]) + ", " + r(e[2]) + ")"
    if t == "Typed":
        return a(e[1])
    if t == "AtLocal":
        return "atlocal(" + r(e[1]) + ", " + r(e[2]) + ", " + repr(e[3]) + ")"
    if t == "Equal" or (predicate and t == "KeepVars"):
        x, y = (e[1], e[2]) if t == "Equal" else (e[2], e[3])
        return "(" + r(x) + " == " + r(y) + ")"
    if t == "Implies":
        return "((not " + a(e[1]) + ") or " + a(e[2]) + ")"
    if t == "Absent":
        return "absent(" + r(e[1]) + ", " + r(e[2]) + ")"
    if predicate and t == "RenameVars":
        return r(e[1])
    if predicate and t == "PutVars":
        return ("(atlocal(" + r(e[2]) + ", " + r(e[4]) + ", " + repr(e[5]) + ") and others_eq(" + r(e[2]) + ", " + r(e[3]) +
                ", " + r(e[4]) + ") and " + a(e[6]) + ")")
    if predicate and t == "RemoveVars":
        return "(absent(" + r(e[2]) + ", " + r(e[4]) + ") and others_eq(" + r(e[2]) + ", " + r(e[3]) + ", " + r(e[4]) + "))"
    if t == "Conjoin":
        return "conjoin([" + ", ".join(r(p) for p in e[1]) + "])"
    if t == "RenameVars":
        return "renamevars(" + r(e[1]) + ", " + repr(dict(e[2])) + ")"
    if t == "KeepVars":
        return "keepvars(" + repr(e[1]) + ", " + r(e[3]) + ")"
    if t == "PutVars":
        return "putvars(" + repr(e[1]) + ", " + r(e[3]) + ", " + r(e[4]) + ", " + repr(e[5]) + ", " + r(e[6]) + ")"
    if t == "RemoveVars":
        return "removevars(" + repr(e[1]) + ", " + r(e[3]) + ", " + r(e[4]) + ")"
    raise ValueError(t)


_LEAF = "_csdf_leaf"  # the name PythonGuard calls each leaf by


def evaluate(e, env, predicate=False):
    return eval(render_python(e, predicate), {**BUILTINS, **env})  # one scope: a comprehension reads env too


class PythonGuard:
    """The guard e, whose expressions are Python: its tree and the texts of its leaves, as MODEL_ja.md gives them. An
    operator on booleans is here a conjunction or an implication of the IST, or and, or and not in a text. ==, != and
    if else of booleans stay in a leaf: the text does not tell the types of their operands."""

    def __init__(self, e):
        self.texts = []
        self.tree, called = self._of(e)
        self._code = compile(render_python(called), "guard", "eval")

    def evaluate(self, env):
        """The truth value of each leaf as Python evaluates the guard, None of a leaf it does not evaluate."""
        values = [None] * len(self.texts)

        def leaf(i, x):
            values[i] = bool(x)
            return values[i]

        eval(self._code, {**BUILTINS, **env, _LEAF: leaf})
        return values

    def _leaf(self, x):
        self.texts.append(ast.unparse(x))
        i = len(self.texts) - 1
        return Leaf(i), "%s(%d, (%s))" % (_LEAF, i, self.texts[i])

    def _of_text(self, x):
        """The tree of the expression x of Python, and its text with each leaf passed through _LEAF."""
        if isinstance(x, ast.BoolOp):
            conjunction = isinstance(x.op, ast.And)
            trees, texts = zip(*map(self._of_text, x.values))
            return (And if conjunction else Or)(trees), "(" + (" and " if conjunction else " or ").join(texts) + ")"
        if isinstance(x, ast.UnaryOp) and isinstance(x.op, ast.Not):
            tree, text = self._of_text(x.operand)
            return Not(tree), "(not " + text + ")"
        return self._leaf(x)

    def _of(self, x):
        """The tree of the IST x, and x with each leaf passed through _LEAF: render_python writes its operators, as it
        writes those of the guard."""
        if x.tag == "Conj":
            parts = [self._of(g) for g in x[1]]
            return And(tuple(t for t, _ in parts)), C("Conj", [e for _, e in parts])
        if x.tag == "Implies":
            (premise, p), (conclusion, c) = self._of(x[1]), self._of(x[2])
            return Implies(premise, conclusion), C("Implies", p, c)
        tree, text = self._of_text(ast.parse(render_python(x).strip(), mode="eval").body)
        return tree, C("Opaque", [C("Text", text)])


def parse(text, pre=(), post=(), prm=(), dst=None):
    """The IST of text, as the isabelle glue parses it: the conjunction of the conjuncts at the top level of text, or
    one opaque when there is no conjunction there. The python examples use it too (they write no isabelle conjunction).
    An identifier in pre, post (written with a prime) or prm is an Ident; a string literal, a member and a python
    keyword stay text; any other identifier is a ConstText, or a BoundText when the text binds it.
    dst is the state ID of the destination of a post in Python's finite mode: there the identifier dst or poststate, when it is
    no variable, is a Constructor, and the name of an argument stays text."""
    if text == "":
        return empty_text(pre, post)
    spans, looser, _ = _top_level(text)
    if spans and not looser:
        bounds = [0] + [x for s in spans for x in s] + [len(text)]
        return C("Conj", [_opaque(text[bounds[i]:bounds[i + 1]].strip(), pre, post, prm, dst) for i in range(0, len(bounds), 2)])
    return _opaque(text, pre, post, prm, dst)


_BINDER = re.compile(r"(?:\\<(?:forall|exists|lambda)>|%|\blambda\b|\bfor\b)\s*([A-Za-z_][A-Za-z0-9_]*)")
_ARGUMENT = re.compile(r"\s*=(?!=)")  # what follows the name of an argument in Python, where = is no comparison
_KEYWORDS = ("for", "in", "lambda", "if", "else", "and", "or", "not", "is")


def _opaque(text, pre, post, prm, dst=None):
    """The opaque IST of text, whose identifiers in pre, post or prm are Idents."""
    parts = []

    def text_part(s):
        if parts and parts[-1].tag == "Text":
            parts[-1] = C("Text", parts[-1][1] + s)
        elif s:
            parts.append(C("Text", s))

    last, bound = 0, _BINDER.findall(text)
    for m in re.finditer(_STRING + r"|(?<![A-Za-z0-9_])'[^']*'|\\<[A-Za-z]+>|([A-Za-z_][A-Za-z0-9_]*)('?)", text, re.S):
        text_part(text[last:m.start()])
        name, prime = m.group(1), m.group(2)
        if name is not None and dst is not None and _ARGUMENT.match(text, m.end()):
            text_part(name)
        elif name is not None and not prime and name in bound:
            parts.append(C("BoundText", name, name))
        elif name is not None and prime and name in post:
            parts.append(C("Sub", C("PostVar", name)))
        elif name is not None and not prime and name in prm:
            parts.append(C("Sub", C("RecvVar", name)))
        elif name is not None and not prime and name in pre:
            parts.append(C("Sub", C("PreVar", name)))
        elif dst is not None and name in (dst, "poststate") and text[m.start() - 1:m.start()] != ".":
            parts.append(C("Constructor", dst if name == dst else None))
        elif name is not None and name not in _KEYWORDS and text[m.start() - 1:m.start()] != ".":
            parts.append(C("ConstText", m.group(0), name))
        else:
            text_part(m.group(0))
        last = m.end()
    text_part(text[last:])
    return C("Opaque", parts)


# The IR JSON (IR_ja.md#型), with the one representation isabelle.

def ty_json(t):
    if t.tag == "TyName":
        return {"type": "NAME", "name": [t[1]]}
    if t.tag == "TyDict":
        return {"type": "DICT", "key": ty_json(t[1]), "value": ty_json(t[2])}
    return {"type": "TUPLE", "fst": ty_json(t[1]), "snd": ty_json(t[2])}


def name_json(n):
    t = n.tag
    if t == "Written":
        return {"type": "WRITTEN", "scope": list(n[1]), "src": n[2], "labels": list(n[3]), "dst": n[4]}
    if t == "GeneralisedParallelSync":
        return {"type": "GENERALISED_PARALLEL_SYNC", "left": name_json(n[1]), "right": name_json(n[2])}
    if t == "GeneralisedParallelLeft":
        return {"type": "GENERALISED_PARALLEL_LEFT", "left": name_json(n[1]), "right_state": n[2]}
    if t == "GeneralisedParallelRight":
        return {"type": "GENERALISED_PARALLEL_RIGHT", "left_state": n[1], "right": name_json(n[2])}
    if t == "PromotionLifted":
        return {"type": "PROMOTION_LIFTED", "promote": n[1], "local": name_json(n[2])}
    return {"type": "PROMOTION_SYNC", "edges": [name_json(x) for x in n[1]]}


def event_json(e):
    t = e.tag
    if t == "EvName":
        return {"type": "EVENT", "name": e[1]}
    if t == "Tau":
        return {"type": "TAU", "original": event_json(e[1][1]) if e[1].tag == "Some" else None}
    if t == "Tick":
        return {"type": "TICK"}
    if t == "Chan":
        return {"type": "CHAN", "name": e[1], "literal": [render_isabelle(e[2])]}
    if t == "Recv":
        return {"type": "RECV", "name": e[1], "free_ident": [e[2]]}
    return {"type": "SEND", "name": e[1], "expr": [render_isabelle(e[2])]}


def _states_json(sts):
    return {i: {"name": s.st_name, "parent": s.st_parent, "vars": [{"name": v, "type": ty_json(t)} for v, t in s.st_vars]}
            for i, s in sts}


def _edge_json(e, i, scope=""):
    return {"type": "EDGE", "id": scope + "e" + str(i), "name": name_json(e.e_name), "src": e.e_src, "dst": e.e_dst,
            "pattern": event_json(e.e_pattern), "guard": [render_isabelle(e.e_guard)], "post": [render_isabelle(e.e_post)],
            "declared_hints": dict(zip(("reads", "writes"), e.e_declared)), "hints": [{"reads": e.e_reads, "writes": e.e_writes}]}


def _constrain_json(f, g):
    """The constrain of the form f and the guard g: a form with a value names its channel and its argument."""
    t = f.tag
    if t == "CTau":
        return {"form": "TAU", "guard": [render_isabelle(g)]}
    if t == "CEvent":
        return {"form": "EVENT", "name": f[1], "guard": [render_isabelle(g)]}
    return {"form": {"CBind": "BIND", "CLit": "CHAN"}[t], "name": f[1],
            "arg": [f[2] if t != "CLit" else render_isabelle(f[2])], "guard": [render_isabelle(g)]}


def _promotes_json(ps, scope=""):
    """The promotes ps; the IDs of the edges of a local IR start with the IDs of the promote states that hold it,
    so that no two edges of the IR share an ID."""
    return {i: {"parent": p.p_parent, "dict": p.p_dict, "id_param": [p.p_id_param], "id_type": ty_json(p.p_id_type),
                "item_type": ty_json(p.p_item_type),
                "ir": None if p.p_ir is None else local_json(p.p_ir, scope + i + "."),
                "constrains": [_constrain_json(f, g) for f, g in p.p_constrains]}
            for i, p in ps}


def _syncs_json(sy):
    return [{"channel": c, "dicts": ds} for c, ds in sy]


def local_json(L, scope):
    return {"states": _states_json(L.l_states), "channels": {c: {"name": c, "field_type": ty_json(t)} for c, t in L.l_channels},
            "start_edges": [{"type": "LOCAL_START_EDGE", "id": scope + "ls" + str(i), "name": name_json(s.ls_name), "dst": s.ls_dst,
                             "pattern": event_json(s.ls_pattern), "guard": [render_isabelle(s.ls_guard)],
                             "post": [render_isabelle(s.ls_post)]} for i, s in enumerate(L.l_starts)],
            "edges": [_edge_json(e, i, scope) for i, e in enumerate(L.l_edges)],
            "end_edges": [{"type": "LOCAL_END_EDGE", "id": scope + "le" + str(i), "name": name_json(t.le_name), "src": t.le_src,
                           "pattern": event_json(t.le_pattern), "guard": [render_isabelle(t.le_guard)]} for i, t in enumerate(L.l_ends)],
            "promotes": _promotes_json(L.l_promotes, scope), "syncs": _syncs_json(L.l_syncs)}


def ir_json(m):
    return {"version": "1.0.0", "langs": ["isabelle"], "states": _states_json(m.ir_states),
            "channels": {c: {"name": c, "field_type": ty_json(t)} for c, t in m.ir_channels},
            "start_edge": {"type": "START_EDGE", "id": "s0", "name": name_json(m.ir_start.s_name), "dst": m.ir_start.s_dst,
                           "post": [render_isabelle(m.ir_start.s_post)]},
            "edges": [_edge_json(e, i) for i, e in enumerate(m.ir_edges)],
            "end_edges": [{"type": "END_EDGE", "id": "t" + str(i), "name": name_json(t.t_name), "src": t.t_src,
                           "pattern": {"type": "TICK"}} for i, t in enumerate(m.ir_ends)],
            "promotes": _promotes_json(m.ir_promotes), "syncs": _syncs_json(m.ir_syncs), "raw": ""}


# Reading the IR JSON back, with the isabelle glue's parse and the names each text may refer to
# (IR_ja.md#文字列が指しうる名前): a guard, the pre-state and the identifiers the edge's event binds;
# a post, also the post-state; a send value, the pre-state.

def _ty(j):
    if j["type"] == "NAME":
        return C("TyName", j["name"][0])
    if j["type"] == "DICT":
        return C("TyDict", _ty(j["key"]), _ty(j["value"]))
    return C("TyTuple", _ty(j["fst"]), _ty(j["snd"]))


def _name(j):
    t = j["type"]
    if t == "WRITTEN":
        return C("Written", j["scope"], j["src"], j["labels"], j["dst"])
    if t == "GENERALISED_PARALLEL_SYNC":
        return C("GeneralisedParallelSync", _name(j["left"]), _name(j["right"]))
    if t == "GENERALISED_PARALLEL_LEFT":
        return C("GeneralisedParallelLeft", _name(j["left"]), j["right_state"])
    if t == "GENERALISED_PARALLEL_RIGHT":
        return C("GeneralisedParallelRight", j["left_state"], _name(j["right"]))
    if t == "PROMOTION_LIFTED":
        return C("PromotionLifted", j["promote"], _name(j["local"]))
    return C("PromotionSync", [_name(x) for x in j["edges"]])


def _event(j, pre):
    t = j["type"]
    if t == "EVENT":
        return C("EvName", j["name"])
    if t == "TAU":
        return C("Tau", C("None") if j["original"] is None else C("Some", _event(j["original"], pre)))
    if t == "TICK":
        return C("Tick")
    if t == "CHAN":
        return C("Chan", j["name"], parse(j["literal"][0]))
    if t == "RECV":
        return C("Recv", j["name"], j["free_ident"][0])
    return C("Send", j["name"], parse(j["expr"][0], pre=pre))


def _scoped_event(j, pre):
    """The event of j, whose send values may refer to pre, and the identifiers it binds."""
    ev = _event(j, pre)
    return ev, recv_vars_of(ev)


def _vars(states, i):
    return [v["name"] for v in states[i]["vars"]] if i in states else []


def _states(j):
    return [(i, State(s["name"], s["parent"], [(v["name"], _ty(v["type"])) for v in s["vars"]])) for i, s in j.items()]


def _edge(j, states):
    pre, post = _vars(states, j["src"]), _vars(states, j["dst"])
    ev, prm = _scoped_event(j["pattern"], pre)
    return Edge(_name(j["name"]), j["src"], j["dst"], ev, parse(j["guard"][0], pre=pre, prm=prm),
                parse(j["post"][0], pre=pre, post=post, prm=prm), j["hints"][0]["reads"], j["hints"][0]["writes"],
                (j["declared_hints"]["reads"], j["declared_hints"]["writes"]))


def _promotes(j, states, syncs):
    def form(c):
        if c["form"] == "TAU":
            return C("CTau")
        if c["form"] == "EVENT":
            return C("CEvent", c["name"])
        f = {"BIND": "CBind", "CHAN": "CLit"}[c["form"]]
        return C(f, c["name"], c["arg"][0] if f != "CLit" else parse(c["arg"][0]))

    def common(d):
        """The state variables that the parent states of every block of the dictionary d hold."""
        parents = [_vars(states, p["parent"]) for p in j.values() if p["dict"] == d]
        return [v for v in parents[0] if all(v in vs for vs in parents)]

    def keys(p, c):
        """The ID arguments the guard of the constrain c of p reads: that of p, and on a synced event those of the promotes
        that move the other dictionaries of the sync in the same state."""
        ds = [d for s in syncs if s["channel"] == c.get("name") and p["dict"] in s["dicts"] for d in s["dicts"]]
        return p["id_param"][:1] + [q["id_param"][0] for q in j.values()
                                    if q["parent"] == p["parent"] and q["dict"] != p["dict"] and q["dict"] in ds]

    return [(i, Promote(p["parent"], p["dict"], p["id_param"][0], _ty(p["id_type"]), _ty(p["item_type"]),
                        None if p["ir"] is None else _local(p["ir"]),
                        [(form(c), parse(c["guard"][0], pre=common(p["dict"]),
                                         prm=(c["arg"][:1] if c["form"] == "BIND" else []) + keys(p, c)))
                         for c in p["constrains"]]))
            for i, p in j.items()]


def _syncs(j):
    return [(s["channel"], s["dicts"]) for s in j]


def _local(j):
    sts = j["states"]
    starts = []
    for s in j["start_edges"]:
        ev, prm = _scoped_event(s["pattern"], [])
        starts.append(LocalStartEdge(_name(s["name"]), s["dst"], ev, parse(s["guard"][0], prm=prm),
                                     parse(s["post"][0], post=_vars(sts, s["dst"]), prm=prm)))
    ends = []
    for t in j["end_edges"]:
        pre = _vars(sts, t["src"])
        ev, prm = _scoped_event(t["pattern"], pre)
        ends.append(LocalEndEdge(_name(t["name"]), t["src"], ev, parse(t["guard"][0], pre=pre, prm=prm)))
    return Local(_states(sts), [(c, _ty(x["field_type"])) for c, x in j["channels"].items()], starts,
                 [_edge(e, sts) for e in j["edges"]], ends, _promotes(j["promotes"], sts, j["syncs"]), _syncs(j["syncs"]))


def load_ir(j):
    """The IR of the IR JSON j (ir_json's inverse on the examples)."""
    sts, s = j["states"], j["start_edge"]
    return IR(_states(sts), [(c, _ty(x["field_type"])) for c, x in j["channels"].items()],
                 StartEdge(_name(s["name"]), s["dst"], parse(s["post"][0], post=_vars(sts, s["dst"]))),
                 [_edge(e, sts) for e in j["edges"]], [EndEdge(_name(t["name"]), t["src"]) for t in j["end_edges"]],
                 _promotes(j["promotes"], sts, j["syncs"]), _syncs(j["syncs"]))


# Isabelle terms of the values of ir.py.

def _isa_string(s):
    """The Isabelle term of the string s. A literal cannot hold the quote ', so each quote is the character
    CHR 0x27, appended to the literal before it."""
    assert all(" " <= ch <= "~" and ch != "\\" for ch in s), s
    pieces = s.split("'")
    if len(pieces) == 1:
        return "''" + s + "''"
    terms = [t for i, p in enumerate(pieces) for t in (["''" + p + "''"] if p else []) + (["[CHR 0x27]"] if i < len(pieces) - 1 else [])]
    return "(" + " @ ".join(terms) + ")"


def _bracketed(x) -> bool:
    """Whether the Isabelle term of x needs no parentheses as an argument."""
    if isinstance(x, C):
        return not x.args
    return x is None or isinstance(x, (str, list, tuple)) or type(x).__name__ not in ("Local", "Promote")


def isabelle_term(x):
    def a(y):
        return isabelle_term(y) if _bracketed(y) else "(" + isabelle_term(y) + ")"

    if x is None:
        return "None"
    if isinstance(x, C):
        return " ".join([x.tag] + [a(y) for y in x.args])
    if isinstance(x, str):
        return _isa_string(x)
    if isinstance(x, list):
        return "[" + ", ".join(isabelle_term(y) for y in x) + "]"
    if isinstance(x, tuple):
        return "(" + ", ".join(isabelle_term(y) for y in x) + ")"

    def val(f):
        v = getattr(x, f.name)
        return "Some " + a(v) if f.metadata.get("option") and v is not None else isabelle_term(v)

    fs = [f for f in fields(x) if f.metadata.get("isabelle", True)]
    if type(x).__name__ in ("Local", "Promote"):
        return " ".join([type(x).__name__] + ["(" + val(f) + ")" for f in fs])
    return "\\<lparr>" + ", ".join(f.name + " = " + val(f) for f in fs) + "\\<rparr>"


# Reading an IR whose expressions are Python as a finite-mode model.

def unbound(e, value):
    """The event pattern of model.py for the IR event pattern e; value evaluates a literal."""
    t = e.tag
    if t == "EvName":
        return (e[1],)
    if t == "Tau":
        return TAU if e[1].tag == "None" else Hidden(unbound(e[1][1], value))
    if t == "Tick":
        return TICK
    if t == "Chan":
        return (e[1], "!", value(e[2]))
    if t == "Recv":
        return (e[1], "?")
    return (e[1], "!")


def binding(e, b):
    """The receive variables the IR event pattern e binds in the event b."""
    if e.tag == "Tau" and e[1].tag == "Some":
        return binding(e[1][1], b.event)
    if e.tag == "Recv":
        return {e[2]: b[1]}
    return {}


def send_expr(e):
    """The expression the IR event pattern e sends."""
    return send_expr(e[1][1]) if e.tag == "Tau" else e[2]


def interpret(m, inputs):
    """The finite-mode model of the IR m, whose guards, posts and sends are Python."""
    names = {i: [v for v, _ in s.st_vars] for i, s in m.ir_states}

    def mk(i, d):
        """The state i of the partial map d: as the constructor of a generated type does, it refuses a d that lacks a state
        variable or has another."""
        if set(d) != set(names[i]):
            raise TypeError("%s: missing %s, unexpected %s" % (i, sorted(set(names[i]) - set(d)), sorted(set(d) - set(names[i]))))
        return (i,) + tuple(d[v] for v in names[i])

    def env(s, e, b):
        return {**var_of(s), **binding(e.e_pattern, b)}

    edges = [(e.e_src, i, e.e_dst) for i, e in enumerate(m.ir_edges)] + [(t.t_src, ("end", j), None) for j, t in enumerate(m.ir_ends)]
    value = lambda x: evaluate(x, {})

    def name(i):
        if i == "start":
            return repr(m.ir_start.s_name)
        return repr(m.ir_ends[i[1]].t_name) if isinstance(i, tuple) else repr(m.ir_edges[i].e_name)

    def pattern(i):
        return TICK if isinstance(i, tuple) else unbound(m.ir_edges[i].e_pattern, value)

    guards = [PythonGuard(e.e_guard) for e in m.ir_edges]

    def guard(i, s, b):
        return isinstance(i, tuple) or evaluate(m.ir_edges[i].e_guard, env(s, m.ir_edges[i], b))

    def leaves(i, s, b):
        return [] if isinstance(i, tuple) else guards[i].evaluate(env(s, m.ir_edges[i], b))

    def trans(i, s, b):
        e = m.ir_edges[i]
        return [mk(e.e_dst, d) for d in evaluate(e.e_post, {e.e_dst: poststate, **env(s, e, b)})]

    def send(i, s):
        return evaluate(send_expr(m.ir_edges[i].e_pattern), var_of(s))

    def var_of(s):
        return dict(zip(names[s[0]], s[1:]))

    def dict_of(v):
        return v if isinstance(v, fdict) else None

    def local_id(v):
        """Python has no type to tell a pair of a state ID and a record from a pair of a text and a dictionary."""
        return v[0] if isinstance(v, tuple) and len(v) == 2 and isinstance(v[0], str) and isinstance(v[1], fdict) else None

    def put_entry(x, k, y, s):
        d = dict_of(var_of(s).get(x))
        return None if d is None else mk(s[0], {**var_of(s), x: fdict({**{j: z for j, z in d.items() if j != k}, **({} if y is None else {k: y})})})

    return Model(var_of=var_of, dict_of=dict_of, local_id=local_id, put_entry=put_entry,
                 init=lambda: [mk(m.ir_start.s_dst, d) for d in evaluate(m.ir_start.s_post, {m.ir_start.s_dst: poststate})],
                 state_id=lambda s: s[0],
                 edges=edges, name=name, pattern=pattern, inputs=inputs, guard=guard, leaves=leaves,
                 guard_tree=lambda i: And(()) if isinstance(i, tuple) else guards[i].tree,
                 leaf_texts=lambda i: [] if isinstance(i, tuple) else guards[i].texts, trans=trans, send=send, start_edge="start")


def lts(m):
    """The initial states and the transitions (s, event, s' or None for tick) reachable in m."""
    init = set(m.init())
    seen, todo, steps = set(init), list(init), set()
    while todo:
        s = todo.pop()
        for src, e, dst in m.edges:
            if src != m.state_id(s):
                continue
            for b in m.events(e, s):
                if not m.guard(e, s, b):
                    continue
                if dst is None:
                    steps.add((s, b, None))
                    continue
                for t in m.trans(e, s, b):
                    steps.add((s, b, t))
                    if t not in seen:
                        seen.add(t)
                        todo.append(t)
    return init, steps
