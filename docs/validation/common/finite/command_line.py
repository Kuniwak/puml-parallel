"""The tables (-X-tsv) and the lists of names (-X a,b) of the arguments of the commands (COMMAND_LINE_ja.md)."""
import re

from invariants import identifier

FIELD = re.compile(r'"((?:[^"]|"")*)"|([^"\t\r\n]*)')
END = re.compile(r"\t|\r?\n|\Z")


class ArgumentError(Exception):
    """The command line itself is wrong."""
    status = 2


class InputError(Exception):
    """What a file or the standard input holds is wrong."""
    status = 1


def _rows(text):
    rows, row, i = [], [], 0
    while i < len(text) or row:
        f = FIELD.match(text, i)
        e = END.match(text, f.end())
        if e is None:
            raise InputError("a quotation mark in a field that is not quoted as a whole")
        row.append(f[2] if f[1] is None else f[1].replace('""', '"'))
        i = e.end()
        if e[0] != "\t":
            rows.append(row)
            row = []
    return rows


def table(text, columns):
    """The values of the columns, a row for a row of the table."""
    rows = _rows(text)
    if not rows:
        raise InputError("a table without a header")
    header = rows[0]
    if len(set(header)) != len(header) or any(c not in header for c in columns):
        raise InputError("the header does not name each column once")
    if any(len(r) != len(header) for r in rows):
        raise InputError("a row has another number of fields than the header")
    return [[r[header.index(c)] for c in columns] for r in rows[1:]]


def names(by_hand, tsv):
    """The names of -X (by_hand) and of the column event of the table -X-tsv names, None for an argument not given."""
    listed = by_hand.split(",") if by_hand else []
    if not all(identifier(n) for n in listed):
        raise ArgumentError("a list by hand holds names only")
    return listed + [n for n, in table(tsv, ["event"])] if tsv is not None else listed
