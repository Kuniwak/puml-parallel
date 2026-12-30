"""The hints of an edge (ANNOTATION_ja.md): the pair of the state variables it reads and those it writes.

python_hints is the method HINTS of a python glue whose finite-mode post is a list of post-states, each written by the
constructor of the destination state (BUILTIN_ja.md#状態の構成子) or as a dictionary from each state variable to its value. csdfirhints is the command of IR_COMMANDS_ja.md over the IR JSON.
"""
import ast
import copy

from invariants import irs


def override(declared, hints):
    """The pair that a declaration (a half None where nothing is declared) makes of the pair hints: the declared reads,
    and those of the writes that are declared. Both pairs being right makes this one right."""
    (dr, dw), (r, w) = declared, hints
    return r if dr is None else dr, w if dw is None else [v for v in w if v in dw]


def every(src, dst):
    """The hints right for every edge: it reads every variable of its source and writes every variable of either end."""
    return src, dst + [v for v in src if v not in dst]


def _names(t):
    return {n.id for n in ast.walk(t) if isinstance(n, ast.Name)}


def _values(t, constructors):
    """The expression of each state variable in the text t of a post-state; None when t is no application of one of the
    constructors to named arguments and no dictionary with literal keys."""
    if isinstance(t, ast.Dict) and all(isinstance(k, ast.Constant) for k in t.keys):
        return {k.value: v for k, v in zip(t.keys, t.values)}
    if (isinstance(t, ast.Call) and isinstance(t.func, ast.Name) and t.func.id in constructors and not t.args
            and all(k.arg is not None for k in t.keywords)):
        return {k.arg: k.value for k in t.keywords}
    return None


def _written(post, constructors):
    """The values of the state variables in each post-state of the post, the names its comprehension binds and the texts
    choosing among the post-states; None when the post is no list of post-states whose state variables the text tells."""
    ds, gs = (post.elts, []) if isinstance(post, ast.List) else ([post.elt], post.generators) if isinstance(post, ast.ListComp) else ([], [])
    bound = {x for g in gs for x in _names(g.target)}
    values = [_values(d, constructors - bound) for d in ds]
    if not ds or None in values:
        return None
    return values, bound, [t for g in gs for t in [g.iter] + g.ifs]


def python_hints(e):
    """The hints of the edge e = {recv_vars, src_vars, dst_vars, dst_state, guard, send, post}. A variable the post copies is neither
    read for it nor written; a post of another form reads and writes every variable."""
    src, dst = e["src_vars"], e["dst_vars"]
    try:
        guard, send, post = (ast.parse(t, mode="eval").body if t else None for t in (e["guard"], e["send"], e["post"]))
    except SyntaxError:
        return every(src, dst)
    read = set().union(*(_names(t) for t in (guard, send) if t is not None))
    if post is None:  # the empty post keeps every variable of both states
        kept = [v for v in src if v in dst]
    else:
        parts = _written(post, {e["dst_state"], "poststate"} - set(src) - set(e["recv_vars"]))
        if parts is None or any(isinstance(n, ast.NamedExpr) for n in ast.walk(post)):
            return every(src, dst)
        ds, bound, chosen = parts
        kept = [v for v in src if v in dst and v not in bound and v not in e["recv_vars"]
                and all(isinstance(d.get(v), ast.Name) and d[v].id == v for d in ds)]
        read |= set().union(*(_names(t) for t in chosen + [t for d in ds for k, t in d.items() if k not in kept]))
    return ([v for v in src if v in read and v not in e["recv_vars"]], [v for v in every(src, dst)[1] if v not in kept])


def _recv(ev):
    """The channel field ev binds, and the send field it writes, each a text per representation or None."""
    ev = ev["original"] or {} if ev["type"] == "TAU" else ev
    return ev.get("free_ident"), ev.get("expr")


def csdfirhints(m, methods, warn=lambda edge, lang, names: None):
    """The IR m, the hints of the k-th representation of each edge those its declaration makes of what methods[k], the
    method HINTS of the glue of its language, answers; as they are where methods[k] is None.
    warn gets each edge, language and the declared writes that the answer lacks, which are ignored."""
    m = copy.deepcopy(m)
    for b in irs(m):
        for e in b["edges"]:
            src, dst = ([v["name"] for v in b["states"][e[k]]["vars"]] for k in ("src", "dst"))
            recv, send = _recv(e["pattern"])
            for k, method in enumerate(methods):
                if method is not None:
                    declared = e["declared_hints"]["reads"], e["declared_hints"]["writes"]
                    answer = method({"recv_vars": [recv[k]] if recv else [], "src_vars": src, "dst_vars": dst, "dst_state": e["dst"],
                                     "guard": e["guard"][k], "send": send[k] if send else "", "post": e["post"][k]})
                    ignored = [v for v in declared[1] or [] if v not in answer[1]]
                    if ignored:
                        warn(e, m["langs"][k], ignored)
                    r, w = override(declared, answer)
                    e["hints"][k] = {"reads": r, "writes": w}
    return m
