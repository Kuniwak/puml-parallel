"""csdfcspmparse of CSPM_ja.md: the lexer and the parser of the fragment, which give the syntax tree as csdfcspmparse writes it
(Script, Decl, Expr). The parser binds the operators by the table of CSPM_ja.md#文法, tightest first; an operator of
no associativity may not follow one of its own level without parentheses."""
import re


class CspmError(Exception):
    """An error of csdfcspmir: condition is the number of its condition in CSPM_ja.md#出力-1 (1 is a syntax error)."""

    def __init__(self, condition, message):
        super().__init__("condition %d: %s" % (condition, message))
        self.condition = condition


KEYWORDS = {"if", "then", "else", "not", "and", "or", "true", "false"}
# The symbols, longest first so that the lexer takes the longest one at each position.
SYMBOLS = sorted(["[T=", "[F=", "[FD=", "[[", "]]", "<-", "[|", "|]", "{|", "|}", "[]", "|~|", "|||", "||", "->",
                  "==", "!=", "<=", ">=", "<", ">", "+", "-", "*", "/", "%", "&", ";", "\\", "(", ")", "{", "}",
                  "[", "]", ",", "=", "..", ":", "!", "?", "$"], key=len, reverse=True)
FIELDS = {"!": "SEND", "?": "RECEIVE", "$": "NONDET_RECEIVE"}
TOKEN = re.compile(r"(?P<space>\s+)|(?P<line>--[^\n]*)|(?P<block>\{-.*?-\})|(?P<name>[A-Za-z][A-Za-z0-9_]*'*)"
                   r"|(?P<number>[0-9]+)|(?P<symbol>" + "|".join(re.escape(s) for s in SYMBOLS) + ")", re.S)


def tokens(text):
    """The tokens of text: (kind, text, line, col), kind being name, number, keyword or the symbol itself."""
    out, i, line, start = [], 0, 1, 0
    while i < len(text):
        m = TOKEN.match(text, i)
        if not m:
            raise CspmError(1, "no token at line %d col %d" % (line, i - start + 1))
        kind, s = m.lastgroup, m.group()
        if kind == "name" and s in KEYWORDS:
            kind = "keyword"
        if kind in ("name", "number", "keyword"):
            out.append((kind if kind != "keyword" else s, s, line, i - start + 1))
        elif kind == "symbol":
            out.append((s, s, line, i - start + 1))
        for j, ch in enumerate(s):
            if ch == "\n":
                line, start = line + 1, i + j + 1
        i = m.end()
    out.append(("end", "", line, i - start + 1))
    return out


# The binary operators by level, loosest first: (level, associativity, {symbol: type}).
BINARY = [
    (1, "left", {"\\": "HIDE"}),
    (2, "left", {"|||": "INTERLEAVE"}),
    (3, "none", {}),  # the parallels, parsed by _parallel
    (4, "left", {"|~|": "INTERNAL_CHOICE"}),
    (5, "left", {"[]": "EXTERNAL_CHOICE"}),
    (6, "left", {";": "SEQUENTIAL"}),
    (7, "right", {}),  # & and ->, parsed by _guarded
    (8, "left", {"or": "OR"}),
    (9, "left", {"and": "AND"}),
    (10, "prefix", {}),  # not
    (11, "none", {"<": "LT", "<=": "LE", ">": "GT", ">=": "GE", "==": "EQ", "!=": "NE"}),
    (12, "left", {"+": "ADD", "-": "SUB"}),
    (13, "left", {"*": "MUL", "/": "DIV", "%": "MOD"}),
]


class Parser:
    def __init__(self, text):
        self.ts, self.i = tokens(text), 0

    def peek(self, k=0):
        return self.ts[self.i + k]

    def take(self, kind=None):
        t = self.ts[self.i]
        if kind is not None and t[0] != kind:
            raise CspmError(1, "expected %s at line %d col %d, found %r" % (kind, t[2], t[3], t[1]))
        self.i += 1
        return t

    def at(self, *kinds):
        return self.peek()[0] in kinds

    def ident(self):
        t = self.take("name")
        return {"line": t[2], "col": t[3], "name": t[1]}

    def script(self):
        decls = []
        while not self.at("end"):
            decls.append(self.decl())
        return {"decls": decls}

    def decl(self):
        t = self.peek()
        pos = {"line": t[2], "col": t[3]}
        if t[1] == "channel":
            self.take()
            names = [self.ident()]
            while self.at(","):
                self.take()
                names.append(self.ident())
            if not self.at(":"):
                return dict(pos, type="CHANNEL", names=names, range=None)
            self.take()
            self.take("{")
            low = self.expr()
            self.take("..")
            high = self.expr()
            self.take("}")
            return dict(pos, type="CHANNEL", names=names, range={"low": low, "high": high})
        if t[1] == "assert":
            self.take()
            spec = self.expr()
            model = self.take()
            if model[0] not in ("[T=", "[F=", "[FD="):
                raise CspmError(1, "expected a refinement at line %d" % model[2])
            return dict(pos, type="ASSERT", spec=spec, model=model[0][1:-1], impl=self.expr())
        name, params = self.ident(), []
        if self.at("("):
            self.take()
            params.append(self.ident())
            while self.at(","):
                self.take()
                params.append(self.ident())
            self.take(")")
        self.take("=")
        return dict(pos, type="DEFINITION", name=name, params=params, body=self.expr())

    def expr(self, level=1):
        if level > 13:
            return self.unary()
        if self.at("if"):
            return self.conditional()
        if level == 3:
            return self._parallel()
        if level == 7:
            return self._guarded()
        _, assoc, ops = BINARY[level - 1]
        if assoc == "prefix":
            if self.at("not"):
                t = self.take()
                return {"line": t[2], "col": t[3], "type": "NOT", "expr": self.expr(level)}
            return self.expr(level + 1)
        left = self.expr(level + 1)
        while self.peek()[0] in ops:
            op = self.take()[0]
            right = self.expr(level + 1)
            left = {"line": left["line"], "col": left["col"], "type": ops[op], "left": left, "right": right}
            if op == "\\":
                left = {"line": left["line"], "col": left["col"], "type": "HIDE", "proc": left["left"],
                        "set": left["right"]}
            if assoc == "none":
                if self.peek()[0] in ops:
                    raise CspmError(1, "%s does not associate (line %d)" % (op, self.peek()[2]))
                break
        return left

    def conditional(self):
        t = self.take("if")
        cond = self.expr()
        self.take("then")
        then = self.expr()
        self.take("else")
        return {"line": t[2], "col": t[3], "type": "IF", "cond": cond, "then": then, "else": self.expr()}

    def _parallel(self):
        left = self.expr(4)
        for n in range(2):
            if self.at("[|"):
                self.take()
                sync = self.expr()
                self.take("|]")
                node = {"type": "GEN_PARALLEL", "left": left, "sync": sync}
            elif self.at("["):
                self.take()
                a = self.expr()
                self.take("||")
                b = self.expr()
                self.take("]")
                node = {"type": "ALPHA_PARALLEL", "left": left, "alpha_left": a, "alpha_right": b}
            else:
                return left
            if n == 1:
                raise CspmError(1, "a parallel does not associate (line %d)" % self.peek()[2])
            node.update(line=left["line"], col=left["col"], right=self.expr(4))
            left = node
        return left

    def _guarded(self):
        if self.at("if"):
            return self.conditional()
        left = self.expr(8)
        if self.at("->"):
            if left["type"] not in ("NAME", "EVENT"):
                raise CspmError(1, "the event of a prefix is a name (line %d)" % left["line"])
            self.take()
            event, field = ((left["name"], left["field"]) if left["type"] == "EVENT" else
                            ({"line": left["line"], "col": left["col"], "name": left["name"]}, None))
            return {"line": left["line"], "col": left["col"], "type": "PREFIX", "event": event, "field": field,
                    "proc": self.expr(7)}
        if self.at("&"):
            self.take()
            return {"line": left["line"], "col": left["col"], "type": "GUARD", "cond": left, "proc": self.expr(7)}
        return left

    def unary(self):
        if self.at("-"):
            t = self.take()
            return {"line": t[2], "col": t[3], "type": "NEG", "expr": self.unary()}
        if self.at("if"):
            return self.conditional()
        e = self.atom()
        while self.at("[["):
            self.take()
            pairs = [self.pair()]
            while self.at(","):
                self.take()
                pairs.append(self.pair())
            self.take("]]")
            e = {"line": e["line"], "col": e["col"], "type": "RENAME", "proc": e, "pairs": pairs}
        return e

    def pair(self):
        a = self.ident()
        self.take("<-")
        return {"from": a, "to": self.ident()}

    def atom(self, fields=True):
        t = self.peek()
        pos = {"line": t[2], "col": t[3]}
        if t[0] == "number":
            self.take()
            return dict(pos, type="INT", value=int(t[1]))
        if t[0] in ("true", "false"):
            self.take()
            return dict(pos, type="BOOL", value=t[0] == "true")
        if t[0] == "(":
            self.take()
            e = self.expr()
            self.take(")")
            return dict(pos, type="PAREN", expr=e)
        if t[0] in ("{", "{|") and fields:
            self.take()
            close = "}" if t[0] == "{" else "|}"
            events = []
            if not self.at(close):
                events.append(self.ident())
                while self.at(","):
                    self.take()
                    events.append(self.ident())
            elif close == "|}":
                raise CspmError(1, "an empty closure (line %d)" % t[2])
            self.take(close)
            return dict(pos, type="SET", closure=close == "|}", events=events)
        if t[0] == "name":
            self.take()
            if t[1] in ("STOP", "SKIP"):
                return dict(pos, type=t[1])
            if self.at("("):
                self.take()
                args = [self.expr()]
                while self.at(","):
                    self.take()
                    args.append(self.expr())
                self.take(")")
                return dict(pos, type="APPLY", name=dict(pos, name=t[1]), args=args)
            if fields and self.peek()[0] in FIELDS:
                f = self.take()[0]
                field = ({"type": "SEND", "expr": self.atom(False)} if f == "!" else
                         {"type": FIELDS[f], "name": self.ident()})
                return dict(pos, type="EVENT", name=dict(pos, name=t[1]), field=field)
            return dict(pos, type="NAME", name=t[1])
        raise CspmError(1, "unexpected %r at line %d col %d" % (t[1], t[2], t[3]))


def parse(text):
    """The Script of the CSPm text, or CspmError(1) when it is no script of the fragment: an event with a field is
    the event of a prefix and nothing else."""
    s = Parser(text).script()
    stray = next(stray_events(s), None)
    if stray is not None:
        raise CspmError(1, "an event with a field that is no prefix's (line %d col %d)" % (stray["line"], stray["col"]))
    return s


def stray_events(x):
    """The EVENT nodes in x: the parser leaves one only where no prefix takes it."""
    if isinstance(x, list):
        for y in x:
            yield from stray_events(y)
    elif isinstance(x, dict):
        if x.get("type") == "EVENT":
            yield x
        for v in x.values():
            yield from stray_events(v)


def parse_process(text):
    """The expression of -process: a name, or a name applied to arguments."""
    p = Parser(text)
    e = p.unary()
    p.take("end")
    if e["type"] not in ("NAME", "APPLY"):
        raise CspmError(2, "-process is no name and no application: %s" % text)
    return e
