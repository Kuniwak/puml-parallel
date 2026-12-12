Guard judge
===========


Interface
---------

| Driver | Interface | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|---|
| guard judge | main, standard streams: a child process over one batch | `--guard-traces LIST` (`-` for stdin), `--max-runs N` | a JSON line per trace on stdout, in order (The guard judge, below) | 0 judged and printed, 2 refused (among them a trace of too many runs) | none (#690) |


The guard judge reads the traces of the trace list `--guard-traces LIST`
(`-` for standard input). A field of a trace's event is read as a
literal of the model's glue language, and a name as any value. It
replays each trace over the model and prints a JSON line per trace, in
order, `{"trace", "runs", "all", "some"}`, each item `{"edge",
"conjunct", "leaf", "value"}`: `all` the items every run covers, `some`
those only some runs cover, a run going on by τ past the trace's last
event counting toward `some` alone. `--max-runs` (default 1000) bounds
the runs of every prefix of a trace and of the whole trace with the runs
going on past its end; a trace exceeding it is refused with exit 2,
naming the trace, never judged in part. It takes none of csdfirbmc's
options, `--max-states` and `--jobs` included: it explores no state
space.
