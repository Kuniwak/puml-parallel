CSPm
====
CSPm is the machine-readable CSP that FDR and ProB read. It is the usual way to
write Roscoe's CSP in ASCII. `cspmparse` prints the syntax tree of a CSPm
script. `cspmcsdf` writes a process of the script as a Composable State Diagram
(see [SYNTAX.md](./SYNTAX.md)), so that the tools of this repository read it:

- A safety property written in CSPm becomes a specification that
  `csdfrefinement -m t` checks a diagram against.
- A process from the literature becomes a diagram. You can then check that
  `csdfparallel` and `csdfhide` compose its parts as CSP does: `cspmcsdf`
  computes `VM [| X |] CUST` itself, by the firing rules, and that diagram can be
  compared with what `csdfparallel` makes of the diagrams of `VM` and `CUST`.

```console
$ cspmparse examples/cspmcsdf/vending_machine.csp
$ cspmcsdf examples/cspmcsdf/vending_machine.csp SYS
$ cspmcsdf - SYS < examples/cspmcsdf/vending_machine.csp
```

The fragment
------------
Both tools read the fragment of CSPm without data: channels that carry no value,
and the process operators over them. A channel carrying data (`channel c :
{0..1}`), a dotted event (`c.1`), a parameter of a process, and the functional
language of CSPm (`if`, `let`, numbers, sequences) are refused at their
position. The fragment is the first step: data needs a clause language for the
values of the fields, which a later step chooses.

```abnf
script     = *decl
decl       = "channel" name *("," name)
           / name "=" expr                      ; a process or a set of events
           / "assert" expr ("[T=" / "[F=" / "[FD=") expr
expr       = "STOP" / "SKIP" / name / "(" expr ")"
           / name "->" expr                     ; prefix
           / expr "[]" expr / expr "|~|" expr / expr ";" expr
           / expr "[|" expr "|]" expr           ; generalised parallel
           / expr "[" expr "||" expr "]" expr   ; alphabetised parallel
           / expr "|||" expr / expr "\" expr
           / expr "[[" name "<-" name *("," name "<-" name) "]]"
           / "{" [name *("," name)] "}" / "{|" name *("," name) "|}"
name       = letter *(letter / digit / "_") *"'"
```

A comment is `--` to the end of the line, or `{- ... -}`. An expression ends
where no operator can continue it, so a definition needs no separator.

The operators bind as FDR binds them, from the tightest:

| Operators | Associativity |
|---|---|
| `[[ <- ]]` | postfix |
| `->` | right |
| `;` | left |
| `[]` | left |
| `\|~\|` | left |
| `[\| \|]`, `[ \|\| ]` | none: parenthesise a second one |
| `\|\|\|` | left |
| `\` | left |

So `a -> P ; Q` is `(a -> P) ; Q`, and `P [] Q \ A` is `(P [] Q) \ A`.

`{| a |}` is the set of the events of the channel `a`. For a channel that
carries no value this is the set `{a}`.

The meaning
-----------
`cspmcsdf` explores the process by the operational semantics of CSP
(Roscoe, *The Theory and Practice of Concurrency*), as FDR does. Each state is
a process term, and the firing rules give its transitions:

- `a -> P` does `a` and becomes `P`. A name does what its definition does.
  `STOP` does nothing. `SKIP` terminates (✓).
- `P |~| Q` moves by τ to `P` or to `Q`.
- `P [] Q` takes a τ of either side and stays a choice. A visible event or a ✓
  of a side resolves the choice to that side.
- `P ; Q` does what `P` does until `P` terminates, then moves by τ to `Q`.
- `P [| X |] Q` takes an event of `X` on both sides together and any other
  event on one side alone. In `P [A || B] Q`, `P` takes only events of `A`,
  `Q` only events of `B`, and both take the events of `A ∩ B` together.
  `P ||| Q` is `P [| {} |] Q`. A side that terminates moves by τ to Ω,
  written `✓`. Once both sides are `✓`, the composition terminates.
- `P \ X` does an event of `X` as τ.
- `P [[ a <- b ]]` does `a` as `b`, as every event it is renamed to, and does
  any other event as itself.

A name expanding to itself before any event, as `P = P [] a -> STOP` does, is
unguarded recursion, and is refused.

The diagram
-----------
The process becomes a diagram titled with its name:

- Each term reached is a state, `s0`, `s1`, ..., in the order a breadth-first
  exploration reaches them. Each state is labelled with its term written in
  CSPm, with only the parentheses its operators need. The initial state is
  labelled with the name. A CSDF holds a label as PlantUML draws it
  ([SYNTAX.md](./SYNTAX.md), Text as PlantUML draws it), so a mark of Creole
  in a term is escaped: the `[[` of a renaming, which would open a link, is
  written `~[[` (`STOP~[[a <- c]]`). PlantUML and `pumllayout` draw the label
  as the term, and every tool reads it as the term.
- A visible event is an edge on its channel. A τ is an edge on `tau`. Each ✓
  is an end edge, so a process that terminates from several states has an end
  edge from each. An end edge leaves only a state with no other edge out
  ([CLAUSE_DESIGN.md](./CLAUSE_DESIGN.md)), so a ✓ from a state with another
  step out is a `tau` edge into the state `SKIP`, whose end edge it is. The
  state is the one the process reaches, and one written for it when it does
  not, so a term still has one state: `a -> SKIP [] SKIP` is written as
  `s0 --> s1 : a`, `s0 --> s1 : tau` and `s1 --> [*]`, `s1` being `SKIP`. A
  name defined as `SKIP` is a term of its own, so `a -> Q [] Q` with
  `Q = SKIP` reaches `Q` by `a` and a state `SKIP` by `tau`. A
  state that can terminate may refuse every other event, so the two have the
  same stable failures.
- The transitions of a state are ordered by kind (visible events, then τ, then
  ✓), then by event, then by the term they lead to.
- The definitions the process refers to are written, in the order of the
  script, in a note inside a `CSDF-IGNORE` region, escaped as the labels are.
  The reader sees them in the picture, and no tool reads them.

```plantuml
@startuml CUST
state "CUST" as s0
state "tea -> CUST |~| coffee -> CUST" as s1
state "coffee -> CUST" as s2
state "tea -> CUST" as s3
[*] --> s0
s0 --> s1 : coin
s1 --> s2 : tau
s1 --> s3 : tau
s2 --> s0 : coffee
s3 --> s0 : tea
' CSDF-IGNORE-BEGIN
note as definitions
  CUST = coin -> (tea -> CUST |~| coffee -> CUST)
end note
' CSDF-IGNORE-END
@enduml
```

An internal choice is kept as τ edges rather than merged into one state. This
keeps the diagram faithful in the stable failures model as well as in the
traces model.

`cspmcsdf` refuses the following:

- A channel that CSDF cannot name: `tau`, or a name with a prime.
- A process that reaches more states than `-max-states` (10000 by default),
  such as `P = a -> (P ||| P)`.

Checking a refinement by samples
--------------------------------
The diagrams of two processes can be checked against each other by the
tools of this repository, as FDR checks a refinement. For example, an
internal choice is refined by an external choice in the stable failures
model:

```csp
channel a, b
SPEC = a -> STOP |~| b -> STOP
IMPL = a -> STOP [] b -> STOP
```

`SPEC [F= IMPL` holds when every stable failure of `IMPL` is one of `SPEC`.
The failures of a diagram are closed under subsets of their refusals, so it
is enough to check the failures with the largest refusals, together with the
traces:

```console
$ cspmcsdf choice.csp SPEC > spec.puml
$ cspmcsdf choice.csp IMPL > impl.puml
$ csdftracesamp -o traces -depth 5 impl.puml > traces.tsv
$ csdftracechk -traces traces.tsv spec.puml
$ csdfrefusals -o failures impl.puml traces/*.json > failures.tsv
$ csdffailurechk spec.puml failures/*.json
```

- `csdftracesamp` lists the traces of `IMPL` (`<>`, `<a>`, `<b>`), and
  `csdftracechk` finds each in `SPEC`. A trace of `IMPL` after which a
  stable state exists has the failure with the empty refusal. That failure
  cannot be written in a TSV, so this check covers it.
- `csdfrefusals` writes the failures of `IMPL` with the largest refusals
  (`(<a>, {a, b})` and `(<b>, {a, b})`), and `csdffailurechk` finds each in
  `SPEC`.

The other way round, `IMPL [F= SPEC` fails, as it should: `SPEC` may refuse
`a` before any event, and `csdffailurechk impl.puml` refuses that failure
with exit status 1.

These checks test samples. When `-depth` covers every trace, as here, the
check covers every failure of the diagrams. Otherwise a pass shows only that
no counterexample was found up to that depth. `csdfrefinement -m f` writes
the refinement as an obligation for CSP-Prover, which a proof then settles.
The obligation of this example is proved for both provers, in
`csdf/obligationir/provercheck/testdata/Choice_Refinement_Proved.thy` and
`Choice_Refinement_Proved.lean`: the names unfold, the hidden τ resolves
`SPEC` to `a -> STOP |~| b -> STOP`, and an external choice of the same
events refines that internal choice. Each also proves that `IMPL [F= SPEC`
fails, by the failure `(<>, {a})`, so that the proof of the refinement does
not hold merely because the encoding makes every pair refine.

The syntax tree as JSON
-----------------------
`cspmparse` prints the script as one JSON object, `"kind": "cspm-syntax-tree"`,
`"version": 1`, followed by a newline. The object holds the `path` of the file
read, left out for standard input, and `body`, the declarations in the order
written. Every declaration and expression has its `line` and `col`, both
1-based, with the column counted in code points. A name as written (`ident`)
is `{"line", "col", "name"}`. Comments and whitespace are not kept.

| `kind` | Fields |
|---|---|
| `channel` | `names`: idents |
| `definition` | `name`: ident, `body`: expression |
| `assert` | `spec`, `impl`: expressions; `model`: `T`, `F` or `FD` |
| `stop`, `skip` | none |
| `name` | `name` |
| `paren` | `expr` |
| `prefix` | `event`: ident, `proc` |
| `external_choice`, `internal_choice`, `sequential`, `interleave` | `left`, `right` |
| `gen_parallel` | `left`, `sync`, `right` |
| `alpha_parallel` | `left`, `alpha_left`, `alpha_right`, `right` |
| `hide` | `proc`, `set` |
| `rename` | `proc`, `pairs`: each `{"from": ident, "to": ident}` |
| `set` | `closure`: `true` for `{\| \|}`, `events`: idents |

Nothing of the meaning is read. A name is not resolved, an expression is not
judged a process or a set, and an assertion is not checked.
