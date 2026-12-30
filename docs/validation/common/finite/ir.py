"""The internal representation and its operations, transliterated from IR_Spec.thy and IR_Ops_Spec.thy.

Each Isabelle function has a Python function of the same name and the same cases, in the same order,
so a reader can check one against the other. ir_examples.py ties the two: the Isabelle build checks that
the Isabelle functions give the outputs these functions give on the examples (IR_Ops_Generated_Examples.thy).

A value of a datatype of IR_Spec.thy is a C (its constructor's name and arguments); an Isabelle list is a
Python list, a pair a Python tuple, a string a Python str, and a record a dataclass. An option is None or the
value itself, except in the argument of Tau, whose None and Some are C("None") and C("Some", x).
"""
from dataclasses import dataclass, field, replace

from hints import every, override


class C(tuple):
    """A constructor of a datatype of IR_Spec.thy applied to its arguments."""

    def __new__(cls, tag, *args):
        return super().__new__(cls, (tag,) + args)

    @property
    def tag(self):
        return self[0]

    @property
    def args(self):
        return self[1:]

    def __repr__(self):
        return "C" + super().__repr__()


def ok(x):
    return C("Ok", x)


def err(s):
    return C("Err", s)


@dataclass(frozen=True)
class State:
    st_name: str
    st_parent: str = field(default=None, metadata={"option": True})
    st_vars: list = field(default_factory=list)


@dataclass(frozen=True)
class Edge:
    e_name: C
    e_src: str
    e_dst: str
    e_pattern: C
    e_guard: C
    e_post: C
    e_reads: list = None   # None only until with_hints gives the edge its hints
    e_writes: list = None
    e_declared: tuple = field(default=(None, None), metadata={"isabelle": False})  # the reads and the writes the diagram declares


@dataclass(frozen=True)
class StartEdge:
    s_name: C
    s_dst: str
    s_post: C


@dataclass(frozen=True)
class EndEdge:
    t_name: C
    t_src: str


@dataclass(frozen=True)
class LocalStartEdge:
    ls_name: C
    ls_dst: str
    ls_pattern: C
    ls_guard: C
    ls_post: C


@dataclass(frozen=True)
class LocalEndEdge:
    le_name: C
    le_src: str
    le_pattern: C
    le_guard: C


@dataclass(frozen=True)
class Local:
    """The datatype local_ir; Isabelle writes it by position."""
    l_states: list
    l_channels: list
    l_starts: list
    l_edges: list
    l_ends: list
    l_promotes: list
    l_syncs: list


@dataclass(frozen=True)
class Promote:
    """The datatype promote; Isabelle writes it by position."""
    p_parent: str
    p_dict: str
    p_id_param: str
    p_id_type: C
    p_item_type: C
    p_ir: Local = field(default=None, metadata={"option": True})
    p_constrains: list = field(default_factory=list)


@dataclass(frozen=True)
class IR:
    ir_states: list
    ir_channels: list
    ir_start: StartEdge
    ir_edges: list
    ir_ends: list
    ir_promotes: list
    ir_syncs: list


@dataclass(frozen=True)
class LiftableEdge:
    g_pattern: C
    g_id_param: str
    g_dict: str
    g_parent: str
    g_make_edge: object  # a function of the key, the substitution of the local receive variables and the added guards


def map_of(xs, k):
    return next((v for x, v in xs if x == k), None)


def remdups(xs):
    """Isabelle's remdups keeps the last occurrence of each element."""
    return [x for i, x in enumerate(xs) if x not in xs[i + 1:]]


def distinct(xs):
    return len(xs) == len(set(xs))


# IST の書き換え

def map_ident(f, e):
    t = e.tag
    if t == "Opaque":
        return C("Opaque", [map_ident_part(f, p) for p in e[1]])
    if t in ("Conj", "Conjoin"):
        return C(t, [map_ident(f, g) for g in e[1]])
    if t in ("RecvVar", "PreVar", "PostVar"):
        return f(e)
    if t in ("Member", "Typed"):
        return C(t, map_ident(f, e[1]), e[2])
    if t == "AtLocal":
        return C("AtLocal", map_ident(f, e[1]), map_ident(f, e[2]), e[3])
    if t == "RenameVars":
        return C("RenameVars", map_ident(f, e[1]), e[2])
    if t == "KeepVars":
        return C("KeepVars", e[1], map_ident(f, e[2]), map_ident(f, e[3]))
    if t == "PutVars":
        return C("PutVars", e[1], map_ident(f, e[2]), map_ident(f, e[3]), map_ident(f, e[4]), e[5], map_ident(f, e[6]))
    if t == "RemoveVars":
        return C("RemoveVars", e[1], map_ident(f, e[2]), map_ident(f, e[3]), map_ident(f, e[4]))
    # Subscript, Fst, Snd, Tuple, Equal, Implies, Absent: every argument is an IST.
    return C(t, *[map_ident(f, a) for a in e.args])


def map_ident_part(f, p):
    return C("Sub", map_ident(f, p[1])) if p.tag == "Sub" else p


def map_pattern(ex, bd, e):
    t = e.tag
    if t == "Tau" and e[1].tag == "Some":
        return C("Tau", C("Some", map_pattern(ex, bd, e[1][1])))
    if t == "Chan":
        return C("Chan", e[1], ex(e[2]))
    if t == "Recv":
        return C("Recv", e[1], bd(e[2]))
    if t == "Send":
        return C("Send", e[1], ex(e[2]))
    return e


def add_suffix(x, e):
    return map_ident(lambda i: C(i.tag, i[1] + x), e)


def add_suffix_to_recv_vars(x, e):
    return map_ident(lambda i: C(i.tag, i[1] + x) if i.tag == "RecvVar" else i, e)


def subst_recv_vars(sigma, e):
    def f(i):
        if i.tag == "RecvVar":
            t = map_of(sigma, i[1])
            return i if t is None else t
        return i
    return map_ident(f, e)


def compose_substs(sigma, tau):
    return [(n, subst_recv_vars(tau, t)) for n, t in sigma] + tau


def subst_recv_vars_in_pattern(sigma, e):
    return map_pattern(lambda v: subst_recv_vars(sigma, v), lambda n: n, e)


def add_suffix_to_pattern(x, e):
    return map_pattern(lambda v: add_suffix(x, v), lambda n: n + x, e)


def add_suffix_to_pattern_recv_vars(x, e):
    return map_pattern(lambda v: add_suffix_to_recv_vars(x, v), lambda n: n + x, e)


def recv_vars_of(e):
    if e.tag == "Tau" and e[1].tag == "Some":
        return recv_vars_of(e[1][1])
    if e.tag == "Recv":
        return [e[2]]
    return []


def digits(n):
    return str(n)


def keep_var(v):
    return C("KeepVars", v, C("PostVar", v), C("PreVar", v))


def empty_text(pre, post):
    """The IST of the empty string that may name the pre-state variables pre and the post-state variables post
    (IR_ja.md, 空の文字列): true when post is empty, else the post keeping each variable of both."""
    return C("Conj", []) if not post else C("Conjoin", [keep_var(v) for v in post if v in pre])


def state_vars(sts, i):
    st = map_of(sts, i)
    return [] if st is None else [v for v, _ in st.st_vars]


# 並行合成

def pattern_name(e):
    if e.tag in ("EvName", "Chan", "Recv", "Send"):
        return e[1]
    return None


def pattern_field(e):
    if e.tag in ("Chan", "Send"):
        return e[2]
    if e.tag == "Recv":
        return C("RecvVar", e[2])
    return None


def unify_patterns(a, b):
    ta, tb = a.tag, b.tag
    cp = lambda x: C("RecvVar", x)
    if ta == "EvName" and tb == "EvName":
        return (a, [], [], []) if a[1] == b[1] else None
    if ta in ("Chan", "Send", "Recv") and tb in ("Chan", "Send", "Recv"):
        if a[1] != b[1]:
            return None
        if ta == "Chan" and tb == "Chan":
            return a, [C("Equal", a[2], b[2])], [], []
        if ta == "Chan" and tb == "Send":
            return a, [C("Equal", a[2], b[2])], [], []
        if ta == "Send" and tb == "Chan":
            return b, [C("Equal", a[2], b[2])], [], []
        if ta == "Send" and tb == "Send":
            return a, [C("Equal", a[2], b[2])], [], []
        if ta == "Recv" and tb in ("Chan", "Send"):
            return b, [], [(a[2], b[2])], []
        if ta in ("Chan", "Send") and tb == "Recv":
            return a, [], [], [(b[2], a[2])]
        return a, [], [], [(b[2], cp(a[2]))]
    return None


def parallel_escape_state_id(s):
    return s.replace("_", "_u")


def parallel_state_id(a, b):
    return parallel_escape_state_id(a) + "__" + parallel_escape_state_id(b)


def parallel_state(a, b):
    return State("(" + a.st_name + ", " + b.st_name + ")", None,
                 [(v + "_1", t) for v, t in a.st_vars] + [(v + "_2", t) for v, t in b.st_vars])


def add_suffix_to_hint(x, h):
    return [v + x for v in h]


def all_hints(sts, e):
    return every(state_vars(sts, e.e_src), state_vars(sts, e.e_dst))


def with_hints(m, hints_of=all_hints):
    """The IR or the local IR m, each edge given the hints that its declaration makes of hints_of(states, edge)."""
    k = "l_" if isinstance(m, Local) else "ir_"
    sts = getattr(m, k + "states")

    def hinted(e):
        r, w = override(e.e_declared, hints_of(sts, e))
        return replace(e, e_reads=r, e_writes=w)

    return replace(m, **{k + "edges": [hinted(e) for e in getattr(m, k + "edges")],
                         k + "promotes": [(i, p if p.p_ir is None else replace(p, p_ir=with_hints(p.p_ir, hints_of)))
                                          for i, p in getattr(m, k + "promotes")]})


def parallel_operand_post(x, vs, p):
    return C("RenameVars", add_suffix(x, p), [(v, v + x) for v in vs])


def parallel_sync_edge(sl, sr, a, b):
    r = unify_patterns(add_suffix_to_pattern("_1", a.e_pattern), add_suffix_to_pattern("_2", b.e_pattern))
    if r is None:
        return None
    ev, extra, sa, sb = r
    return Edge(C("GeneralisedParallelSync", a.e_name, b.e_name), parallel_state_id(a.e_src, b.e_src), parallel_state_id(a.e_dst, b.e_dst), ev,
                C("Conj", [subst_recv_vars(sa, add_suffix("_1", a.e_guard)), subst_recv_vars(sb, add_suffix("_2", b.e_guard))] + extra),
                C("Conjoin", [subst_recv_vars(sa, parallel_operand_post("_1", state_vars(sl, a.e_dst), a.e_post)),
                              subst_recv_vars(sb, parallel_operand_post("_2", state_vars(sr, b.e_dst), b.e_post))]),
                add_suffix_to_hint("_1", a.e_reads) + add_suffix_to_hint("_2", b.e_reads),
                add_suffix_to_hint("_1", a.e_writes) + add_suffix_to_hint("_2", b.e_writes))


def parallel_left_edge(sl, a, r):
    return Edge(C("GeneralisedParallelLeft", a.e_name, r[0]), parallel_state_id(a.e_src, r[0]), parallel_state_id(a.e_dst, r[0]),
                add_suffix_to_pattern("_1", a.e_pattern), add_suffix("_1", a.e_guard),
                C("Conjoin", [parallel_operand_post("_1", state_vars(sl, a.e_dst), a.e_post)] + [keep_var(v + "_2") for v, _ in r[1].st_vars]),
                add_suffix_to_hint("_1", a.e_reads), add_suffix_to_hint("_1", a.e_writes))


def parallel_right_edge(sr, l, b):
    return Edge(C("GeneralisedParallelRight", l[0], b.e_name), parallel_state_id(l[0], b.e_src), parallel_state_id(l[0], b.e_dst),
                add_suffix_to_pattern("_2", b.e_pattern), add_suffix("_2", b.e_guard),
                C("Conjoin", [keep_var(v + "_1") for v, _ in l[1].st_vars] + [parallel_operand_post("_2", state_vars(sr, b.e_dst), b.e_post)]),
                add_suffix_to_hint("_2", b.e_reads), add_suffix_to_hint("_2", b.e_writes))


def parallel_synced(S, e):
    n = pattern_name(e.e_pattern)
    return n is not None and n in S


def common_channels_have_same_type(cs, ds):
    return all(t == u for c, t in cs for d, u in ds if c == d)


def merge_channels(cs, ds):
    names = [c for c, _ in cs]
    return cs + [(d, t) for d, t in ds if d not in names]


def fieldless_names(evs):
    return [ev[1] for ev in evs if ev.tag == "EvName"]


def unhidden_fieldless_names(m):
    return fieldless_names([e.e_pattern for e in m.ir_edges])


def inner_pattern(e):
    return inner_pattern(e[1][1]) if e.tag == "Tau" and e[1].tag == "Some" else e


def original_name(e):
    """The name of the event pattern e, of a hidden one that of its original."""
    return pattern_name(inner_pattern(e))


def original_fieldless_names(m):
    return fieldless_names([inner_pattern(e.e_pattern) for e in m.ir_edges])


def fieldless_and_channel_names(m):
    return unhidden_fieldless_names(m) + [c for c, _ in m.ir_channels]


def parallel_names_clash(L, R):
    return (any(n in [c for c, _ in R.ir_channels] for n in original_fieldless_names(L))
            or any(n in [c for c, _ in L.ir_channels] for n in original_fieldless_names(R)))


# 名前の捕獲

def constructor_name(i):
    """The name of the constructor of the state i, or of the one that names no state (BUILTIN_ja.md#状態の構成子)."""
    return "poststate" if i is None else i


def names_in_ist(e):
    """The kind, the name and whether an enclosing expression binds the name, of each name in the IST e."""
    t = e.tag
    if t == "Opaque":
        return [x for p in e[1] for x in names_in_part([q[2] for q in e[1] if q.tag == "BoundText"], p)]
    if t in ("Conj", "Conjoin"):
        return [x for g in e[1] for x in names_in_ist(g)]
    if t in ("RecvVar", "PreVar", "PostVar"):
        return [({"RecvVar": "NRecv", "PreVar": "NPre", "PostVar": "NPost"}[t], e[1], False)]
    if t == "Typed":
        return names_in_ist(e[1])
    # Of the other constructors, the arguments that are ISTs, in order (a name, a state ID or a renaming is no IST).
    return [x for a in e.args if isinstance(a, C) for x in names_in_ist(a)]


def pre_names(e):
    """The state variables of the pre-state that the IST e names."""
    return [n for k, n, c in names_in_ist(e) if k == "NPre"]


def names_in_part(B, p):
    if p.tag == "Text":
        return []
    if p.tag == "ConstText":
        return [("NConst", p[2], False)]
    if p.tag == "Constructor":
        return [("NConst", constructor_name(p[1]), False)]
    if p.tag == "BoundText":
        return [("NBound", p[2], False)]
    return [(k, n, c or n in B) for k, n, c in names_in_ist(p[1])]


BUILTIN_NAMES = ["fst", "snd", "tuple", "atlocal", "eq", "implies", "absent",
                 "conjoin", "renamevars", "keepvars", "putvars", "removevars"]


def unavoidable_capture(vs, us):
    return any(k != "NRecv" and c or k == "NConst" and n in vs for k, n, c in us) or any(v in BUILTIN_NAMES for v in vs)


def names_in_edge(e):
    v = pattern_field(inner_pattern(e.e_pattern))
    return names_in_ist(e.e_guard) + names_in_ist(e.e_post) + ([] if v is None else names_in_ist(v))


def edge_state_vars(sts, e):
    return state_vars(sts, e.e_src) + state_vars(sts, e.e_dst)


def fresh_name(used, x):
    return next(y for i in range(1, len(used) + 2) for y in [x + "_" + digits(i)] if y not in used)


def avoid_recv_var_capture(sts, e):
    xs = recv_vars_of(e.e_pattern)
    if not xs:
        return e
    x, us = xs[0], names_in_edge(e)
    if x not in BUILTIN_NAMES and not any(n == x and (k in ("NConst", "NPre") or c) for k, n, c in us):
        return e
    y = fresh_name(BUILTIN_NAMES + [n for k, n, c in us] + edge_state_vars(sts, e), x)

    def s(v):
        return subst_recv_vars([(x, C("RecvVar", y))], v)
    return replace(e, e_pattern=map_pattern(s, lambda n: y, e.e_pattern), e_guard=s(e.e_guard), e_post=s(e.e_post))


# 並行合成した図

def parallel_unsafe(S, L, R):
    sts = [(parallel_state_id(a[0], b[0]), parallel_state(a[1], b[1])) for a in L.ir_states for b in R.ir_states]
    ls, rs = L.ir_start, R.ir_start
    return IR(
        sts, merge_channels(L.ir_channels, R.ir_channels),
        StartEdge(C("GeneralisedParallelSync", ls.s_name, rs.s_name), parallel_state_id(ls.s_dst, rs.s_dst),
                  C("Conjoin", [parallel_operand_post("_1", state_vars(L.ir_states, ls.s_dst), ls.s_post),
                                parallel_operand_post("_2", state_vars(R.ir_states, rs.s_dst), rs.s_post)])),
        [e for a in L.ir_edges for b in R.ir_edges if parallel_synced(S, a) and parallel_synced(S, b)
         for e in [parallel_sync_edge(L.ir_states, R.ir_states, a, b)] if e is not None]
        + [parallel_left_edge(L.ir_states, a, r) for a in L.ir_edges if not parallel_synced(S, a) for r in R.ir_states]
        + [parallel_right_edge(R.ir_states, l, b) for l in L.ir_states for b in R.ir_edges if not parallel_synced(S, b)],
        [EndEdge(C("GeneralisedParallelSync", a.t_name, b.t_name), parallel_state_id(a.t_src, b.t_src)) for a in L.ir_ends for b in R.ir_ends],
        [], L.ir_syncs + R.ir_syncs)


def parallel(S, L, R):
    P = parallel_unsafe(S, L, R)
    if L.ir_promotes or R.ir_promotes:
        return err("Promotion before parallel composition")
    if not common_channels_have_same_type(L.ir_channels, R.ir_channels):
        return err("channel type mismatch")
    if parallel_names_clash(L, R):
        return err("an event and a channel share a name")
    if any(parallel_synced(S, a) and parallel_synced(S, b) and pattern_name(a.e_pattern) == pattern_name(b.e_pattern) and unify_patterns(a.e_pattern, b.e_pattern) is None
           for a in L.ir_edges for b in R.ir_edges):
        return err("an event and a channel share a name")
    if unavoidable_capture(state_vars(P.ir_states, P.ir_start.s_dst), names_in_ist(P.ir_start.s_post)) or any(
            unavoidable_capture(edge_state_vars(P.ir_states, e), names_in_edge(e)) for e in P.ir_edges):
        return err("a name is captured")
    return ok(replace(P, ir_edges=[avoid_recv_var_capture(P.ir_states, e) for e in P.ir_edges]))


def parallel_fold(S, m, rs):
    if not rs:
        return ok(m)
    x = parallel(S, m, rs[0])
    return parallel_fold(S, x[1], rs[1:]) if x.tag == "Ok" else x


def parallel_all(S, m, rs):
    if any(not any(n in fieldless_and_channel_names(x) for x in [m] + rs) for n in S):
        return err("a synced name is neither an event nor a channel")
    return parallel_fold(S, m, rs)


# 隠蔽

def hide_pattern(H, e):
    n = pattern_name(e)
    return C("Tau", C("Some", e)) if n is not None and n in H else e


def hide(H, m):
    if m.ir_promotes:
        return err("Promotion before hiding")
    if not all(n in fieldless_and_channel_names(m) for n in H):
        return err("a hidden name is neither an event nor a channel")
    return ok(replace(m, ir_edges=[replace(e, e_pattern=hide_pattern(H, e.e_pattern)) for e in m.ir_edges]))


# 改名

LETTERS = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_"


def rename_valid_name(n):
    return n != "" and n[0] in LETTERS and all(c in LETTERS + "0123456789" for c in n) and n not in ("tau", "tick")


def rename_name(R, n):
    return next((b for a, b in R if a == n), n)


def rename_pattern(R, e):
    if e.tag == "Tau" and e[1].tag == "Some":
        return C("Tau", C("Some", rename_pattern(R, e[1][1])))
    return C(e.tag, rename_name(R, e[1]), *e[2:]) if e.tag in ("EvName", "Chan", "Recv", "Send") else e


def rename(R, m):
    chs = remdups([(rename_name(R, c), t) for c, t in m.ir_channels])
    m2 = replace(m, ir_channels=chs, ir_edges=[replace(e, e_pattern=rename_pattern(R, e.e_pattern)) for e in m.ir_edges])
    if m.ir_promotes:
        return err("Promotion before renaming")
    if not distinct([a for a, b in R]):
        return err("a name is renamed twice")
    if not all(a in original_fieldless_names(m) + [c for c, t in m.ir_channels] for a, b in R):
        return err("a renamed name is neither an event nor a channel")
    if not all(rename_valid_name(b) for a, b in R):
        return err("a new name is not a name")
    if not common_channels_have_same_type(chs, chs):
        return err("channel type mismatch")
    if any(n in [c for c, t in chs] for n in original_fieldless_names(m2)):
        return err("an event and a channel share a name")
    return ok(m2)


# Promotion

def localize(d, k, e):
    def f(i):
        if i.tag in ("PreVar", "PostVar"):
            return C("Member", C("Snd", C("Subscript", C(i.tag, d), k)), i[1])
        return i
    return map_ident(f, e)


def localize_pattern(d, k, e):
    return map_pattern(lambda v: localize(d, k, v), lambda n: n, e)


def put_inst(d, k, s, p):
    return C("PutVars", d, C("PostVar", d), C("PreVar", d), k, s, localize(d, k, p))


def remove_inst(d, k):
    return C("RemoveVars", d, C("PostVar", d), C("PreVar", d), k)


def lift_pattern(d, k, e):
    if e.tag == "Tau" and e[1].tag == "None":
        return C("Tau", C("Some", C("Recv", d, k)))
    if e.tag == "Tau":
        return C("Tau", C("Some", lift_pattern(d, k, e[1][1])))
    c = pattern_name(e)
    return e if c is None else C("Recv", c, k)


def lift_key(w, e):
    return w if pattern_field(inner_pattern(e)) is None else C("Fst", w)


def lift_field(loc, w, e):
    if e.tag == "Tau" and e[1].tag == "Some":
        return lift_field(loc, w, e[1][1])
    if e.tag == "Recv":
        return [(e[2], C("Snd", w))], []
    if e.tag in ("Send", "Chan"):
        return [], [C("Equal", C("Snd", w), loc(e[2]))]
    return [], []


def constrain_guard(loc, kappa, f, g, e):
    if f.tag in ("CBind", "CLit"):
        w = pattern_field(e)
        if w is None or f[1] != pattern_name(e):
            return None
        if f.tag == "CBind":
            return subst_recv_vars([(f[2], loc(w))] + kappa, g)
        return C("Implies", C("Equal", loc(w), f[2]), subst_recv_vars(kappa, g))
    if f.tag == "CEvent" and e.tag == "EvName":
        return subst_recv_vars(kappa, g) if f[1] == e[1] else None
    if f.tag == "CTau" and e.tag == "Tau":
        return subst_recv_vars(kappa, g)
    return None


def dict_keys_by_id_param(xs, ks):
    return [(x, k) for d, x in xs for k in [map_of(ks, d)] if k is not None]


def make_liftable_edge(j, p, cons, n, ev, g, pre, post, keeps):
    d = p.p_dict

    def at(others, kappa, sigma, gs):
        loc = lambda t: localize(d, kappa, subst_recv_vars(sigma, t))
        cs = [c for a, others_of, f, c0 in cons
              for c in [constrain_guard(loc, [(a, kappa)] + dict_keys_by_id_param(others_of, others), f, c0, ev)] if c is not None]
        return Edge(C("PromotionLifted", j, n), p.p_parent, p.p_parent, ev,
                    C("Conj", [pre(kappa), loc(g)] + gs + cs), post(kappa, sigma),
                    [d] + [x for c in cs for x in pre_names(c)], [] if keeps else [d])
    return LiftableEdge(ev, p.p_id_param, d, p.p_parent, at)


def lift_unsynced_edge(g):
    w, e = C("RecvVar", g.g_id_param), g.g_pattern
    kappa = lift_key(w, e)
    sigma, gs = lift_field(lambda t: localize(g.g_dict, kappa, t), w, e)
    return replace(g.g_make_edge([], kappa, sigma, gs), e_pattern=lift_pattern(g.g_dict, g.g_id_param, e))


def liftable_edges(j, p, cons, L):
    d = p.p_dict
    return ([make_liftable_edge(j, p, cons, s.ls_name, s.ls_pattern, s.ls_guard,
                      lambda k: C("Absent", C("PreVar", d), k),
                      lambda k, sigma, s=s: put_inst(d, k, s.ls_dst, subst_recv_vars(sigma, s.ls_post)), False) for s in L.l_starts]
            + [make_liftable_edge(j, p, cons, e.e_name, e.e_pattern, e.e_guard,
                        lambda k, e=e: C("AtLocal", C("PreVar", d), k, e.e_src),
                        lambda k, sigma, e=e: put_inst(d, k, e.e_dst, subst_recv_vars(sigma, e.e_post)),
                        e.e_src == e.e_dst and e.e_writes == []) for e in L.l_edges]
            + [make_liftable_edge(j, p, cons, e.le_name, e.le_pattern, e.le_guard,
                        lambda k, e=e: C("AtLocal", C("PreVar", d), k, e.le_src),
                        lambda k, sigma: remove_inst(d, k), False) for e in L.l_ends])


def local_patterns(L):
    return [s.ls_pattern for s in L.l_starts] + [e.e_pattern for e in L.l_edges] + [e.le_pattern for e in L.l_ends]


def unify_all_patterns(es):
    if not es:
        return None
    if len(es) == 1:
        return es[0], [], [[]]
    r = unify_all_patterns(es[1:])
    if r is None:
        return None
    u, gs, sigmas = r
    r2 = unify_patterns(es[0], u)
    if r2 is None:
        return None
    u2, gs2, sa, sb = r2
    return u2, gs2 + [subst_recv_vars(sb, g) for g in gs], [sa] + [compose_substs(s, sb) for s in sigmas]


def iterate_snd(i, w):
    for _ in range(i):
        w = C("Snd", w)
    return w


def lift_synced_edges(s, gs):
    c, ds = s
    n, q = len(gs), gs[0].g_id_param
    w = C("RecvVar", q)
    xs = ["_" + q + "_" + digits(i + 1) for i in range(n)]
    keys = [C("Fst", iterate_snd(i, w)) if i + 1 < n else lift_key(iterate_snd(i, w), g.g_pattern) for i, g in enumerate(gs)]
    ks = [(g.g_dict, kappa) for g, kappa in zip(gs, keys)]
    es = [g.g_make_edge(ks, kappa, [(y, C("RecvVar", y + x)) for y in recv_vars_of(g.g_pattern)], []) for g, kappa, x in zip(gs, keys, xs)]
    r = unify_all_patterns([localize_pattern(g.g_dict, kappa, add_suffix_to_pattern_recv_vars(x, g.g_pattern)) for g, kappa, x in zip(gs, keys, xs)])
    if r is None:
        return None
    u, extra, sigmas = r
    tau, lgs = lift_field(lambda t: t, iterate_snd(n - 1, w), u)
    reads, writes = [v for e in es for v in e.e_reads], [v for e in es for v in e.e_writes]
    return [g.g_dict for g in gs], Edge(
        C("PromotionSync", [e.e_name for e in es]), es[0].e_src, es[0].e_dst, C("Recv", c, q),
        C("Conj", [subst_recv_vars(compose_substs(sigma, tau), e.e_guard) for sigma, e in zip(sigmas, es)] + extra + lgs),
        C("Conjoin", [subst_recv_vars(compose_substs(sigma, tau), e.e_post) for sigma, e in zip(sigmas, es)]), reads, writes)


def product_lists(xss):
    if not xss:
        return [[]]
    return [[x] + ys for x in xss[0] for ys in product_lists(xss[1:])]


def lift_all_synced_edges(gens, s):
    c, ds = s
    per = [[g for g in (map_of(gens, d) or []) if pattern_name(g.g_pattern) == c] for d in ds]
    return [r for gs in product_lists(per) if all(g.g_parent == gs[0].g_parent for g in gs)
            for r in [lift_synced_edges(s, gs)] if r is not None]


def keep_vars_except_dicts(sts, r):
    ds, e = r
    ks = [keep_var(v) for v in state_vars(sts, e.e_src) if v not in ds]
    post = e.e_post
    return replace(e, e_post=C("Conjoin", post[1] + ks) if post.tag == "Conjoin" else C("Conjoin", [post] + ks))


def dict_local_ir(ps, d):
    ls = [p.p_ir for i, p in ps if p.p_dict == d and p.p_ir is not None]
    return ls[0] if len(ls) == 1 else None


def dict_constrains(ps, d):
    return [(p.p_id_param, other_dict_id_params(ps, p), f, g) for i, p in ps if p.p_dict == d for f, g in p.p_constrains]


def other_dict_id_params(ps, p):
    return [(q.p_dict, q.p_id_param) for j, q in ps if q.p_parent == p.p_parent and q.p_dict != p.p_dict]


def constrain_name(f):
    return None if f.tag == "CTau" else f[1]


def constrain_arg(f):
    return [f[2]] if f.tag == "CBind" else []


def constrain_key_unclear(syncs, d, h):
    """Whether the guard of the constrain h of the dictionary d reads an ID argument name that two other dictionaries of
    the sync share. The ID argument name of its own promote is its own key, whatever the others are named."""
    a, others, f, g = h
    xs = [x for c, ds in syncs if constrain_name(f) == c and d in ds for d2, x in others if d2 in ds]
    return any(k == "NRecv" and x not in [a] + constrain_arg(f) and xs.count(x) > 1 for k, x, _ in names_in_ist(g))


def dict_key_ty(ps, d):
    ts = [p.p_id_type for i, p in ps if p.p_dict == d]
    return ts[0] if ts else C("TyName", "")


def _names(evs):
    return [n for ev in evs for n in [pattern_name(ev)] if n is not None]


def lift_channel(d, t, cs, e):
    if e.tag == "Tau" and e[1].tag == "None":
        return [(d, t)]
    if e.tag == "Tau":
        return lift_channel(d, t, cs, e[1][1])
    n = pattern_name(e)
    if n is None:
        return []
    v = map_of(cs, n)
    return [(n, t if v is None else C("TyTuple", t, v))]


def dict_unsynced_channels(ps, in_sync, d):
    L = dict_local_ir(ps, d)
    if L is None:
        return []
    k = dict_key_ty(ps, d)
    return remdups([x for ev in local_patterns(L) if pattern_name(ev) is None or not in_sync(pattern_name(ev))
                    for x in lift_channel(d, k, L.l_channels, ev)])


def _foldr_tuple(ks, t):
    for k in reversed(ks):
        t = C("TyTuple", k, t)
    return t


def sync_channel(ps, s):
    c, ds = s
    ks = [dict_key_ty(ps, d) for d in ds]
    L = dict_local_ir(ps, ds[0]) if ds else None
    v = map_of(L.l_channels, c) if L is not None else None
    return c, (_foldr_tuple(ks, v) if v is not None else _foldr_tuple(ks[:-1], ks[-1]))


def sync_error(ps, syncs):
    dicts = remdups([p.p_dict for i, p in ps])

    def has(d, c):
        L = dict_local_ir(ps, d)
        return L is not None and c in _names(local_patterns(L))

    def local_ty(d, c):
        L = dict_local_ir(ps, d)
        return None if L is None else map_of(L.l_channels, c)

    def parents(d):
        return [p.p_parent for i, p in ps if p.p_dict == d]

    if any(c == "tau" for c, ds in syncs):
        return "tau cannot be synced"
    if any(ds == [] for c, ds in syncs):
        return "a sync needs a dictionary"
    if not distinct([c for c, ds in syncs]):
        return "two syncs of one event"
    if any(not distinct(ds) for c, ds in syncs):
        return "a sync names one dictionary twice"
    if any(d not in dicts for c, ds in syncs for d in ds):
        return "a sync names an unknown dictionary"
    if any(not has(d, c) for c, ds in syncs for d in ds):
        return "a sync names an event a local diagram lacks"
    if any(local_ty(d, c) != local_ty(d2, c) for c, ds in syncs for d in ds for d2 in ds):
        return "channel type clash in a sync"
    if any(not any(all(j in parents(d) for d in ds) for j in parents(ds[0])) for c, ds in syncs):
        return "the dictionaries of a sync never move in one state"
    return None


def promote(sts, chs, pl, ps, syncs):
    dicts = remdups([p.p_dict for i, p in ps])

    def synced_by(d, c):
        return any(c2 == c and d in ds for c2, ds in syncs)

    def local_names(L):
        return [c for c, t in L.l_channels] + _names([inner_pattern(ev) for ev in local_patterns(L)])

    if any(dict_local_ir(ps, d) is None for d in dicts):
        return err("a dictionary needs exactly one local diagram")
    if any(q.p_dict == p.p_dict and q.p_id_type != p.p_id_type for i, p in ps for j, q in ps):
        return err("the blocks of a dictionary disagree on the key type")
    if any(q.p_dict == p.p_dict and q.p_item_type != p.p_item_type for i, p in ps for j, q in ps):
        return err("the blocks of a dictionary disagree on the item type")
    if any(C("Tick") in local_patterns(dict_local_ir(ps, d)) for d in dicts):
        return err("a local diagram has no tick")
    if any(d in [c for c, t in chs] or any(d in local_names(dict_local_ir(ps, d2)) for d2 in dicts) for d in dicts):
        return err("a dictionary and a channel share a name")
    e = sync_error(ps, syncs)
    if e is not None:
        return err(e)
    chans = [x for d in dicts for x in dict_unsynced_channels(ps, lambda c, d=d: synced_by(d, c), d)] + [sync_channel(ps, s) for s in syncs]
    if any(not any(constrain_guard(lambda v: v, [], f, g, ev) is not None for ev in local_patterns(dict_local_ir(ps, d)))
           for d in dicts for a, others, f, g in dict_constrains(ps, d)):
        return err("a constrain matches no edge")
    if any(constrain_key_unclear(syncs, d, h) for d in dicts for h in dict_constrains(ps, d)):
        return err("a constrain reads a key that two other dictionaries name alike")
    if any(c == c2 and t != t2 for c, t in chans for c2, t2 in chans):
        return err("channel type clash between promotions")
    if not common_channels_have_same_type(chs, chans):
        return err("channel type clash with the enclosing diagram")
    if any(n in [c for c, t in chans] for n in pl):
        return err("an event and a channel share a name")
    gens = [(d, [g for i, p in ps if p.p_dict == d for g in liftable_edges(i, p, dict_constrains(ps, d), dict_local_ir(ps, d))])
            for d in dicts]
    plain = [([g.g_dict], lift_unsynced_edge(g)) for d, gs in gens for g in gs
             if pattern_name(g.g_pattern) is None or not synced_by(d, pattern_name(g.g_pattern))]
    combined = [r for s in syncs for r in lift_all_synced_edges(gens, s)]
    es = [keep_vars_except_dicts(sts, r) for r in plain + combined]
    if any(unavoidable_capture(edge_state_vars(sts, e), names_in_edge(e)) for e in es):
        return err("a name is captured")
    ids = [i for i, p in ps]
    return ok(([(i, s) for i, s in sts if i not in ids], merge_channels(chs, remdups(chans)),
               [avoid_recv_var_capture(sts, e) for e in es]))


def promote_with_local_ir(p, L):
    return replace(p, p_ir=L)


def _inner(ps):
    return [(i, p, None if p.p_ir is None else promote_all_local(p.p_ir)) for i, p in ps]


def _first_error(inner):
    return next((r[1] for i, p, r in inner if r is not None and r.tag == "Err"), None)


def _with_inner(inner):
    return [(i, promote_with_local_ir(p, r[1] if r is not None and r.tag == "Ok" else None)) for i, p, r in inner]


def promote_all_local(L):
    inner = _inner(L.l_promotes)
    e = _first_error(inner)
    if e is not None:
        return err(e)
    r = promote(L.l_states, L.l_channels, fieldless_names([inner_pattern(ev) for ev in local_patterns(L)]), _with_inner(inner), L.l_syncs)
    if r.tag == "Err":
        return r
    sts, chs, es = r[1]
    return ok(Local(sts, chs, L.l_starts, L.l_edges + es, L.l_ends, [], []))


def promote_all(m):
    inner = _inner(m.ir_promotes)
    e = _first_error(inner)
    if e is not None:
        return err(e)
    r = promote(m.ir_states, m.ir_channels, original_fieldless_names(m), _with_inner(inner), m.ir_syncs)
    if r.tag == "Err":
        return r
    sts, chs, es = r[1]
    return ok(replace(m, ir_states=sts, ir_channels=chs, ir_edges=m.ir_edges + es, ir_promotes=[], ir_syncs=[]))


# 値の型

def map_typed_fields(f, chs, e):
    """The event pattern e, whose value v on the channel c is f of the type chs gives c (None without one) and v."""
    if e.tag == "Tau" and e[1].tag == "Some":
        return C("Tau", C("Some", map_typed_fields(f, chs, e[1][1])))
    return C(e.tag, e[1], f(map_of(chs, e[1]), e[2])) if e.tag in ("Chan", "Send") else e


def map_typed_fields_in_ir(f, m):
    """The IR m with map_typed_fields applied to its event patterns, those of its local diagrams included."""
    def edges(chs, es):
        return [replace(e, e_pattern=map_typed_fields(f, chs, e.e_pattern)) for e in es]

    def promotes(ps):
        return [(i, promote_with_local_ir(p, None if p.p_ir is None else local(p.p_ir))) for i, p in ps]

    def local(L):
        chs = L.l_channels
        return replace(L, l_starts=[replace(s, ls_pattern=map_typed_fields(f, chs, s.ls_pattern)) for s in L.l_starts],
                       l_edges=edges(chs, L.l_edges),
                       l_ends=[replace(t, le_pattern=map_typed_fields(f, chs, t.le_pattern)) for t in L.l_ends],
                       l_promotes=promotes(L.l_promotes))

    return replace(m, ir_edges=edges(m.ir_channels, m.ir_edges), ir_promotes=promotes(m.ir_promotes))


def add_field_types(m):
    """The IR m, each literal and send value of whose event patterns has the type of its channel."""
    return map_typed_fields_in_ir(lambda t, v: v if t is None else C("Typed", v, t), m)


def remove_field_types(m):
    """The IR m, each literal and send value of whose event patterns is without its outermost type."""
    return map_typed_fields_in_ir(lambda t, v: v[1] if v.tag == "Typed" else v, m)


def with_field_types(f, ms):
    """What a command that applies the function f makes of the ISTs parse gives, ms, before render (IR_Commands_Spec's
    run_on_repr)."""
    r = f([add_field_types(m) for m in ms])
    return ok(remove_field_types(r[1])) if r.tag == "Ok" else r


def unname_constructors(e):
    """The post e, each constructor of the destination state in which is the one that names no state."""
    if e.tag == "Constructor":
        return C("Constructor", None)
    return C(e.tag, *[[unname_constructors(x) if isinstance(x, C) else x for x in a] if isinstance(a, list)
                      else unname_constructors(a) if isinstance(a, C) else a for a in e.args])


def unname_local_constructors(m):
    """The IR m, whose local diagrams, nested ones too, name no state by a constructor."""
    def promotes(ps):
        return [(i, p if p.p_ir is None else promote_with_local_ir(p, local(p.p_ir))) for i, p in ps]

    def local(L):
        return replace(L, l_starts=[replace(s, ls_post=unname_constructors(s.ls_post)) for s in L.l_starts],
                       l_edges=[replace(e, e_post=unname_constructors(e.e_post)) for e in L.l_edges], l_promotes=promotes(L.l_promotes))

    return replace(m, ir_promotes=promotes(m.ir_promotes))


def csdfirpromote(m):
    """What the command makes of the ISTs parse gives. An instance is a value of the dictionary: its post-states have no
    type of a state of the global diagram."""
    return with_field_types(lambda ms: promote_all(ms[0]), [unname_local_constructors(m)])


def csdfirparallel(sync, ms):
    """What the command makes of the ISTs parse gives. The product has no state of an operand."""
    return with_field_types(lambda ns: parallel_all(sync, ns[0], ns[1:]),
                            [replace(m, ir_start=replace(m.ir_start, s_post=unname_constructors(m.ir_start.s_post)),
                                     ir_edges=[replace(e, e_post=unname_constructors(e.e_post)) for e in m.ir_edges]) for m in ms])
