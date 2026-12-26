"""The tables (-X-tsv), and the lists by hand (-X a,b) of names and of pairs, of the arguments of the commands
(COMMAND_LINE_ja.md), all read by the rules of RFC 4180, and the words of a command."""
import os
import re

from invariants import identifier


class ArgumentError(Exception):
    """The command line itself is wrong."""
    status = 3


class InputError(Exception):
    """What a file or the standard input holds is wrong."""
    status = 4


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


def pairs(by_hand, tsv, columns):
    """The pairs of -X (by_hand), a line each, and of the two columns of the table -X-tsv."""
    rows = _rows(by_hand or "", ",", ArgumentError)
    if any(len(r) != 2 for r in rows):
        raise ArgumentError("a line by hand is a pair")
    return rows + (table(tsv, columns) if tsv is not None else [])


# The grammar of a command (COMMAND_LINE_ja.md).
NAME = "[A-Za-z_][A-Za-z0-9_]*"
VARIABLE = r"\$(?:(%s)|\{(%s)\})" % (NAME, NAME)
PLAIN = "[\x21\x25\x2B-\x3A\x3D\x40-\x5A\\x5D-\x5F\x61-\x7B\x7D\x80-\U0010FFFF]"
SINGLE = "'[\x01-\x26\x28-\U0010FFFF]*'"
DOUBLE = '"(?:[\x01-\x21\x23\x25-\x5B\\x5D-\x5F\x61-\U0010FFFF]|' + VARIABLE + ')*"'
WORD = "(?:%s|%s|%s)+" % (PLAIN, SINGLE, DOUBLE)


def words(command, environment=os.environ):
    """The words of the value command of an argument that takes a command."""
    if not re.fullmatch(" *%s(?: +%s)* *" % (WORD, WORD), command):
        raise ArgumentError("not words separated by spaces")

    def variable(m):
        name = m[1] or m[2]
        if name not in environment:
            raise ArgumentError("no environment variable " + name)
        return environment[name]

    def value(part):
        if part[0] == "'":
            return part[1:-1]
        return re.sub(VARIABLE, variable, part[1:-1]) if part[0] == '"' else part

    return ["".join(value(p[0]) for p in re.finditer("%s|%s|%s" % (PLAIN, SINGLE, DOUBLE), w[0])) for w in re.finditer(WORD, command)]
