"""The definitions every DEFS of the coin box (../typed_examples.py) shares, which each DEFS takes by the language's
module system (DEFS_ja.md): the serialize, the deserialize and the symmetry judge of its type names Coin, the type of
the field of coin, and Count, the type of the state variable n. Both are JSON numbers, and no two values are alike.

A state of the coin box is (state ID, n) and an event is ("coin", x), ("vend",) or the internal event "tau"."""


def to_json_Coin(v):
    return v


def from_json_Coin(j):
    return j


def to_json_Count(v):
    return v


def from_json_Count(j):
    return j


def is_symmetric_Coin(v, w):
    return v == w


def is_symmetric_Count(v, w):
    return v == w
