"""The internal representation and its operations, transliterated from IR_Spec.thy and IR_Ops_Spec.thy.

Each Isabelle function has a Python function of the same name and the same cases, in the same order,
so a reader can check one against the other. ir_examples.py ties the two: the Isabelle build checks that
the Isabelle functions give the outputs these functions give on the examples (IR_Ops_Generated.thy).

A value of a datatype of IR_Spec.thy is a C (its constructor's name and arguments); an Isabelle list is a
Python list, a pair a Python tuple, a string a Python str, and a record a dataclass. An option is None or the
value itself, except in the argument of Tau, whose None and Some are C("None") and C("Some", x).
"""
from dataclasses import dataclass, field, replace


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
    e_reads: list = field(default=None, metadata={"option": True})
    e_writes: list = field(default=None, metadata={"option": True})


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
    g_edge: Edge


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
    return p if p.tag == "Text" else C("Sub", map_ident(f, p[1]))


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
    if t == "Inst":
        return C("Inst", e[1], bd(e[2]), map_pattern(ex, bd, e[3]))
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
    if e.tag == "Inst":
        return [e[2]] + recv_vars_of(e[3])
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
    if e.tag == "Inst":
        return pattern_name(e[3])
    return None


def pattern_value(e):
    if e.tag in ("Chan", "Send"):
        return e[2]
    if e.tag == "Recv":
        return C("RecvVar", e[2])
    if e.tag == "Inst":
        v = pattern_value(e[3])
        k = C("RecvVar", e[2])
        return k if v is None else C("Tuple", k, v)
    return None


def match_value(e, w):
    if e.tag == "Recv":
        return [], [(e[2], w)]
    if e.tag in ("Send", "Chan"):
        return [C("Equal", e[2], w)], []
    if e.tag == "Inst":
        if pattern_value(e[3]) is None:
            return [], [(e[2], w)]
        gs, sigma = match_value(e[3], C("Snd", w))
        return gs, [(e[2], C("Fst", w))] + sigma
    return [], []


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
    if ta == "Inst" and tb == "Inst":
        r = unify(a[3], b[3])
        if r is None:
            return None
        u, gs, sa, sb = r
        kappa = [(b[2], cp(a[2]))]
        ren = lambda s: [(n, substs(kappa, t)) for n, t in s]
        return C("Inst", a[1], a[2], substs_pattern(kappa, u)), [substs(kappa, g) for g in gs], ren(sa), kappa + ren(sb)
    if ta == "Inst" and tb == "Recv":
        c, w = pattern_name(a[3]), pattern_value(a)
        return (a, [], [], [(b[2], w)]) if c is not None and w is not None and b[1] == c else None
    if ta == "Recv" and tb == "Inst":
        c, w = pattern_name(b[3]), pattern_value(b)
        return (b, [], [(a[2], w)], []) if c is not None and w is not None and a[1] == c else None
    if ta == "Inst" and tb in ("Send", "Chan"):
        if pattern_name(a[3]) != b[1]:
            return None
        gs, sigma = match_value(a, b[2])
        return b, [substs(sigma, g) for g in gs], sigma, []
    if ta in ("Send", "Chan") and tb == "Inst":
        if pattern_name(b[3]) != a[1]:
            return None
        gs, sigma = match_value(b, a[2])
        return a, [substs(sigma, g) for g in gs], [], sigma
    return None


def esc(s):
    return s.replace("_", "_u")


def pair_id(a, b):
    return esc(a) + "__" + esc(b)


def pair_state(a, b):
    return State("(" + a.st_name + ", " + b.st_name + ")", None,
                 [(v + "_1", t) for v, t in a.st_vars] + [(v + "_2", t) for v, t in b.st_vars])


def hints_join(a, b):
    return a + b if a is not None and b is not None else None


def rename_hint(x, h):
    return None if h is None else [v + x for v in h]


def writes_of(sts, e):
    return state_vars(sts, e.e_dst) if e.e_writes is None else e.e_writes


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
                hints_join(rename_hint("_1", a.e_reads), rename_hint("_2", b.e_reads)),
                [v + "_1" for v in writes_of(sl, a)] + [v + "_2" for v in writes_of(sr, b)])


def left_edge(sl, a, r):
    return Edge(C("GeneralisedParallelLeft", a.e_name, r[0]), pair_id(a.e_src, r[0]), pair_id(a.e_dst, r[0]),
                rename_pattern("_1", a.e_pattern), rename("_1", a.e_guard),
                C("Conjoin", [side("_1", state_vars(sl, a.e_dst), a.e_post)] + [keep_var(v + "_2") for v, _ in r[1].st_vars]),
                rename_hint("_1", a.e_reads), [v + "_1" for v in writes_of(sl, a)])


def right_edge(sr, l, b):
    return Edge(C("GeneralisedParallelRight", l[0], b.e_name), pair_id(l[0], b.e_src), pair_id(l[0], b.e_dst),
                rename_pattern("_2", b.e_pattern), rename("_2", b.e_guard),
                C("Conjoin", [keep_var(v + "_1") for v, _ in l[1].st_vars] + [side("_2", state_vars(sr, b.e_dst), b.e_post)]),
                rename_hint("_2", b.e_reads), [v + "_2" for v in writes_of(sr, b)])


def synced(S, e):
    n = pattern_name(e.e_pattern)
    return n is not None and n in S


def channels_agree(cs, ds):
    return all(t == u for c, t in cs for d, u in ds if c == d)


def merge_channels(cs, ds):
    names = [c for c, _ in cs]
    return cs + [(d, t) for d, t in ds if d not in names]


def plain_names(m):
    return [e.e_pattern[1] for e in m.m_edges if e.e_pattern.tag == "EvName"]


def known_names(m):
    return plain_names(m) + [c for c, _ in m.m_channels]


def names_clash(L, R):
    return (any(n in [c for c, _ in R.m_channels] for n in plain_names(L))
            or any(n in [c for c, _ in L.m_channels] for n in plain_names(R)))


def key_clash(ks):
    return any(d == d2 and t != t2 for d, t in ks for d2, t2 in ks)


def inst_keys(t, e):
    if e.tag != "Inst":
        return []
    if pattern_value(e[3]) is None:
        return [(e[1], t)]
    return [(e[1], t[1])] + inst_keys(t[2], e[3]) if t.tag == "TyTuple" else []


def model_keys(m):
    return [k for e in m.m_edges for c in [pattern_name(e.e_pattern)] if c is not None and map_of(m.m_channels, c) is not None
            for k in inst_keys(map_of(m.m_channels, c), e.e_pattern)]


def parallel(S, L, R):
    sts = [(pair_id(a[0], b[0]), pair_state(a[1], b[1])) for a in L.m_states for b in R.m_states]
    if L.m_promotes or R.m_promotes:
        return err("Promotion before parallel composition")
    if not channels_agree(L.m_channels, R.m_channels):
        return err("channel type mismatch")
    if names_clash(L, R):
        return err("an event and a channel share a name")
    if key_clash(model_keys(L) + model_keys(R)):
        return err("dictionaries of the same name disagree on the key type")
    if any(synced(S, a) and synced(S, b) and pattern_name(a.e_pattern) == pattern_name(b.e_pattern) and unify(a.e_pattern, b.e_pattern) is None
           for a in L.m_edges for b in R.m_edges):
        return err("an event and a channel share a name")
    ls, rs = L.m_start, R.m_start
    return ok(Model(
        sts, merge_channels(L.m_channels, R.m_channels),
        StartEdge(C("GeneralisedParallelSync", ls.s_name, rs.s_name), pair_id(ls.s_dst, rs.s_dst),
                  C("Conjoin", [side("_1", state_vars(L.m_states, ls.s_dst), ls.s_post),
                                side("_2", state_vars(R.m_states, rs.s_dst), rs.s_post)])),
        [e for a in L.m_edges for b in R.m_edges if synced(S, a) and synced(S, b)
         for e in [sync_edge(L.m_states, R.m_states, a, b)] if e is not None]
        + [left_edge(L.m_states, a, r) for a in L.m_edges if not synced(S, a) for r in R.m_states]
        + [right_edge(R.m_states, l, b) for l in L.m_states for b in R.m_edges if not synced(S, b)],
        [EndEdge(C("GeneralisedParallelSync", a.t_name, b.t_name), pair_id(a.t_src, b.t_src)) for a in L.m_ends for b in R.m_ends],
        [], L.m_syncs + R.m_syncs))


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
    if e.tag == "Tau":
        return C("Tau", C("Some", C("Inst", d, k, localize_pattern(d, C("RecvVar", k), e))))
    return C("Inst", d, k, localize_pattern(d, C("RecvVar", k), e))


def constrain_guard(loc, kappa, f, g, e):
    if f.tag == "CRecv" and e.tag == "Recv":
        return substs([(f[2], C("RecvVar", e[2]))] + kappa, g) if f[1] == e[1] else None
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


def lift_one(j, p, cons, n, ev, g, pre, post, keeps):
    d, k = p.p_dict, p.p_id_param
    key = C("RecvVar", k)
    loc = lambda v: localize(d, key, v)
    cs = [c for a, f, c0 in cons for c in [constrain_guard(loc, [(a, key)], f, c0, ev)] if c is not None]
    return GenEdge(localize_pattern(d, key, ev), k, d,
                   Edge(C("PromotionLifted", j, n), p.p_parent, p.p_parent, lift_pattern(d, k, ev),
                        conj([pre(key), loc(g)] + cs), post(key),
                        [d] if not cs else None, [] if keeps else [d]))


def lift_local(j, p, cons, L):
    d = p.p_dict
    return ([lift_one(j, p, cons, s.ls_name, s.ls_pattern, s.ls_guard,
                      lambda k: C("Absent", C("PreVar", d), k),
                      lambda k, s=s: put_inst(d, k, s.ls_dst, s.ls_post), False) for s in L.l_starts]
            + [lift_one(j, p, cons, e.e_name, e.e_pattern, e.e_guard,
                        lambda k, e=e: C("AtLocal", C("PreVar", d), k, e.e_src),
                        lambda k, e=e: put_inst(d, k, e.e_dst, e.e_post),
                        e.e_src == e.e_dst and e.e_writes == []) for e in L.l_edges]
            + [lift_one(j, p, cons, e.le_name, e.le_pattern, e.le_guard,
                        lambda k, e=e: C("AtLocal", C("PreVar", d), k, e.le_src),
                        lambda k: remove_inst(d, k), False) for e in L.l_ends])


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


def combine(s, gs):
    c, args = s
    xs = ["_" + digits(i) for i in range(1, len(gs) + 1)]
    keys = [(g.g_key + x, C("RecvVar", q)) for g, (d, q), x in zip(gs, args, xs)]
    es = [g.g_edge for g in gs]
    gps = [(rename_recv_vars(x, e.e_guard), rename_recv_vars(x, e.e_post)) for e, x in zip(es, xs)]
    r = unify_all([substs_pattern([kappa], rename_recv_vars_pattern(x, g.g_local)) for g, kappa, x in zip(gs, keys, xs)])
    if r is None:
        return None
    u, extra, sigmas = r
    sigmas2 = [[kappa] + sigma for kappa, sigma in zip(keys, sigmas)]
    event = u
    for d, q in reversed(args):
        event = C("Inst", d, q, event)
    reads, writes = [], []
    for e in reversed(es):
        reads, writes = hints_join(e.e_reads, reads), hints_join(e.e_writes, writes)
    return [g.g_dict for g in gs], Edge(
        C("PromotionSync", [e.e_name for e in es]), es[0].e_src, es[0].e_dst, event,
        conj([substs(sigma, g) for sigma, (g, p) in zip(sigmas2, gps)] + extra),
        C("Conjoin", [substs(sigma, p) for sigma, (g, p) in zip(sigmas2, gps)]), reads, writes)


def choices(xss):
    if not xss:
        return [[]]
    return [[x] + ys for x in xss[0] for ys in choices(xss[1:])]


def apply_sync(gens, s):
    c, args = s
    per = [[g for g in (map_of(gens, d) or []) if pattern_name(g.g_local) == c] for d, q in args]
    return [r for gs in choices(per) if all(g.g_edge.e_src == gs[0].g_edge.e_src for g in gs)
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
    return [(p.p_id_param, f, g) for i, p in ps if p.p_dict == d for f, g in p.p_constrains]


def dict_key_ty(ps, d):
    ts = [p.p_id_type for i, p in ps if p.p_dict == d]
    return ts[0] if ts else C("TyName", "")


def _names(evs):
    return [n for ev in evs for n in [pattern_name(ev)] if n is not None]


def dict_channels(ps, d):
    L = dict_model(ps, d)
    if L is None:
        return []
    k = dict_key_ty(ps, d)
    return [(n, k if map_of(L.l_channels, n) is None else C("TyTuple", k, map_of(L.l_channels, n)))
            for n in remdups(_names(local_patterns(L)))]


def _foldr_tuple(ks, t):
    for k in reversed(ks):
        t = C("TyTuple", k, t)
    return t


def sync_channel(ps, s):
    c, args = s
    ks = [dict_key_ty(ps, d) for d, q in args]
    L = dict_model(ps, args[0][0]) if args else None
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

    if any(c == "tau" for c, args in syncs):
        return "tau cannot be synced"
    if any(args == [] for c, args in syncs):
        return "a sync needs a dictionary"
    if not distinct([c for c, args in syncs]):
        return "two syncs of one event"
    if any(not distinct([d for d, q in args]) for c, args in syncs):
        return "a sync names one dictionary twice"
    if any(d not in dicts for c, args in syncs for d, q in args):
        return "a sync names an unknown dictionary"
    if any(not has(d, c) for c, args in syncs for d, q in args):
        return "a sync names an event a local diagram lacks"
    if any(local_ty(d, c) != local_ty(d2, c) for c, args in syncs for d, q in args for d2, q2 in args):
        return "channel type clash in a sync"
    if any(not any(all(j in parents(d) for d, q in args) for j in parents(args[0][0])) for c, args in syncs):
        return "the dictionaries of a sync never move in one state"
    return None


def promote_core(sts, chs, ps, syncs):
    dicts = remdups([p.p_dict for i, p in ps])

    def synced_by(d, c):
        return any(c2 == c and d in [d2 for d2, q in args] for c2, args in syncs)

    if any(dict_model(ps, d) is None for d in dicts):
        return err("a dictionary needs exactly one local diagram")
    if any(q.p_dict == p.p_dict and q.p_item_type != p.p_item_type for i, p in ps for j, q in ps):
        return err("the blocks of a dictionary disagree on the item type")
    if any(C("Tick") in local_patterns(dict_model(ps, d)) for d in dicts):
        return err("a local diagram has no tick")
    e = sync_error(ps, syncs)
    if e is not None:
        return err(e)
    chans = [(c, t) for d in dicts for c, t in dict_channels(ps, d) if not synced_by(d, c)] + [sync_channel(ps, s) for s in syncs]
    if any(not any(constrain_guard(lambda v: v, [], f, g, ev) is not None for ev in local_patterns(dict_model(ps, d)))
           for d in dicts for a, f, g in dict_constrains(ps, d)):
        return err("a constrain matches no edge")
    if any(c == c2 and t != t2 for c, t in chans for c2, t2 in chans):
        return err("channel type clash between promotions")
    if not channels_agree(chs, chans):
        return err("channel type clash with the enclosing diagram")
    gens = [(d, [g for i, p in ps if p.p_dict == d for g in lift_local(i, p, dict_constrains(ps, d), dict_model(ps, d))])
            for d in dicts]
    plain = [([g.g_dict], g.g_edge) for d, gs in gens for g in gs
             if pattern_name(g.g_local) is None or not synced_by(d, pattern_name(g.g_local))]
    combined = [r for s in syncs for r in apply_sync(gens, s)]
    if any(not distinct(recv_vars_of(e.e_pattern)) for ds, e in plain + combined):
        return err("an event pattern binds one identifier twice")
    names = [i for i, p in ps]
    return ok(([(i, s) for i, s in sts if i not in names], merge_channels(chs, remdups(chans)),
               [finish(sts, r) for r in plain + combined]))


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
    r = promote_core(L.l_states, L.l_channels, _with_inner(inner), L.l_syncs)
    if r.tag == "Err":
        return r
    sts, chs, es = r[1]
    return ok(Local(sts, chs, L.l_starts, L.l_edges + es, L.l_ends, [], []))


def local_dict_keys(L):
    return [(p.p_dict, p.p_id_type) for i, p in L.l_promotes] + [k for i, p in L.l_promotes if p.p_model is not None
                                                                  for k in local_dict_keys(p.p_model)]


def promote(m):
    ps = m.m_promotes
    keys = [(p.p_dict, p.p_id_type) for i, p in ps] + [k for i, p in ps if p.p_model is not None
                                                        for k in local_dict_keys(p.p_model)]
    inner = _inner(ps)
    if key_clash(keys):
        return err("dictionaries of the same name disagree on the key type")
    e = _first_error(inner)
    if e is not None:
        return err(e)
    r = promote_core(m.m_states, m.m_channels, _with_inner(inner), m.m_syncs)
    if r.tag == "Err":
        return r
    sts, chs, es = r[1]
    return ok(replace(m, m_states=sts, m_channels=chs, m_edges=m.m_edges + es, m_promotes=[], m_syncs=[]))
