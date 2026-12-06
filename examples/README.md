# Examples

Each directory is named after the tool whose input and output it shows.

| Directory | What you learn there |
|---|---|
| `csdfimpl/` | Compositions of cell diagrams (`sort/`, `sieve/`) that `csdfimpl` turns into programs. |
| `csdfirbmc/` | Diagrams with formal twins in Python or Go and the checks the bounded model checker `csdfirbmc` runs on them. |
| `csdflivelockfree/` | The Lean and Isabelle obligations `csdflivelockfree` writes for a diagram. |
| `csdfparallel/` | Diagrams and the parallel compositions `csdfparallel` makes of them. |
| `csdfparse/` | The concrete syntax tree `csdfparse` prints of a diagram. |
| `csdfpromote/` | Global diagrams with promotion directives, their local diagrams, and an expansion `csdfpromote` prints. |
| `csdfswitch/` | Diagrams written in several representations and each representation `csdfswitch` prints. |
| `cspmcsdf/` | A CSPm script, the syntax tree `cspmparse` prints of it, and the diagrams `cspmcsdf` writes of its processes. |
| `csdftracechk/` | A specification with an internal choice, implementations of it, and the checks `csdfevents`, `csdftracechk`, `csdffailurechk`, `csdftracesamp` and `csdfrefusals` run on them, by hand refinement included. |

## COMMANDS

A directory holding a file `COMMANDS` records what its commands print.
Each line is a command run in that directory:

```
TOOL ARG... > OUTPUT
```

A line starting with `! ` records a command expected to fail, such as a checker finding a counterexample:

```
! TOOL ARG... > OUTPUT
```

As in a POSIX shell, it succeeds when the tool exits with a non-zero status; the reason the tool prints on standard error is not recorded.
The line can be pasted into a shell in that directory as it is.
An example may read its input from another tool's directory, as `csdfparse/` reads `../csdfparallel/vending_machine.puml`.
`go test ./examples` runs every line and compares what it prints with `OUTPUT`.
A command writing into a directory with `-o DIR`, as `csdftracesamp` does, runs in a copy of the examples with `DIR` removed, and what it writes there is compared with `DIR` file by file.
After a change of a tool's output, regenerate the outputs with:

```console
$ go test ./examples -update
```

`go test ./examples` also checks that every diagram here is lint clean, apart from those `notYetLintable` in `lint_test.go` lists.
