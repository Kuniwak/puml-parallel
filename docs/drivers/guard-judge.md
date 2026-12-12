Guard judge
===========

Replays traces over a model and says, per trace, which leaves of which
guards its runs cover with which values, for judging a coverage
criterion over guards (#552).


Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| main, standard streams: a child process over one batch | `--guard-traces LIST` (`-` for stdin), `--max-runs N` | a JSON line per trace on stdout, in order (Formats) | 0 judged and printed, 2 refused (among them a trace of too many runs) | none (#690) |

`csdfircover traces -model CMD` starts it.


Parts of the model it reads
---------------------------

Core, `edges` and `leaves` (docs/models/README.md, The parts). It refuses a
model whose `leaves` is none. Of the binding's operations on values
(docs/models/README.md, Values, states and events) it needs reading a literal of
the glue's language back as a value, for a trace's events, and equality.


Options and refusals
--------------------

It takes `--guard-traces LIST` (`-` for standard input) and `--max-runs
N` (default 1000). It explores no state space, so it takes none of
csdfirbmc's options, `--max-states` and `--jobs` included, refusing each
with exit 2 as the option of another driver. A trace exceeding
`--max-runs` is refused with exit 2, naming the trace, never judged in
part.


Formats
-------

It reads the traces of the trace list `--guard-traces LIST` (`-` for
standard input). A field of a trace's event is read as a literal of the
model's glue language, and a name as any value. It replays each trace
over the model and prints a JSON line per trace, in order, `{"trace",
"runs", "all", "some"}`, each item `{"edge", "conjunct", "leaf",
"value"}`: `all` the items every run covers, `some` those only some runs
cover, a run going on by τ past the trace's last event counting toward
`some` alone. `--max-runs` (default 1000) bounds the runs of every
prefix of a trace and of the whole trace with the runs going on past its
end; a trace exceeding it is refused with exit 2, naming the trace,
never judged in part.


Rationale
---------

It is asked of many traces, so it runs over one batch on its
standard streams; a Unix domain socket would keep its process, and so
its caches, across batches, and may be added on a shown need.
