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
class Move:
    """An instance an edge moves: the way to it, the dictionaries from the outermost with their keys, and the local states
    the edge leaves and enters, None for no instance."""
    mv_path: list
    mv_src: str = field(default=None, metadata={"option": True})
    mv_dst: str = field(default=None, metadata={"option": True})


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
    e_moves: list = field(default_factory=list)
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
    """The datatype local_model; Isabelle writes it by position."""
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
    p_model: Local = field(default=None, metadata={"option": True})
    p_constrains: list = field(default_factory=list)


@dataclass(frozen=True)
class Model:
    m_states: list
    m_channels: list
    m_start: StartEdge
    m_edges: list
    m_ends: list
    m_promotes: list
    m_syncs: list


@dataclass(frozen=True)
class GenEdge:
    g_local: C
    g_key: str
    g_dict: str
    g_src: str
    g_at: object  # a function of the key, the substitution of the local receive variables and the added guards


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
    if t == "Member":
        return C("Member", map_ident(f, e[1]), e[2])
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


def rename(x, e):
    return map_ident(lambda i: C(i.tag, i[1] + x), e)


def rename_recv_vars(x, e):
    return map_ident(lambda i: C(i.tag, i[1] + x) if i.tag == "RecvVar" else i, e)


def substs(sigma, e):
    def f(i):
        if i.tag == "RecvVar":
            t = map_of(sigma, i[1])
            return i if t is None else t
        return i
    return map_ident(f, e)


def then_substs(sigma, tau):
    return [(n, substs(tau, t)) for n, t in sigma] + tau


def substs_pattern(sigma, e):
    return map_pattern(lambda v: substs(sigma, v), lambda n: n, e)


def rename_pattern(x, e):
    return map_pattern(lambda v: rename(x, v), lambda n: n + x, e)


def rename_recv_vars_pattern(x, e):
    return map_pattern(lambda v: rename_recv_vars(x, v), lambda n: n + x, e)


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
    (INTERNAL_REPRESENTATION_ja.md, 空の文字列): true when post is empty, else the post keeping each variable of both."""
    return C("Conj", []) if not post else C("Conjoin", [keep_var(v) for v in post if v in pre])


def state_vars(sts, i):
    st = map_of(sts, i)
    return [] if st is None else [v for v, _ in st.st_vars]


def conj(gs):
    return C("Conj", gs)


# 並行合成

def pattern_name(e):
    if e.tag in ("EvName", "Chan", "Recv", "Send"):
        return e[1]
    return None


def pattern_value(e):
    if e.tag in ("Chan", "Send"):
        return e[2]
    if e.tag == "Recv":
        return C("RecvVar", e[2])
    return None


def unify(a, b):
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


def esc(s):
    return s.replace("_", "_u")


def pair_id(a, b):
    return esc(a) + "__" + esc(b)


def pair_state(a, b):
    return State("(" + a.st_name + ", " + b.st_name + ")", None,
                 [(v + "_1", t) for v, t in a.st_vars] + [(v + "_2", t) for v, t in b.st_vars])


def rename_hint(x, h):
    return [v + x for v in h]


def rename_moves(x, vs):
    """The moves vs of an operand whose state variables and receive variables get the suffix x. An inner dictionary is a
    member of an instance, not a state variable, and keeps its name."""
    return [replace(v, mv_path=[(d + x if i == 0 else d, rename(x, k)) for i, (d, k) in enumerate(v.mv_path)]) for v in vs]


def map_moves(f, vs):
    return [replace(v, mv_path=[(d, f(k)) for d, k in v.mv_path]) for v in vs]


def all_hints(sts, e):
    return every(state_vars(sts, e.e_src), state_vars(sts, e.e_dst))


def with_hints(m, hints_of=all_hints):
    """The model or the local model m, each edge given the hints that its declaration makes of hints_of(states, edge)."""
    k = "l_" if isinstance(m, Local) else "m_"
    sts = getattr(m, k + "states")

    def hinted(e):
        r, w = override(e.e_declared, hints_of(sts, e))
        return replace(e, e_reads=r, e_writes=w)

    return replace(m, **{k + "edges": [hinted(e) for e in getattr(m, k + "edges")],
                         k + "promotes": [(i, p if p.p_model is None else replace(p, p_model=with_hints(p.p_model, hints_of)))
                                          for i, p in getattr(m, k + "promotes")]})


def side(x, vs, p):
    return C("RenameVars", rename(x, p), [(v, v + x) for v in vs])


def sync_edge(sl, sr, a, b):
    r = unify(rename_pattern("_1", a.e_pattern), rename_pattern("_2", b.e_pattern))
    if r is None:
        return None
    ev, extra, sa, sb = r
    return Edge(C("GeneralisedParallelSync", a.e_name, b.e_name), pair_id(a.e_src, b.e_src), pair_id(a.e_dst, b.e_dst), ev,
                conj([substs(sa, rename("_1", a.e_guard)), substs(sb, rename("_2", b.e_guard))] + extra),
                C("Conjoin", [substs(sa, side("_1", state_vars(sl, a.e_dst), a.e_post)),
                              substs(sb, side("_2", state_vars(sr, b.e_dst), b.e_post))]),
                rename_hint("_1", a.e_reads) + rename_hint("_2", b.e_reads),
                rename_hint("_1", a.e_writes) + rename_hint("_2", b.e_writes),
                map_moves(lambda k: substs(sa, k), rename_moves("_1", a.e_moves))
                + map_moves(lambda k: substs(sb, k), rename_moves("_2", b.e_moves)))


def left_edge(sl, a, r):
    return Edge(C("GeneralisedParallelLeft", a.e_name, r[0]), pair_id(a.e_src, r[0]), pair_id(a.e_dst, r[0]),
                rename_pattern("_1", a.e_pattern), rename("_1", a.e_guard),
                C("Conjoin", [side("_1", state_vars(sl, a.e_dst), a.e_post)] + [keep_var(v + "_2") for v, _ in r[1].st_vars]),
                rename_hint("_1", a.e_reads), rename_hint("_1", a.e_writes), rename_moves("_1", a.e_moves))


def right_edge(sr, l, b):
    return Edge(C("GeneralisedParallelRight", l[0], b.e_name), pair_id(l[0], b.e_src), pair_id(l[0], b.e_dst),
                rename_pattern("_2", b.e_pattern), rename("_2", b.e_guard),
                C("Conjoin", [keep_var(v + "_1") for v, _ in l[1].st_vars] + [side("_2", state_vars(sr, b.e_dst), b.e_post)]),
                rename_hint("_2", b.e_reads), rename_hint("_2", b.e_writes), rename_moves("_2", b.e_moves))


def synced(S, e):
    n = pattern_name(e.e_pattern)
    return n is not None and n in S


def channels_agree(cs, ds):
    return all(t == u for c, t in cs for d, u in ds if c == d)


def merge_channels(cs, ds):
    names = [c for c, _ in cs]
    return cs + [(d, t) for d, t in ds if d not in names]


def names_of(evs):
    return [ev[1] for ev in evs if ev.tag == "EvName"]


def plain_names(m):
    return names_of([e.e_pattern for e in m.m_edges])


def inner_pattern(e):
    return inner_pattern(e[1][1]) if e.tag == "Tau" and e[1].tag == "Some" else e


def event_names(m):
    return names_of([inner_pattern(e.e_pattern) for e in m.m_edges])


def known_names(m):
    return plain_names(m) + [c for c, _ in m.m_channels]


def names_clash(L, R):
    return (any(n in [c for c, _ in R.m_channels] for n in event_names(L))
            or any(n in [c for c, _ in L.m_channels] for n in event_names(R)))


# 名前の捕獲

def names(e):
    """The kind, the name and whether an enclosing expression binds the name, of each name in the IST e."""
    t = e.tag
    if t == "Opaque":
        return [x for p in e[1] for x in part_names([q[2] for q in e[1] if q.tag == "BoundText"], p)]
    if t in ("Conj", "Conjoin"):
        return [x for g in e[1] for x in names(g)]
    if t in ("RecvVar", "PreVar", "PostVar"):
        return [({"RecvVar": "NRecv", "PreVar": "NPre", "PostVar": "NPost"}[t], e[1], False)]
    # Of the other constructors, the arguments that are ISTs, in order (a name, a state ID or a renaming is no IST).
    return [x for a in e.args if isinstance(a, C) for x in names(a)]


def pre_names(e):
    """The state variables of the pre-state that the IST e names."""
    return [n for k, n, c in names(e) if k == "NPre"]


def part_names(B, p):
    if p.tag == "Text":
        return []
    if p.tag == "ConstText":
        return [("NConst", p[2], False)]
    if p.tag == "BoundText":
        return [("NBound", p[2], False)]
    return [(k, n, c or n in B) for k, n, c in names(p[1])]


BUILTIN_NAMES = ["fst", "snd", "tuple", "atlocal", "eq", "implies", "absent",
                 "conjoin", "renamevars", "keepvars", "putvars", "removevars"]


def captured(vs, us):
    return any(k != "NRecv" and c or k == "NConst" and n in vs for k, n, c in us) or any(v in BUILTIN_NAMES for v in vs)


def edge_names(e):
    v = pattern_value(inner_pattern(e.e_pattern))
    return names(e.e_guard) + names(e.e_post) + ([] if v is None else names(v))


def edge_vars(sts, e):
    return state_vars(sts, e.e_src) + state_vars(sts, e.e_dst)


def fresh(used, x):
    return next(y for i in range(1, len(used) + 2) for y in [x + "_" + digits(i)] if y not in used)


def avoid_capture(sts, e):
    xs = recv_vars_of(e.e_pattern)
    if not xs:
        return e
    x, us = xs[0], edge_names(e)
    if x not in BUILTIN_NAMES and not any(n == x and (k in ("NConst", "NPre") or c) for k, n, c in us):
        return e
    y = fresh(BUILTIN_NAMES + [n for k, n, c in us] + edge_vars(sts, e), x)

    def s(v):
        return substs([(x, C("RecvVar", y))], v)
    return replace(e, e_pattern=map_pattern(s, lambda n: y, e.e_pattern), e_guard=s(e.e_guard), e_post=s(e.e_post),
                   e_moves=map_moves(s, e.e_moves))


# 並行合成した図

def product(S, L, R):
    sts = [(pair_id(a[0], b[0]), pair_state(a[1], b[1])) for a in L.m_states for b in R.m_states]
    ls, rs = L.m_start, R.m_start
    return Model(
        sts, merge_channels(L.m_channels, R.m_channels),
        StartEdge(C("GeneralisedParallelSync", ls.s_name, rs.s_name), pair_id(ls.s_dst, rs.s_dst),
                  C("Conjoin", [side("_1", state_vars(L.m_states, ls.s_dst), ls.s_post),
                                side("_2", state_vars(R.m_states, rs.s_dst), rs.s_post)])),
        [e for a in L.m_edges for b in R.m_edges if synced(S, a) and synced(S, b)
         for e in [sync_edge(L.m_states, R.m_states, a, b)] if e is not None]
        + [left_edge(L.m_states, a, r) for a in L.m_edges if not synced(S, a) for r in R.m_states]
        + [right_edge(R.m_states, l, b) for l in L.m_states for b in R.m_edges if not synced(S, b)],
        [EndEdge(C("GeneralisedParallelSync", a.t_name, b.t_name), pair_id(a.t_src, b.t_src)) for a in L.m_ends for b in R.m_ends],
        [], L.m_syncs + R.m_syncs)


def parallel(S, L, R):
    P = product(S, L, R)
    if L.m_promotes or R.m_promotes:
        return err("Promotion before parallel composition")
    if not channels_agree(L.m_channels, R.m_channels):
        return err("channel type mismatch")
    if names_clash(L, R):
        return err("an event and a channel share a name")
    if any(synced(S, a) and synced(S, b) and pattern_name(a.e_pattern) == pattern_name(b.e_pattern) and unify(a.e_pattern, b.e_pattern) is None
           for a in L.m_edges for b in R.m_edges):
        return err("an event and a channel share a name")
    if captured(state_vars(P.m_states, P.m_start.s_dst), names(P.m_start.s_post)) or any(
            captured(edge_vars(P.m_states, e), edge_names(e)) for e in P.m_edges):
        return err("a name is captured")
    return ok(replace(P, m_edges=[avoid_capture(P.m_states, e) for e in P.m_edges]))


def parallel_fold(S, m, rs):
    if not rs:
        return ok(m)
    x = parallel(S, m, rs[0])
    return parallel_fold(S, x[1], rs[1:]) if x.tag == "Ok" else x


def parallels(S, m, rs):
    if any(not any(n in known_names(x) for x in [m] + rs) for n in S):
        return err("a synced name is neither an event nor a channel")
    return parallel_fold(S, m, rs)


# 隠蔽

def hide_pattern(H, e):
    n = pattern_name(e)
    return C("Tau", C("Some", e)) if n is not None and n in H else e


def hide(H, m):
    if m.m_promotes:
        return err("Promotion before hiding")
    if not all(n in known_names(m) for n in H):
        return err("a hidden name is neither an event nor a channel")
    return ok(replace(m, m_edges=[replace(e, e_pattern=hide_pattern(H, e.e_pattern)) for e in m.m_edges]))


# 改名

LETTERS = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_"


def is_name(n):
    return n != "" and n[0] in LETTERS and all(c in LETTERS + "0123456789" for c in n) and n != "tau"


def new_name(R, n):
    return next((b for a, b in R if a == n), n)


def rename_event(R, e):
    if e.tag == "Tau" and e[1].tag == "Some":
        return C("Tau", C("Some", rename_event(R, e[1][1])))
    return C(e.tag, new_name(R, e[1]), *e[2:]) if e.tag in ("EvName", "Chan", "Recv", "Send") else e


def rename_events(R, m):
    chs = remdups([(new_name(R, c), t) for c, t in m.m_channels])
    m2 = replace(m, m_channels=chs, m_edges=[replace(e, e_pattern=rename_event(R, e.e_pattern)) for e in m.m_edges])
    if m.m_promotes:
        return err("Promotion before renaming")
    if not distinct([a for a, b in R]):
        return err("a name is renamed twice")
    if not all(a in event_names(m) + [c for c, t in m.m_channels] for a, b in R):
        return err("a renamed name is neither an event nor a channel")
    if not all(is_name(b) for a, b in R):
        return err("a new name is not a name")
    if not channels_agree(chs, chs):
        return err("channel type mismatch")
    if any(n in [c for c, t in chs] for n in event_names(m2)):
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
    return w if pattern_value(inner_pattern(e)) is None else C("Fst", w)


def lift_value(loc, w, e):
    if e.tag == "Tau" and e[1].tag == "Some":
        return lift_value(loc, w, e[1][1])
    if e.tag == "Recv":
        return [(e[2], C("Snd", w))], []
    if e.tag in ("Send", "Chan"):
        return [], [C("Equal", C("Snd", w), loc(e[2]))]
    return [], []


def constrain_guard(loc, kappa, f, g, e):
    if f.tag == "CRecv" and e.tag == "Recv":
        return substs([(f[2], loc(C("RecvVar", e[2])))] + kappa, g) if f[1] == e[1] else None
    if f.tag == "CSend" and e.tag == "Send":
        return substs([(f[2], loc(e[2]))] + kappa, g) if f[1] == e[1] else None
    if f.tag == "CLit":
        d, w = pattern_name(e), pattern_value(e)
        if d is not None and w is not None:
            return C("Implies", C("Equal", loc(w), f[2]), substs(kappa, g)) if f[1] == d else None
        return None
    if f.tag == "CEvent" and e.tag == "EvName":
        return substs(kappa, g) if f[1] == e[1] else None
    if f.tag == "CTau" and e.tag == "Tau":
        return substs(kappa, g)
    return None


def key_names(xs, ks):
    return [(x, k) for d, x in xs for k in [map_of(ks, d)] if k is not None]


def lift_one(j, p, cons, n, ev, g, pre, post, keeps, ms):
    d = p.p_dict

    def at(others, kappa, sigma, gs):
        loc = lambda t: localize(d, kappa, substs(sigma, t))
        cs = [c for a, others_of, f, c0 in cons
              for c in [constrain_guard(loc, [(a, kappa)] + key_names(others_of, others), f, c0, ev)] if c is not None]
        return Edge(C("PromotionLifted", j, n), p.p_parent, p.p_parent, ev,
                    conj([pre(kappa), loc(g)] + gs + cs), post(kappa, sigma),
                    [d] + [x for c in cs for x in pre_names(c)], [] if keeps else [d],
                    [replace(v, mv_path=[(d, kappa)] + v.mv_path) for v in map_moves(loc, ms)])
    return GenEdge(ev, p.p_id_param, d, p.p_parent, at)


def lift_plain(g):
    w, e = C("RecvVar", g.g_key), g.g_local
    kappa = lift_key(w, e)
    sigma, gs = lift_value(lambda t: localize(g.g_dict, kappa, t), w, e)
    return replace(g.g_at([], kappa, sigma, gs), e_pattern=lift_pattern(g.g_dict, g.g_key, e))


def lift_local(j, p, cons, L):
    d = p.p_dict
    return ([lift_one(j, p, cons, s.ls_name, s.ls_pattern, s.ls_guard,
                      lambda k: C("Absent", C("PreVar", d), k),
                      lambda k, sigma, s=s: put_inst(d, k, s.ls_dst, substs(sigma, s.ls_post)), False, [Move([], None, s.ls_dst)]) for s in L.l_starts]
            + [lift_one(j, p, cons, e.e_name, e.e_pattern, e.e_guard,
                        lambda k, e=e: C("AtLocal", C("PreVar", d), k, e.e_src),
                        lambda k, sigma, e=e: put_inst(d, k, e.e_dst, substs(sigma, e.e_post)),
                        e.e_src == e.e_dst and e.e_writes == [], [Move([], e.e_src, e.e_dst)] + e.e_moves) for e in L.l_edges]
            + [lift_one(j, p, cons, e.le_name, e.le_pattern, e.le_guard,
                        lambda k, e=e: C("AtLocal", C("PreVar", d), k, e.le_src),
                        lambda k, sigma: remove_inst(d, k), False, [Move([], e.le_src, None)]) for e in L.l_ends])


def local_patterns(L):
    return [s.ls_pattern for s in L.l_starts] + [e.e_pattern for e in L.l_edges] + [e.le_pattern for e in L.l_ends]


def unify_all(es):
    if not es:
        return None
    if len(es) == 1:
        return es[0], [], [[]]
    r = unify_all(es[1:])
    if r is None:
        return None
    u, gs, sigmas = r
    r2 = unify(es[0], u)
    if r2 is None:
        return None
    u2, gs2, sa, sb = r2
    return u2, gs2 + [substs(sb, g) for g in gs], [sa] + [then_substs(s, sb) for s in sigmas]


def snds(i, w):
    for _ in range(i):
        w = C("Snd", w)
    return w


def combine(s, gs):
    c, ds = s
    n, q = len(gs), gs[0].g_key
    w = C("RecvVar", q)
    xs = ["_" + q + "_" + digits(i + 1) for i in range(n)]
    keys = [C("Fst", snds(i, w)) if i + 1 < n else lift_key(snds(i, w), g.g_local) for i, g in enumerate(gs)]
    ks = [(g.g_dict, kappa) for g, kappa in zip(gs, keys)]
    es = [g.g_at(ks, kappa, [(y, C("RecvVar", y + x)) for y in recv_vars_of(g.g_local)], []) for g, kappa, x in zip(gs, keys, xs)]
    r = unify_all([localize_pattern(g.g_dict, kappa, rename_recv_vars_pattern(x, g.g_local)) for g, kappa, x in zip(gs, keys, xs)])
    if r is None:
        return None
    u, extra, sigmas = r
    tau, lgs = lift_value(lambda t: t, snds(n - 1, w), u)
    reads, writes = [v for e in es for v in e.e_reads], [v for e in es for v in e.e_writes]
    return [g.g_dict for g in gs], Edge(
        C("PromotionSync", [e.e_name for e in es]), es[0].e_src, es[0].e_dst, C("Recv", c, q),
        conj([substs(then_substs(sigma, tau), e.e_guard) for sigma, e in zip(sigmas, es)] + extra + lgs),
        C("Conjoin", [substs(then_substs(sigma, tau), e.e_post) for sigma, e in zip(sigmas, es)]), reads, writes,
        [v for sigma, e in zip(sigmas, es) for v in map_moves(lambda k: substs(then_substs(sigma, tau), k), e.e_moves)])


def choices(xss):
    if not xss:
        return [[]]
    return [[x] + ys for x in xss[0] for ys in choices(xss[1:])]


def apply_sync(gens, s):
    c, ds = s
    per = [[g for g in (map_of(gens, d) or []) if pattern_name(g.g_local) == c] for d in ds]
    return [r for gs in choices(per) if all(g.g_src == gs[0].g_src for g in gs)
            for r in [combine(s, gs)] if r is not None]


def finish(sts, r):
    ds, e = r
    ks = [keep_var(v) for v in state_vars(sts, e.e_src) if v not in ds]
    post = e.e_post
    return replace(e, e_post=C("Conjoin", post[1] + ks) if post.tag == "Conjoin" else C("Conjoin", [post] + ks))


def dict_model(ps, d):
    ls = [p.p_model for i, p in ps if p.p_dict == d and p.p_model is not None]
    return ls[0] if len(ls) == 1 else None


def dict_constrains(ps, d):
    return [(p.p_id_param, other_keys(ps, p), f, g) for i, p in ps if p.p_dict == d for f, g in p.p_constrains]


def other_keys(ps, p):
    return [(q.p_dict, q.p_id_param) for j, q in ps if q.p_parent == p.p_parent and q.p_dict != p.p_dict]


def form_name(f):
    return None if f.tag == "CTau" else f[1]


def form_arg(f):
    return [f[2]] if f.tag in ("CRecv", "CSend") else []


def key_unclear(syncs, d, h):
    """Whether the guard of the constrain h of the dictionary d reads an ID argument name that two other dictionaries of
    the sync share. The ID argument name of its own promote is its own key, whatever the others are named."""
    a, others, f, g = h
    xs = [x for c, ds in syncs if form_name(f) == c and d in ds for d2, x in others if d2 in ds]
    return any(k == "NRecv" and x not in [a] + form_arg(f) and xs.count(x) > 1 for k, x, _ in names(g))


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


def dict_channels(ps, in_sync, d):
    L = dict_model(ps, d)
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
    L = dict_model(ps, ds[0]) if ds else None
    v = map_of(L.l_channels, c) if L is not None else None
    return c, (_foldr_tuple(ks, v) if v is not None else _foldr_tuple(ks[:-1], ks[-1]))


def sync_error(ps, syncs):
    dicts = remdups([p.p_dict for i, p in ps])

    def has(d, c):
        L = dict_model(ps, d)
        return L is not None and c in _names(local_patterns(L))

    def local_ty(d, c):
        L = dict_model(ps, d)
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


def promote_core(sts, chs, pl, ps, syncs):
    dicts = remdups([p.p_dict for i, p in ps])

    def synced_by(d, c):
        return any(c2 == c and d in ds for c2, ds in syncs)

    def local_names(L):
        return [c for c, t in L.l_channels] + _names([inner_pattern(ev) for ev in local_patterns(L)])

    if any(dict_model(ps, d) is None for d in dicts):
        return err("a dictionary needs exactly one local diagram")
    if any(q.p_dict == p.p_dict and q.p_id_type != p.p_id_type for i, p in ps for j, q in ps):
        return err("the blocks of a dictionary disagree on the key type")
    if any(q.p_dict == p.p_dict and q.p_item_type != p.p_item_type for i, p in ps for j, q in ps):
        return err("the blocks of a dictionary disagree on the item type")
    if any(C("Tick") in local_patterns(dict_model(ps, d)) for d in dicts):
        return err("a local diagram has no tick")
    if any(d in [c for c, t in chs] or any(d in local_names(dict_model(ps, d2)) for d2 in dicts) for d in dicts):
        return err("a dictionary and a channel share a name")
    e = sync_error(ps, syncs)
    if e is not None:
        return err(e)
    chans = [x for d in dicts for x in dict_channels(ps, lambda c, d=d: synced_by(d, c), d)] + [sync_channel(ps, s) for s in syncs]
    if any(not any(constrain_guard(lambda v: v, [], f, g, ev) is not None for ev in local_patterns(dict_model(ps, d)))
           for d in dicts for a, others, f, g in dict_constrains(ps, d)):
        return err("a constrain matches no edge")
    if any(key_unclear(syncs, d, h) for d in dicts for h in dict_constrains(ps, d)):
        return err("a constrain reads a key that two other dictionaries name alike")
    if any(c == c2 and t != t2 for c, t in chans for c2, t2 in chans):
        return err("channel type clash between promotions")
    if not channels_agree(chs, chans):
        return err("channel type clash with the enclosing diagram")
    if any(n in [c for c, t in chans] for n in pl):
        return err("an event and a channel share a name")
    gens = [(d, [g for i, p in ps if p.p_dict == d for g in lift_local(i, p, dict_constrains(ps, d), dict_model(ps, d))])
            for d in dicts]
    plain = [([g.g_dict], lift_plain(g)) for d, gs in gens for g in gs
             if pattern_name(g.g_local) is None or not synced_by(d, pattern_name(g.g_local))]
    combined = [r for s in syncs for r in apply_sync(gens, s)]
    es = [finish(sts, r) for r in plain + combined]
    if any(captured(edge_vars(sts, e), edge_names(e)) for e in es):
        return err("a name is captured")
    ids = [i for i, p in ps]
    return ok(([(i, s) for i, s in sts if i not in ids], merge_channels(chs, remdups(chans)),
               [avoid_capture(sts, e) for e in es]))


def with_model(p, L):
    return replace(p, p_model=L)


def _inner(ps):
    return [(i, p, None if p.p_model is None else flatten(p.p_model)) for i, p in ps]


def _first_error(inner):
    return next((r[1] for i, p, r in inner if r is not None and r.tag == "Err"), None)


def _with_inner(inner):
    return [(i, with_model(p, r[1] if r is not None and r.tag == "Ok" else None)) for i, p, r in inner]


def flatten(L):
    inner = _inner(L.l_promotes)
    e = _first_error(inner)
    if e is not None:
        return err(e)
    r = promote_core(L.l_states, L.l_channels, names_of([inner_pattern(ev) for ev in local_patterns(L)]), _with_inner(inner), L.l_syncs)
    if r.tag == "Err":
        return r
    sts, chs, es = r[1]
    return ok(Local(sts, chs, L.l_starts, L.l_edges + es, L.l_ends, [], []))


def promote(m):
    inner = _inner(m.m_promotes)
    e = _first_error(inner)
    if e is not None:
        return err(e)
    r = promote_core(m.m_states, m.m_channels, event_names(m), _with_inner(inner), m.m_syncs)
    if r.tag == "Err":
        return r
    sts, chs, es = r[1]
    return ok(replace(m, m_states=sts, m_channels=chs, m_edges=m.m_edges + es, m_promotes=[], m_syncs=[]))
