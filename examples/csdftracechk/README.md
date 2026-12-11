# Checking traces, failures and refinement by hand

A drinks machine specified with an internal choice, and three implementations of it.
No diagram here has a clause, so every verdict is decided whatever the clauses and a checker exits 1 for each counterexample.

| Diagram | Behaviour | Refines `spec.puml` in stable failures? |
|---|---|---|
| `spec.puml` | After `coin` the machine chooses by `tau` to serve tea or coffee. | (the specification) |
| `impl.puml` | After `coin` it always serves tea. | Yes: it resolves the internal choice. |
| `broken.puml` | After `coin` it also accepts a second `coin`. | No: `coin, coin` is no trace of the specification. |
| `stuck.puml` | After `coin` it does nothing. | No in failures: it refuses both drinks after `coin`; yes in traces. |

[`COMMANDS`](./COMMANDS) lists every command below, and `go test ./examples` keeps its outputs current.
A line starting with `! ` is a check that exits 1.

## Events

| Command | Output |
|---|---|
| `csdfevents -fields spec.puml` | [`events.txt`](./events.txt) |
| `csdfevents -fields -format tsv spec.puml impl.puml broken.puml stuck.puml` | [`events.tsv`](./events.tsv), the alphabet the samplers below read |

## Trace checking

| Command | Input | Output | Verdict |
|---|---|---|---|
| `csdftracechk spec.puml coin_tea.json` | [`coin_tea.json`](./coin_tea.json) | [`coin_tea.spec.md`](./coin_tea.spec.md) | ACCEPTED: some run serves tea. |
| `csdftracechk -require no-internal-refusal spec.puml coin_tea.json` | [`coin_tea.json`](./coin_tea.json) | [`coin_tea.spec.no-internal-refusal.md`](./coin_tea.spec.no-internal-refusal.md) | REQUIREMENT FAILS, exit 1: after `coin` the specification may be in `coffee` and refuse `serveTea`. |
| `csdftracechk -require no-internal-refusal impl.puml coin_tea.json` | [`coin_tea.json`](./coin_tea.json) | [`coin_tea.impl.no-internal-refusal.md`](./coin_tea.impl.no-internal-refusal.md) | ACCEPTED: the implementation never refuses `serveTea` after `coin`. |
| `csdftracechk -expect absent spec.puml coin_coin.json` | [`coin_coin.json`](./coin_coin.json) | [`coin_coin.spec.absent.md`](./coin_coin.spec.absent.md) | ABSENT |

## Failure checking

| Command | Input | Output | Verdict |
|---|---|---|---|
| `csdffailurechk spec.puml coin_refuse_tea.json` | [`coin_refuse_tea.json`](./coin_refuse_tea.json) | [`coin_refuse_tea.spec.md`](./coin_refuse_tea.spec.md) | ACCEPTED: the specification may refuse `serveTea` after `coin`, at `coffee`. |
| `csdffailurechk -expect absent impl.puml coin_refuse_tea.json` | [`coin_refuse_tea.json`](./coin_refuse_tea.json) | [`coin_refuse_tea.impl.absent.md`](./coin_refuse_tea.impl.absent.md) | ABSENT |

## Samples

The samples are written by `csdftracesamp` and `csdfrefusals`, each into a directory of its own and with the list of the files on standard output.

| Command | Output |
|---|---|
| `csdftracesamp -o impl_traces -depth 3 impl.puml` | [`impl_traces.tsv`](./impl_traces.tsv), [`impl_traces/`](./impl_traces) |
| `csdftracesamp -o broken_traces -depth 3 broken.puml` | [`broken_traces.tsv`](./broken_traces.tsv), [`broken_traces/`](./broken_traces) |
| `csdftracesamp -o stuck_traces -depth 3 stuck.puml` | [`stuck_traces.tsv`](./stuck_traces.tsv), [`stuck_traces/`](./stuck_traces) |
| `csdftracesamp -o spec_traces -depth 2 spec.puml` | [`spec_traces.tsv`](./spec_traces.tsv), [`spec_traces/`](./spec_traces) |
| `csdftracesamp -o spec_statesets -distinct stateset spec.puml` | [`spec_statesets.tsv`](./spec_statesets.tsv), [`spec_statesets/`](./spec_statesets) |
| `csdftracesamp -o spec_nontraces -depth 2 -complement -alphabet-tsv events.tsv spec.puml` | [`spec_nontraces.tsv`](./spec_nontraces.tsv), [`spec_nontraces/`](./spec_nontraces) |
| `csdfrefusals -o impl_failures -alphabet-tsv events.tsv -traces impl_traces.tsv impl.puml` | [`impl_failures.tsv`](./impl_failures.tsv), [`impl_failures/`](./impl_failures) |
| `csdfrefusals -o stuck_failures -alphabet-tsv events.tsv -traces stuck_traces.tsv stuck.puml` | [`stuck_failures.tsv`](./stuck_failures.tsv), [`stuck_failures/`](./stuck_failures) |
| `csdfrefusals -o spec_nonfailures -complement -alphabet-tsv events.tsv -traces spec_traces.tsv spec.puml` | [`spec_nonfailures.tsv`](./spec_nonfailures.tsv), [`spec_nonfailures/`](./spec_nonfailures) |

| Samples | What they are |
|---|---|
| [`impl_traces/`](./impl_traces), [`broken_traces/`](./broken_traces), [`stuck_traces/`](./stuck_traces) | Every trace of at most 3 events, breadth first (`-strategy bfs`, the default). |
| [`spec_traces/`](./spec_traces) | Every trace of the specification of at most 2 events. |
| [`spec_nontraces/`](./spec_nontraces) | `-complement`: each trace of the specification of at most 2 events followed by an element of `events.tsv` it cannot perform, such as `coin, coin`. |
| [`impl_failures/`](./impl_failures), [`stuck_failures/`](./stuck_failures) | The maximal refusals after each trace, such as `coin` refusing `coin serveCoffee serveTea` in `stuck_failures/t000002.json`. |
| [`spec_nonfailures/`](./spec_nonfailures) | `-complement`: the minimal sets the specification cannot refuse after each trace, such as `serveCoffee serveTea` after `coin`. |
| [`spec_statesets/`](./spec_statesets) | `-distinct stateset`: one trace per set of states the specification may be in, only the empty trace and `coin`; every later trace returns to a state set already visited. |

## Refinement by hand

The four pipelines of [checking stable-failures refinement by hand](../../README.md#checking-stable-failures-refinement-by-hand), each over the samples above, the list of samples given by `-traces`.

| Row and direction | Command | Output | Verdict |
|---|---|---|---|
| traces, exploratory | `csdftracechk -traces impl_traces.tsv spec.puml` | [`exploratory_traces.impl.md`](./exploratory_traces.impl.md) | Every trace accepted. |
| | `csdftracechk -traces broken_traces.tsv spec.puml` | [`exploratory_traces.broken.md`](./exploratory_traces.broken.md) | Exit 1: `broken_traces/t000003.json` (`coin, coin`) is REJECTED. |
| traces, planned | `csdftracechk -expect absent -traces spec_nontraces.tsv impl.puml` | [`planned_traces.impl.md`](./planned_traces.impl.md) | Every non-trace ABSENT. |
| | `csdftracechk -expect absent -traces spec_nontraces.tsv broken.puml` | [`planned_traces.broken.md`](./planned_traces.broken.md) | Exit 1: `spec_nontraces/t000003.json` (`coin, coin`) is PRESENT. |
| failures, exploratory | `csdffailurechk -traces impl_failures.tsv spec.puml` | [`exploratory_failures.impl.md`](./exploratory_failures.impl.md) | Every failure accepted. |
| | `csdffailurechk -traces stuck_failures.tsv spec.puml` | [`exploratory_failures.stuck.md`](./exploratory_failures.stuck.md) | Exit 1: `stuck_failures/t000002.json` is REJECTED; the specification cannot refuse both drinks after `coin`. |
| failures, planned | `csdffailurechk -expect absent -traces spec_nonfailures.tsv impl.puml` | [`planned_failures.impl.md`](./planned_failures.impl.md) | Every non-failure ABSENT. |
| | `csdffailurechk -expect absent -traces spec_nonfailures.tsv stuck.puml` | [`planned_failures.stuck.md`](./planned_failures.stuck.md) | Exit 1: `spec_nonfailures/t000002.json` (`coin` refusing `serveCoffee serveTea`) is PRESENT. |

`stuck.puml` passes both traces checks: only the failures row finds that it does not refine the specification.

Run as one pipeline, the sampler's list goes to standard input instead, as in:

```console
$ csdftracesamp -o t -depth 3 broken.puml | csdftracechk -traces - spec.puml
```
