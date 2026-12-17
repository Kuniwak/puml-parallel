"""The invariants of the IR JSON (INTERNAL_REPRESENTATION_ja.md#不変条件): violations gives the numbers of the
invariants that an IR JSON breaks."""
import json

# The field of the text of each event that has one.
EVENT_TEXTS = {"CHAN": "literal", "RECV": "free_ident", "SEND": "expr", "INST": "key_ident"}


def models(m):
    """The model m and the local models its promotes nest, outermost first."""
    yield m
    for p in m["promotes"].values():
        if p["model"] is not None:
            yield from models(p["model"])


def edges(m):
    return ([m["start_edge"]] if "start_edge" in m else []) + m.get("start_edges", []) + m["edges"] + m["end_edges"]


def events(e):
    """The event e and the events it holds."""
    yield e
    inner = e["original"] if e["type"] == "TAU" else e["event"] if e["type"] == "INST" else None
    if inner is not None:
        yield from events(inner)


def type_names(t):
    if t["type"] == "NAME":
        yield t["name"]
    else:
        yield from type_names(t["fst"])
        yield from type_names(t["snd"])


def label_reprs(m):
    """The Repr values of m that a diagram writes in a label: the texts of the events, guard, post and arg."""
    for e in edges(m):
        for v in events(e["event"]) if "event" in e else ():
            if v["type"] in EVENT_TEXTS:
                yield v[EVENT_TEXTS[v["type"]]]
        yield from (e[k] for k in ("guard", "post") if k in e)
    for p in m["promotes"].values():
        for c in p["constrains"]:
            yield from (c[k] for k in ("arg", "guard") if k in c)


def other_reprs(m):
    """The Repr values of m besides those of label_reprs: the types and the parameters."""
    for s in m["states"].values():
        yield from (v["type"] for v in s["vars"])
    for c in m["channels"].values():
        yield from type_names(c["param_type"])
    for p in m["promotes"].values():
        yield from (p["id_param"], p["id_type"], p["item_type"])
    for s in m["syncs"]:
        yield from (a["id_param"] for a in s["args"])


def distinct(xs):
    xs = list(xs)
    return len(xs) == len(set(xs))


def violations(j):
    """The numbers of the invariants that the IR JSON j breaks, in order."""
    ms = list(models(j))
    labels = [r for m in ms for r in label_reprs(m)]
    reprs = labels + [r for m in ms for r in other_reprs(m)]
    es = [e for m in ms for e in edges(m)]
    broken = {
        1: any(len(r) != len(j["langs"]) for r in reprs),
        2: any(s["parent"] is not None and s["parent"] not in m["states"] for m in ms for s in m["states"].values()),
        3: any(i not in m["states"]
               for m in ms
               for i in [e[k] for e in edges(m) for k in ("src", "dst") if k in e]
               + list(m["promotes"]) + [p["parent"] for p in m["promotes"].values()]),
        4: any(i in m["states"] and (m["states"][i]["name"], m["states"][i]["parent"], m["states"][i]["vars"]) != (p["dict"], p["parent"], [])
               for m in ms for i, p in m["promotes"].items()),
        5: not (distinct(json.dumps(e["name"], sort_keys=True) for e in es) and distinct(e["id"] for e in es)),
        6: any("\n" in s or "\r" in s for r in reprs for s in r),
        7: any(";" in s for r in labels for s in r),
    }
    return [n for n, b in broken.items() if b]
