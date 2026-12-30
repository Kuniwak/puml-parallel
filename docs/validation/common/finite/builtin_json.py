"""The JSON of the values of the builtin types (BUILTIN_ja.md#組み込み型の-json), which the serialize and the
deserialize that emit generates give, and the RFC 8785 canonical JSON text that orders the pairs of a dict. A type is
"int", "str", "bool", "null", "post", ("tuple", a, b) or ("dict", k, v); a tuple is a Python tuple and a dict a Python
dict."""
import json


def utf16(s):
    """The string s as its UTF-16 code units, in whose order RFC 8785 puts the members of an object."""
    return s.encode("utf-16-be")


def canonical(j):
    """The RFC 8785 canonical JSON text of the JSON value j, whose numbers are integers."""
    if isinstance(j, dict):
        return "{" + ",".join(canonical(k) + ":" + canonical(v) for k, v in sorted(j.items(), key=lambda m: utf16(m[0]))) + "}"
    if isinstance(j, list):
        return "[" + ",".join(canonical(x) for x in j) + "]"
    if j is None or isinstance(j, (bool, int, str)):
        return json.dumps(j, ensure_ascii=False)
    raise ValueError("no JSON value of the validation: %r" % (j,))


def ordered(pairs):
    """The pairs of the JSON of the keys and the values of a dict, in the ascending order of the canonical JSON of the
    keys compared as code points."""
    return sorted(pairs, key=lambda p: canonical(p[0]))


def repeated(pairs):
    """Whether two of the pairs of the JSON of a dict have keys of one canonical JSON."""
    keys = [canonical(p[0]) for p in pairs]
    return len(set(keys)) != len(keys)


def to_json(v, t):
    """The JSON value of the value v of the type t; ValueError for a post, which has no JSON."""
    if t == "post":
        raise ValueError("a post has no JSON")
    if isinstance(t, tuple) and t[0] == "tuple":
        return [to_json(v[0], t[1]), to_json(v[1], t[2])]
    if isinstance(t, tuple) and t[0] == "dict":
        return ordered([[to_json(k, t[1]), to_json(x, t[2])] for k, x in v.items()])
    return v


def from_json(j, t):
    """The value of the type t whose JSON value is j; ValueError when j is the JSON of no value of t."""
    if isinstance(t, tuple) and t[0] == "tuple":
        return (from_json(j[0], t[1]), from_json(j[1], t[2]))
    if isinstance(t, tuple) and t[0] == "dict":
        if repeated(j):
            raise ValueError("no JSON of a dict: two pairs of one key")
        return {from_json(k, t[1]): from_json(x, t[2]) for k, x in j}
    return j
