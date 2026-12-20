"""The models of one emit request, [(IR JSON, the index of the representation)], as GLUE_ja.md#emit names them and
gives them one event type, and the name of the IR a command writes (IR_COMMANDS_ja.md)."""
from invariants import distinct, edges, events


def model_names(ms):
    """The names of the models of the IRs ms: the IR's, or else Model, numbered by the position among several."""
    return [m.get("name") or ("Model" if len(ms) == 1 else "Model" + str(i + 1)) for i, m in enumerate(ms)]


def type_at(ty, k):
    """The type ty in the representation k alone."""
    return {f: type_at(x, k) if isinstance(x, dict) else x[k] if f == "name" else x for f, x in ty.items()}


def plain_events(m):
    """The names of the events without a field of m, those a tau keeps as its original included."""
    return [v["name"] for e in edges(m) if "pattern" in e for v in events(e["pattern"]) if v["type"] == "EVENT"]


def channels(request):
    """(the name, the type of the field) of each channel of each model of the request."""
    return [(c, type_at(ch["field_type"], k)) for m, k in request for c, ch in m["channels"].items()]


def event_type(request):
    """The event type the models of the request share: its names, each with the type of its field, or None without one."""
    return {**{n: None for m, _ in request for n in plain_events(m)}, **dict(channels(request))}


def refusal(request, event_type_name):
    """The number of the error condition 6, 7 or 8 of emit that the request meets, or None. event_type_name is the name
    the glue gives the event type."""
    cs = channels(request)
    if not distinct(n.casefold() for n in model_names([m for m, _ in request]) + [event_type_name]):
        return 6
    if any(c == d and t != u for c, t in cs for d, u in cs):
        return 7
    if {c for c, _ in cs} & {n for m, _ in request for n in plain_events(m)}:
        return 8
    return None


def output_name(names):
    """The name of the IR a command makes of IRs of the names, None for an IR without one."""
    if len(names) == 1:
        return names[0]
    return None if None in names else "parallel_" + "_with_".join(names)
