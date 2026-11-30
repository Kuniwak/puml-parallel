The Go glue
===========

The Go glue reads an atom as a Go expression. The atoms of a diagram, the
definitions they share and the checks module are compiled, with the walk of
csdf/bmc/explore, into one executable: an atom is a Go function the walk
calls, with no process beside it and no request on a pipe.

It answers the same questions as any glue of the evaluator protocol
(csdfbmc/protocol.py): a guard atom says whether it holds of its arguments,
a post atom gives the values after the step it allows, and the checks
module gives `TYPES`, `GHOSTS`, `INVARIANTS`, `ENVIRONMENT` and
`SYMMETRIC`. csdfbmc.python_glue is the reference implementation of those
answers; an atom written in either glue means the same.

The language is named `go`.


Values
------

Every value an atom reads or gives is a `*value.Value` of csdf/bmc/value,
the checker's own value, and every operation on it is a function of the
package csdf/bmc/spec. A value is null, a truth value, an integer of any
size, a float, a string, a tuple, a set, a map, or an instance of a family.

Values keep their kinds, as the language's literals do
(docs/CLAUSE_DESIGN.md, Literals): `1`, `true` and `1.0` are three values,
three keys of a map and three elements of a set. A Go `int`, `bool` and
`float64` would lose that, a Go map could not be keyed by a tuple or a set,
and a Go zero value could not be told from a key that is not there. With
`*value.Value`, a value an atom computes is the value the walk keeps, with
no conversion between them.

A Go `bool` is what a guard, a predicate of `spec.Any` and the like, and a
comparison give; a Go `int` is what `spec.Len` and `spec.Count` give, and
what indexes a `spec.Slice`. Everything else is a `*value.Value`.

An instance of a family reaches an atom as the rec (`value.Rec`) of the
fields its family observes at its local state (docs/PROMOTION.md,
Observations); it is read as the map of its fields by every function that
reads a map, and `at(r, VIEW, ...)` reads where it is.


Atoms
-----

An atom is one Go expression. A hole is written in the diagram as in any
glue (`$x`, `$x'`, `${m[k].f}`); the Go glue reads the hole of argument N
as the Go identifier `_N`, a parameter of the function the atom is
compiled to. An atom's own text may not use the names `_N`.

The expression is read with these names in scope, and no other:

- every exported name of csdf/bmc/spec, unqualified (`Field`, `In`,
  `Any`, ...);
- `value`, the package csdf/bmc/value;
- every exported name of the definitions, unqualified;
- `at`, the function `func(r *value.Value, views ...string) bool` that
  says whether the instance r is at one of views of its family (`Views.At`
  of csdf/bmc/spec, over the places of the diagram's local states).

A name of the definitions that is also a name of csdf/bmc/spec is a
compile error, reported as such.

### Guard atoms

A guard atom is a Go expression of type `bool`. The atom

```
In($k, $pool) && Ge(Field(Index($pool, $k), "count"), $n)
```

of the arguments `pool`, `k` and `n` is compiled to

```go
func(at func(*value.Value, ...string) bool, _0, _1, _2 *value.Value) bool {
	return In(_1, _0) && Ge(Field(Index(_0, _1), "count"), _2)
}
```

### Post atoms

A post atom has one of the shapes of csdfbmc.python_glue, written as a
call:

| Python glue | Go glue | allows |
| --- | --- | --- |
| `$x' == e` | `Eq($x', e)` | the one value e |
| `$x' in e` | `In($x', e)` | each element of the collection e (`Iter`) |
| `($x', $y') == e` | `Eq(Tup($x', $y'), e)` | the values of the tuple e |
| `($x', $y') in e` | `In(Tup($x', $y'), e)` | the values of each tuple of e |

The left names every value after the step of the atom, once each, and no
value before it; e reads none of them. Any other shape is not a post atom
of the glue. e is compiled to a function of the values before the step:

```go
func(at func(*value.Value, ...string) bool, _1 *value.Value) *value.Value {
	return Add(_1, Int(1)) // Eq($n', $n + 1)
}
```

whose result is the one value (`Eq`) or the collection of values (`In`)
the atom allows, a tuple of the values after the step in the order the
left names them, reordered by the compiler into the order of the
arguments.

### Errors

A function of csdf/bmc/spec that cannot give a value panics with a
`*spec.Error` of one of three kinds, as Python raises:

| kind | Python | raised by |
| --- | --- | --- |
| `Missing` | `KeyError` | `Index` or `Field` of a key a map, or an instance, does not have |
| `TypeError` | `TypeError` | an operation on a value of a kind it does not read: `Add` of an int and a string, `Cmp` of two sets, `Index` of an int |
| `ValueError` | `ValueError`, `ZeroDivisionError`, `IndexError` | a division by zero, an index out of a tuple, `Min` of nothing, `at` of a view the instance has not |

The compiled function of an atom recovers it (`spec.Catch`) and gives it
back as an error, as csdfbmc.python_glue answers what an atom raised: the
check stops with the error, naming the atom. `Missing` is told apart from
null: a key whose value is null is there (`Lookup` gives it and true).
`Lookup`, `Get` and `In` read a key that may not be there without raising.
Any other panic, from Go itself (a nil map, an index out of a Go slice), is
an error of the glue and stops the check alike.

An atom must be pure and deterministic, as in any glue: the checker may
answer an atom again from what it answered before for the same values. It
may not keep state between calls, read the clock or the outside world.


Definitions
-----------

The definitions are the functions and constants every atom may use, as the
modules given to csdfbmc.python_glue are. They are Go source files of one
package, `defs`, that may import the standard library, csdf/bmc/spec and
csdf/bmc/value, and nothing else:

```go
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v9/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

// Pending is the sum of the sizes of the open jobs of k.
func Pending(jobs, k *value.Value) *value.Value {
	return Sum(Each(Where(Values(jobs), func(j *value.Value) bool {
		return Eq(Field(j, "key"), k) && Eq(Field(j, "status"), Str("open"))
	}), func(j *value.Value) *value.Value { return Field(j, "size") }))
}
```

A definition may loop, branch and assign to its own variables; what it may
not do is what an atom may not: keep state between calls (a package-level
variable written after it is set), or read the clock or the outside world.


The checks module
-----------------

The checks module is Go source files of one package, `checks`, with the
imports of the definitions and the definitions themselves. It defines

```go
func Module() spec.Module
```

which gives the tables of a checks module of csdfbmc.checks as one value,
built anew at each call. `spec.Module` has a field per table:

```go
type Module struct {
	Types       map[string]Domain
	Ghosts      []Ghost
	Invariants  []Invariant
	Environment map[string]Given
	Symmetric   []string
}
```

### TYPES

A `Domain` is the values of a type, built as csdfbmc.values builds them:

| Python | Go |
| --- | --- |
| `("a", "b")` | `Listed(Str("a"), Str("b"))` |
| `sample(values, beyond)` | `Sample(Listed(...), Listed(...))` |
| `record(x=XS, y=YS)` | `Record(Fields{"x": xs, "y": ys})` |
| `on_demand_record(x=XS, y=YS)` | `OnDemandRecord(Fields{"x": xs, "y": ys})` |
| `partial_map(KS, VS, n)` | `PartialMap(ks, vs, n)`, n `-1` for every size |

with the rules of csdfbmc.values: a sample has at least one value beyond
it, none of them among its values; an on_demand_record is never listed,
and `Record` or `PartialMap` of one is refused; a type built of a sample
is built again of the values beyond it for the wider domain. The domain
crosses to the walk as `glue.Domain`.

### GHOSTS and INVARIANTS

A Go function does not name its parameters to the caller, so what an
update or an invariant reads is listed beside it, and it reads them from
the binding, a `glue.Binding`:

```go
Ghosts: []Ghost{{
	Name:    "served",
	Initial: Int(0),
	Updates: map[string]Update{
		"serve": {Reads: []string{"served"}, Fn: func(b glue.Binding) *value.Value {
			return Add(b["served"], Int(1))
		}},
	},
}},
Invariants: []Invariant{{
	Name:  "bounded",
	Reads: []string{"served", "limit"},
	Holds: func(b glue.Binding) bool { return Le(b["served"], b["limit"]) },
}},
```

`Reads` is the READS of the protocol's `checks` answer, sorted when it is
read; nil reads every name, as a Python function taking any keyword does.
Ghosts and invariants are in the order of the slices.

### ENVIRONMENT

A `Given` gives a function of the environment (csdfbmc.environment) as
one of

| Python | Go |
| --- | --- |
| `True`, `False` | `Truth(true)`, `Truth(false)` |
| `lambda a, b: ...`, an atom | `Decide(func(args ...*value.Value) bool { ... })` |
| `lambda a, b: ...`, a term | `Apply(func(args ...*value.Value) *value.Value { ... })` |
| `None` | `Leave()`, given by `--env` |

keyed, as in Python, by the function's name (`clause.FunctionOf`: the
atom's text with each hole written `$_N`).

### SYMMETRIC

`Symmetric` lists the types whose values symmetry reduction may rename.
The Go glue tells whether an atom tells two IDs of such a type apart by
the check csdfbmc.python_glue makes, read over the Go syntax tree: a
string literal naming one ID, outside a literal listing every ID of its
group, an argument ranging over IDs compared by `Lt`, `Le`, `Gt`, `Ge` or
`Cmp`, and `Sorted`, `Min` or `Max` over such an argument or a map keyed
by IDs. The check is syntactic and does not follow a value into a
definition.


Compilation
-----------

The compiler reads:

- the atoms of the diagram whose language is `go`, each a
  `clause.AtomWire` with its role, guard or post;
- the places of the diagram's local states (`spec.Place`), which `at`
  reads;
- the directory of the definitions and the directory of the checks module.

It writes a Go module of its own:

```
<cache>/<key>/
  go.mod          module csdfgo; requires github.com/Kuniwak/puml-parallel/v9
  defs/*.go       the definitions, as given
  checks/*.go     the checks module, as given
  atoms/atoms.go  one function per atom, and the tables of them
  main.go         the side of the walk, and the entry of the CLI
```

`atoms/atoms.go` holds, per atom, its function as above, preceded by a
`//line` directive naming the diagram's file and the line of the clause,
so that a compile error in an atom is reported where the atom is written.
The tables map an atom's key, `clause.FunctionOf` of it with its role, to
its function:

```go
var Guards = map[string]func(at func(*value.Value, ...string) bool, args []*value.Value) (bool, error){...}
var Posts  = map[string]func(at func(*value.Value, ...string) bool, before []*value.Value) ([][]*value.Value, error){...}
```

each entry adapting the atom's function to a slice of arguments, catching
what it raised (`spec.Catch`) and, for a post, listing the values it
allows in the order of the primed arguments.

`main.go` builds the `Side` of csdf/bmc/explore from the tables and
`checks.Module()`:

| `Side` | answered by |
| --- | --- |
| `Guard(atom, values)` | `Guards[key(atom)]` of each list of values |
| `Post(atom, values)` | `Posts[key(atom)]` of each list of values |
| `Decide(fn, values)` | `Environment[fn]`: its truth, its `Decide` of the values, or nil for `Leave` |
| `Apply(fn, values)` | `Environment[fn].Apply` of the values |
| `Ghosts(event, envs)` | each ghost's update of the event, or its value in the binding when it has none |
| `Invariants(envs)` | the names of the invariants whose reads a binding binds and that do not hold of it |

and `glue.Checks` from the module, as the protocol's `checks` answer
would give it. An atom with no entry in its table is an error: the
executable was compiled from other atoms. `explore.Cached` keeps what the
side answered, as for any side.

The go.mod requires the module of csdf/bmc at the version of the running
checker; a checker built from a working tree replaces it by that tree.
`go build` writes the executable `<cache>/<key>/csdfbmc-go`.

The key is the SHA-256 of, in order and each with its length:

- the module version of the checker, and `go version`'s Go version, GOOS
  and GOARCH;
- each atom's role and key, sorted;
- the places of the local states, sorted by state;
- each file of the definitions and of the checks module, by its path
  relative to its directory, sorted, with its content.

An executable already at `<cache>/<key>/` is used as it is; otherwise the
module is written to a temporary directory beside it, built, and renamed
into place, so that a build stopped half-way leaves nothing that looks
built. The cache directory is `csdfbmc-go` under `os.UserCacheDir`, unless
the CLI is given another.

### The executable

The executable is csdfbmc's CLI with its side compiled in: it takes the
arguments csdfbmc takes and walks with the compiled side instead of
starting a glue. csdfbmc, given the Go glue, compiles (or finds) the
executable and runs it with its own arguments, its standard streams and
its exit status passed through; the executable, which has its side,
compiles nothing.


Python and Go
-------------

Every form below is written as csdfbmc.python_glue reads it, and as the
Go glue reads it. `m`, `r`, `s`, `t` and `k` stand for values.

### Reading values

| Python | Go |
| --- | --- |
| `r["f"]`, `r.f` | `Field(r, "f")` |
| `m[k]`, a map or an instance | `Index(m, k)`, `Missing` when m has not k |
| `t[0]`, `t[-1]` | `Index(t, Int(0))`, `Index(t, Int(-1))` |
| `m[(a, b)]` | `Index(m, Tup(a, b))` |
| `m.get(k)` | `Get(m, k, None)` |
| `m.get(k, d)` | `Get(m, k, d)` |
| `m[k] if k in m else ...`, told from null | `v, ok := Lookup(m, k)`, in a definition |
| `m.keys()`, `list(m)` | `Keys(m)` |
| `m.values()` | `Values(m)` |
| `m.items()` | `Items(m)`, a tuple of pairs `(k, v)` |
| `at(r, VIEW)`, `at(r, A, B)` | `at(r, "VIEW")`, `at(r, "A", "B")` |

### Literals and constructors

| Python | Go |
| --- | --- |
| `None`, `True`, `False` | `None`, `True`, `False` |
| `3`, `1.5`, `"s"` | `Int(3)`, `Float(1.5)`, `Str("s")` |
| `(a, b)` | `Tup(a, b)` |
| `{"k": v, "j": w}` | `Dict(Str("k"), v, Str("j"), w)` |
| `frozenset({a, b})`, `{a, b}` | `SetOf(a, b)` |
| `frozenset(t)`, `set(t)` | `SetOf(Iter(t)...)` |
| `tuple(s)` | `Tup(Iter(s)...)` |
| `range(a, b)` | `Range(a, b)`, a tuple |

### Comparisons and logic

| Python | Go |
| --- | --- |
| `a == b`, `a != b` | `Eq(a, b)`, `Ne(a, b)`, by kind |
| `a < b`, `a <= b`, `a > b`, `a >= b` | `Lt(a, b)`, `Le(a, b)`, `Gt(a, b)`, `Ge(a, b)` |
| `(a, b) < (c, d)` | `Lt(Tup(a, b), Tup(c, d))` |
| `p and q`, `p or q`, `not p` | `p && q`, `p \|\| q`, `!p` |
| `x is None`, `x is not None` | `IsNone(x)`, `!IsNone(x)` |
| `bool(x)`, `if x` | `Truthy(x)` |
| `a if c else b` | `Cond(c, func() *value.Value { return a }, func() *value.Value { return b })` |

`Eq` compares by kind, as the walk does: `Eq(Int(1), Float(1))` is false
where Python's `1 == 1.0` is true. `Lt` and its kin order numbers by
value, an int against a float too.

### Membership

| Python | Go |
| --- | --- |
| `k in m`, a map's or an instance's keys | `In(k, m)` |
| `x in s`, a set or a tuple | `In(x, s)` |
| `"ab" in s`, a substring | `In(Str("ab"), s)` |
| `x not in s` | `!In(x, s)` |
| `a <= b`, sets | `Subset(a, b)` |

### Aggregations and comprehensions

| Python | Go |
| --- | --- |
| `any(p(x) for x in s)` | `Any(s, func(x *value.Value) bool { return p(x) })` |
| `all(p(x) for x in s)` | `All(s, func(x *value.Value) bool { return p(x) })` |
| `sum(f(x) for x in s)` | `Sum(Each(s, func(x *value.Value) *value.Value { return f(x) }))` |
| `sum(f(x) for x in s if p(x))` | `Sum(Each(Where(s, p), f))` |
| `sum(1 for x in s if p(x))` | `Count(s, p)`, a Go int |
| `min(s)`, `max(s)` | `Min(s)`, `Max(s)` |
| `min(a, b)` | `Min(Tup(a, b))` |
| `min(f(x) for x in s)` | `Min(Each(s, f))` |
| `len(s)` | `Len(s)`, a Go int; `Int(int64(Len(s)))` as a value |
| `[f(x) for x in s]`, `tuple(...)` | `Each(s, f)` |
| `[x for x in s if p(x)]` | `Where(s, p)` |
| `{f(x) for x in s}` | `SetOf(Iter(Each(s, f))...)` |
| `{k(x): v(x) for x in s}` | `DictOf(s, func(x *value.Value) (*value.Value, *value.Value) { return k(x), v(x) })` |
| `for k, v in m.items()` | `for _, kv := range Iter(Items(m))`, in a definition |
| `sorted(s)` | `Sorted(s, nil, false)` |
| `sorted(s, key=f, reverse=True)` | `Sorted(s, f, true)` |
| `sorted(s, key=lambda x: (a(x), b(x)))[:3]` | `Slice(Sorted(s, func(x *value.Value) *value.Value { return Tup(a(x), b(x)) }, false), 0, 3)` |

A collection is iterated as Python iterates it: a map and an instance by
their keys, a set and a tuple by their elements, a string by its
characters. What makes a sequence gives a tuple.

### Sets

| Python | Go |
| --- | --- |
| `a \| b`, `a & b`, `a - b` | `Union(a, b)`, `Intersect(a, b)`, `Minus(a, b)` |

### Kinds

| Python | Go |
| --- | --- |
| `isinstance(x, (set, frozenset))` | `IsSet(x)` |
| `isinstance(x, tuple)` | `IsTuple(x)` |
| `isinstance(x, str)` | `IsStr(x)` |
| `isinstance(x, dict)` | `IsMap(x)`, or `IsInstance(x)` for an instance |
| `isinstance(x, bool)`, `int`, `float` | `IsBool(x)`, `IsInt(x)`, `IsFloat(x)` |

`IsInt` is false of a truth value, which Python's `isinstance(True, int)`
is not.

### Arithmetic and strings

| Python | Go |
| --- | --- |
| `a + b`, numbers, strings or tuples | `Add(a, b)` |
| `a - b`, `a * b` | `Sub(a, b)`, `Mul(a, b)` |
| `a / b` | `Div(a, b)`, a float |
| `a // b`, `a % b` | `FloorDiv(a, b)`, `Mod(a, b)`, rounding down |
| `-a`, `abs(a)` | `Neg(a)`, `Abs(a)` |
| `t[1:3]`, `t[:3]`, `t[-2:]`, `s[1:-1]` | `Slice(t, 1, 3)`, `Slice(t, 0, 3)`, `Slice(t, -2, End)`, `Slice(s, 1, -1)` |
| `str(x)`, `f"{x}"` | `Text(x)`, a Go string; `Str(fmt.Sprintf("%s-%s", Text(a), Text(b)))` |

Integers are of any size; a truth value is read as 0 or 1 by arithmetic
and by order, as in Python.

### Records

| Python | Go |
| --- | --- |
| `{**r, "k": v}` | `With(r, Str("k"), v)` |
| `{**a, **b}` | `Merge(a, b)` |
| `{k: v for k, v in r.items() if k != "x"}` | `Without(r, Str("x"))` |

### Lambdas and helpers

| Python | Go |
| --- | --- |
| `lambda x: e` | `func(x *value.Value) *value.Value { return e }` |
| `def f(a, b): ...` in a definitions module | `func F(a, b *value.Value) *value.Value { ... }` in package `defs` |

### Examples

A set computed by the kind of a value:

```python
frozenset(v) if isinstance(v, (set, tuple)) else frozenset({v})
```

```go
Cond(IsSet(v) || IsTuple(v),
	func() *value.Value { return SetOf(Iter(v)...) },
	func() *value.Value { return SetOf(v) })
```

A sum over one map of a helper that scans another:

```python
sum(pending(jobs, k) for k in pool if pool[k]["active"])
```

```go
Sum(Each(Where(pool, func(k *value.Value) bool { return Truthy(Field(Index(pool, k), "active")) }),
	func(k *value.Value) *value.Value { return Pending(jobs, k) }))
```

The three first entries by a tuple key, greatest first:

```python
sorted(m.items(), key=lambda kv: (kv[1]["rank"], kv[0]), reverse=True)[:3]
```

```go
Slice(Sorted(Items(m), func(kv *value.Value) *value.Value {
	return Tup(Field(Index(kv, Int(1)), "rank"), Index(kv, Int(0)))
}, true), 0, 3)
```

A field that is a tuple or a string:

```python
r["tag"][0] if isinstance(r["tag"], tuple) else r["tag"]
```

```go
Cond(IsTuple(Field(r, "tag")),
	func() *value.Value { return Index(Field(r, "tag"), Int(0)) },
	func() *value.Value { return Field(r, "tag") })
```

A record updated by spread, as a post:

```python
$r' == {**$r, "count": $r["count"] + 1}
```

```go
Eq($r', With($r, Str("count"), Add(Field($r, "count"), Int(1))))
```
