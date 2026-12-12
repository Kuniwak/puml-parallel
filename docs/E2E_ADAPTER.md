E2E adapter
===========

Status: decided (2026-12-04).
Not implemented: `csdfe2e` lands after the major release of
docs/glues/README.md, as a minor release of its own (Implementation
order). This is a design record.


Context
-------

The tools check a diagram against itself or against another diagram
(`csdftracechk`, `csdfrefinement`, `csdfirbmc`). An implementation written
from a diagram is tested by hand, against cases the author picks, with
nothing to say whether the implementation's behaviour is one the diagram
allows.

An implementation is not a diagram: its state cannot be read, and the
ways to drive it (an HTTP API, a UI, a mock of a device) are as many as
the implementations. What a tester can always observe is what CSP's
stable-failures semantics is made of: the events the implementation
performs, and the sets of events it refuses once stable
(docs/REFINEMENT_ALGORITHM_en.md, §2).


Decision
--------

### Components

- `csdfe2e`, a tool reading a CSDF diagram (so named by the rule that a
  `csdf*` command reads CSDF diagrams), the test cases, and an adapter's
  answers, and printing a verdict per offer. It knows nothing of the
  implementation.
- An adapter: a command the user writes, speaking the protocol below over
  its standard input and output. Driving the implementation (HTTP, a UI,
  a mock) is the adapter's.

The tool evaluates the diagram's guards and posts through the glues given
by `-evaluator LANG=CMD`, as every tool does (docs/glues/README.md).

From the major release the guards and posts are evaluated by
the model emitted of the diagram (docs/models/README.md), its core (initial states and
transitioner), not through a glue of `evaluation`; csdftracechk shares
the computation.

```console
$ csdfe2e -evaluator 'python=csdfglue-python defs.py' -adapter './vending-adapter' \
    vending_machine.puml cases.jsonl > verdicts.tsv
```

`-adapter CMD` is a command line split as `-evaluator`'s is.

### Protocol 1

JSON lines, one request on the adapter's standard input and one answer on
its standard output, as in the glue protocol:

```
{"op":"hello","protocol":1}                         -> {"supports":[]}
{"op":"reset"}                                      -> {"ok":true}
{"op":"offer","events":[EVENT,...],"timeout_ms":N}  -> {"performed":EVENT}
                                                     | {"refused":true}
                                                     | {"unstable":true}
```

- `hello`'s `supports` lists the optional requests the adapter answers,
  as in the glue protocol; `reset` and `offer` are required and not
  listed. Protocol 1 has no optional request.
- `reset` brings the implementation to its initial state.
- EVENT is an event of the diagram: `{"channel":C,"fields":[VALUE,...]}`,
  its fields the protocol's VALUEs. A field the implementation chooses is
  `null` in an offer and given in `performed`. A `performed` event that is
  not in the offer, a fixed field differing, is a protocol violation.
- `offer` is the CSP tester offering a set X: the implementation performs
  one event of X, answered `performed`, or, once stable, refuses every
  event of X, answered `refused`. `timeout_ms` is optional; without it the
  adapter's own limit applies.
- A set is offered in one `offer`. Offering its events one at a time,
  across runs of a nondeterministic implementation, observes refusals of
  single events in different runs, never the refusal of the set.
- Stability is judged by the adapter alone. It answers `refused` only once
  the implementation is stable, and `unstable` when it is not stable
  within the timeout.

An answer that is not one of these, or an adapter that exits, ends the run
with exit 2.

### Judgement

The tool drives a case's trace s by offering each event a of s in turn as
the set {a}. Each such step is judged by the table below, s' the prefix
driven so far and X = {a}. A step where the implementation performs an
event the diagram allows other than a passes, and the rest of the case is
inconclusive, as the case did not reach its prefix. After s, offering X:

| Observed | Verdict |
|---|---|
| `performed` e, s⌢e a trace of the diagram | pass |
| `performed` e, s⌢e not a trace of the diagram | fail (trace refinement) |
| `refused`, (s, X) a failure of the diagram | pass |
| `refused`, (s, X) not a failure of the diagram | fail (failures refinement) |
| `unstable` | inconclusive |

The diagram side is the computation of the F check of
docs/REFINEMENT_ALGORITHM_en.md: the states the diagram may be in after s
(normalisation, §4, for a nondeterministic diagram), and whether one of
its stable states refuses X (§6), with guards and posts evaluated through
the glue. No semantics is added. `unstable` is inconclusive because stable
failures say nothing of divergence; it is reported, never taken as a
refusal or a pass.

When the diagram has no stable state after s, only τ cycles, no (s, X) is
a failure of it (§6 takes refusals of stable states only), so a `refused`
there fails.

Each run after a `reset` is one sample of the stable failures of a
nondeterministic implementation. A pass is not a proof; repeated runs
only raise confidence.

### Test cases

The tool does not select tests. It reads candidate cases, as JSON lines,
from a file or `-` for standard input:

```
{"id":"coin-then-tea","trace":[EVENT,...],"offers":[[EVENT,...],...]}
```

`id` names the case, `trace` is the prefix s to drive, `offers` the sets
to offer after s, each after a `reset` and s driven anew. With `offers`
left out, the tool offers two sets: the events the diagram allows after s,
and the events of the diagram it does not. Both are enumerated over the
field values of the glue's types and its `boundaries` points; a set that
cannot be made finite is refused with exit 2, never approximated. The
second offer fails only when the implementation performs a forbidden
event, since a stable diagram may refuse it; catching such an event is
its purpose. Cases are written by hand or come from any generator, such
as a glue's `boundaries` request (docs/glues/README.md).

### Output

A TSV on standard output, one row per offer, prefix steps included:

| Column | Meaning |
|---|---|
| `case` | the case's `id` |
| `step` | the offer's position in the case, from 1 |
| `offered` | the offered set, as JSON |
| `expected` | what the diagram allows: the events it may perform, and whether it may refuse the set |
| `observed` | the adapter's answer, as JSON |
| `verdict` | `pass`, `fail` or `inconclusive` |

Exit status: 0 when no offer fails, 1 when any fails, 2 on a usage error,
an unreadable input, a set that cannot be made finite, or an adapter
breaking the protocol. Inconclusive offers do not set the exit status;
their count is printed to standard error. `csdfrefinement` emits
obligations, so its exit status never encodes a verdict; `csdfe2e`
observes the verdict itself, so it is with `csdfirbmc`, whose 1 means
something was found. An inconclusive offer finds nothing, as a `WARN` of
`csdflint` leaves its status 0; the count and the TSV keep it from being
silent.

### Non-goals

- Reading or setting the implementation's state. The tool sees events and
  refusals only.
- Observing warnings, exceptions or logs outside events. One the test is
  to see is an event of the diagram.
- Timing beyond the per-offer timeout.
- Checking divergence.
- Termination: the end edge (✓) is neither offered nor observed in
  protocol 1.


Implementation order
--------------------

1. The major release of docs/glues/README.md, which gives `-evaluator`.
2. `csdfe2e` with protocol 1, the case format and the output above, as a
   minor release.
