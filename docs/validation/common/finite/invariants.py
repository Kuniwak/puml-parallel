"""The invariants of the IR JSON (IR_ja.md#不変条件): violations gives the numbers of the
invariants that an IR JSON breaks."""
import json
import re

# The field of the text of each event that has one.
EVENT_TEXTS = {"CHAN": "literal", "RECV": "free_ident", "SEND": "expr"}


def irs(m):
    """The IR m and the local IRs its promotes nest, outermost first."""
    yield m
    for p in m["promotes"].values():
        if p["ir"] is not None:
            yield from irs(p["ir"])


def edges(m):
    return ([m["start_edge"]] if "start_edge" in m else []) + m.get("start_edges", []) + m["edges"] + m["end_edges"]


def events(e):
    """The event e and the events it holds."""
    yield e
    inner = e["original"] if e["type"] == "TAU" else None
    if inner is not None:
        yield from events(inner)


def type_names(t):
    if t["type"] == "NAME":
        yield t["name"]
    else:
        for k in ("fst", "snd") if t["type"] == "TUPLE" else ("key", "value"):
            yield from type_names(t[k])


def label_reprs(m):
    """The Repr values of m that a diagram writes in a label: the texts of the events, guard, post and arg."""
    for e in edges(m):
        for v in events(e["pattern"]) if "pattern" in e else ():
            if v["type"] in EVENT_TEXTS:
                yield v[EVENT_TEXTS[v["type"]]]
        yield from (e[k] for k in ("guard", "post") if k in e)
    for p in m["promotes"].values():
        for c in p["constrains"]:
            yield from (c[k] for k in ("arg", "guard") if k in c)


def other_reprs(m):
    """The Repr values of m besides those of label_reprs: the types and the parameters."""
    for s in m["states"].values():
        yield from (n for v in s["vars"] for n in type_names(v["type"]))
    for c in m["channels"].values():
        yield from type_names(c["field_type"])
    for p in m["promotes"].values():
        yield p["id_param"]
        yield from (n for k in ("id_type", "item_type") for n in type_names(p[k]))


def plain(m):
    """The names of the events without a field of the edges of m, those of the original events included."""
    return {v["name"] for e in edges(m) if "pattern" in e for v in events(e["pattern"]) if v["type"] == "EVENT"}


def fielded(m):
    """The channels the events of the edges of m communicate on, those of the original events included."""
    return {v["name"] for e in edges(m) if "pattern" in e for v in events(e["pattern"]) if v["type"] in EVENT_TEXTS}


def event_names(m):
    """The names of the events, the channels and the dictionaries of m."""
    return ({v["name"] for e in edges(m) if "pattern" in e for v in events(e["pattern"]) if "name" in v}
            | set(m["channels"]) | {p["dict"] for p in m["promotes"].values()}
            | {c["name"] for p in m["promotes"].values() for c in p["constrains"] if "name" in c}
            | {x for y in m["syncs"] for x in [y["channel"]] + y["dicts"]})


def other_names(m):
    """The state IDs and the names of the state variables of m."""
    return set(m["states"]) | {v["name"] for s in m["states"].values() for v in s["vars"]}


# The names no event, channel or dictionary has: tau is the internal event, and tick is what a reader takes for ✓.
RESERVED_NAMES = ("tau", "tick")


def identifier(x):
    """Whether x derives from SYNTAX_ja.md's name."""
    return re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", x) is not None


def ended(m):
    """Whether a state that an end edge of the model m leaves has another edge or holds a <<promote>> state."""
    ends = [e["src"] for e in m["end_edges"]]
    return not distinct(ends) or bool(set(ends) & ({e["src"] for e in m["edges"]} | {p["parent"] for p in m["promotes"].values()}))


def dictionary_variables(m, p):
    """The state variables with the name of the dictionary of the promote p, in the state of the model m that holds p."""
    return [v for v in m["states"].get(p["parent"], {"vars": []})["vars"] if v["name"] == p["dict"]]


def dictionary_type(t, p):
    """Whether t is the type of the dictionary of the promote p: dict id_type (tuple T item_type), T any type:
    the name of the type of the local state IDs differs from representation to representation."""
    return (t["type"] == "DICT" and t["key"] == p["id_type"]
            and t["value"]["type"] == "TUPLE" and t["value"]["snd"] == p["item_type"])


def distinct(xs):
    xs = list(xs)
    return len(xs) == len(set(xs))


def violations(j):
    """The numbers of the invariants that the IR JSON j breaks, in order."""
    ms = list(irs(j))
    reprs = [r for m in ms for r in list(label_reprs(m)) + list(other_reprs(m))]
    es = [e for m in ms for e in edges(m)]
    broken = {
        1: not j["langs"] or any(len(r) != len(j["langs"]) for r in reprs),
        2: any(s["parent"] is not None and i not in m["promotes"] for m in ms for i, s in m["states"].items()),
        3: any(i not in m["states"] for m in ms for i in m["promotes"])
        or any(i not in m["states"] or i in m["promotes"]
               for m in ms
               for i in [e[k] for e in edges(m) for k in ("src", "dst") if k in e]
               + [p["parent"] for p in m["promotes"].values()]),
        4: any(i in m["states"] and (m["states"][i]["name"], m["states"][i]["parent"], m["states"][i]["vars"]) != (p["dict"], p["parent"], [])
               for m in ms for i, p in m["promotes"].items()),
        5: not (distinct(json.dumps(e["name"], sort_keys=True) for e in es) and distinct(e["id"] for e in es)),
        6: any(not identifier(x) or x in RESERVED_NAMES for m in ms for x in event_names(m))
        or any(not identifier(x) for m in ms for x in other_names(m)) or not identifier(j.get("name", "Model")),
        7: any(i != c["name"] for m in ms for i, c in m["channels"].items())
        or any(fielded(m) - set(m["channels"]) or plain(m) & set(m["channels"]) for m in ms),
        8: any(not distinct(v["name"] for v in s["vars"]) for m in ms for s in m["states"].values()),
        9: any(not dictionary_variables(m, p) or any(not dictionary_type(v["type"], p) for v in dictionary_variables(m, p))
               for m in ms for p in m["promotes"].values())
        or any(not distinct((p["parent"], p["dict"]) for p in m["promotes"].values()) for m in ms),
        10: ended(j),
    }
    return [n for n, b in broken.items() if b]
