"""The tables (-X-tsv) and the lists of names (-X a,b) of the arguments of the commands (COMMAND_LINE_ja.md). Both are
read by the rules of RFC 4180, and differ in the separator."""
import re

from invariants import identifier


class ArgumentError(Exception):
    """The command line itself is wrong."""
    status = 2


class InputError(Exception):
    """What a file or the standard input holds is wrong."""
    status = 1


def _rows(text, separator, error):
    """The rows of the fields, an error of the class error for a text that is not of RFC 4180's form."""
    field = re.compile(r'"((?:[^"]|"")*)"|([^"\r\n%s]*)' % separator)
    end = re.compile(r"%s|\r?\n|\Z" % separator)
    rows, row, i = [], [], 0
    while i < len(text) or row:
        f = field.match(text, i)
        e = end.match(text, f.end())
        if e is None:
            raise error("a quotation mark in a field that is not quoted as a whole")
        row.append(f[2] if f[1] is None else f[1].replace('""', '"'))
        i = e.end()
        if e[0] != separator:
            rows.append(row)
            row = []
    return rows


def table(text, columns):
    """The values of the columns, a row for a row of the table."""
    rows = _rows(text, "\t", InputError)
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
    rows = _rows(by_hand or "", ",", ArgumentError)
    if len(rows) > 1:
        raise ArgumentError("a list by hand is one line")
    listed = rows[0] if rows else []
    if not all(identifier(n) for n in listed):
        raise ArgumentError("a list by hand holds names only")
    return listed + [n for n, in table(tsv, ["event"])] if tsv is not None else listed
