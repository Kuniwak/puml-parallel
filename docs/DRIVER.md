# Driver

> This document has a Japanese version, [`DRIVER_ja.md`](DRIVER_ja.md). When you change either, change the other to match.

A driver is a component that takes a model as input and adds various features to it.

A driver is written in the same programming language as the one used to write the model.
Therefore, each driver has a language binding (if the language supports it).
Each programming language implementation links and builds the driver with the model, which provides the various features.

There are two reasons for linking and building the model with the driver:

1. To keep the communication overhead between the driver and the model as small as possible in cases where speed matters, such as BMC
2. To prevent the glue from implicitly running dangerous code (users understand what happens when they build it themselves)


## Animation driver

A server process that communicates with the tools over a Unix Domain Socket (UDS).
It presents the initial state and calls the transitioners, so the user walks around the state transition model like a board game.
It loads a model in finite mode.
Building it produces an executable that listens on a UDS.
The reason it listens on a UDS rather than as a child process on standard input/output is to enable in-memory caching across multiple sessions.

Values can be entered by hand (they are not restricted to the values the inputs give).
JSON entered by hand becomes a value of the model through the deserialize of DEFS.
A value of the model can be serialized to JSON for formatted display.
DEFS provides serialize.
The part that builds the display frame is embedded in the driver.

| Language | Support                                                        |
|:--------:|:--------------------------------------------------------------:|
| English  |  (may be implemented by calling an LLM API in the future)      |
| Japanese |  (may be implemented by calling an LLM API in the future)      |
| Python   |  (to be supported with Pyodide in the future)                  |
| Go       | v                                                              |
| Isabelle |  (to be supported with Code Extraction in the future)          |
| Lean     |  (to be supported in the future)                               |


## WASM animation driver

A WASM component that can be embedded in a web page.
It presents the initial state and calls the transitioners, so the user walks around the state transition model like a board game.
It loads a model in finite mode.
Building it produces WASM.

| Language | Support                                                        |
|:--------:|:--------------------------------------------------------------:|
| English  |  (may be implemented by calling an LLM API in the future)      |
| Japanese |  (may be implemented by calling an LLM API in the future)      |
| Python   |  (to be built with Pyodide in the future)                      |
| Go       | v                                                              |
| Isabelle |  (to be supported by the Remote driver in the future)          |
| Lean     |  (to be supported by the Remote driver in the future)          |

The Remote driver is a WASM animation driver that only passes requests over HTTP to a Remote Host driver listening at a given address.
The Remote Host driver wraps an animation driver into an HTTP server for languages that have no WASM target.


## Bounded model checking driver

A bounded model checker (BMC).
It runs model checking by breadth-first search from the initial state and returns the shortest trace as a counterexample.
The components return lists so that they can direct the order of the search.
It loads a model in finite mode.
Building it produces an executable of the bounded model checker.
The property to check is given by a monitor declared in DEFS, which is linked with the driver.
The monitor is free to have auxiliary state (ghost) or not.

The model checker should be able to write out an intermediate state and resume from it (this is not required).

| Language | Support                                                        |
|:--------:|:--------------------------------------------------------------:|
| English  |                                                                |
| Japanese |                                                                |
| Python   | (to be supported in the future; running it with PyPy is recommended) |
| Go       | v                                                              |
| Isabelle | (to be implemented with Code Extraction in the future)         |
| Lean     | (to be supported in the future)                                |


## Livelock-freedom proof obligation driver

A livelock-freedom proof obligation that a theorem prover loads.
It states a property of every state reachable from the initial state.
It loads a model in infinite mode.
Loading it into a theorem prover lets the user prove it interactively.

| Language | Support |
|:--------:|:-------:|
| English  |         |
| Japanese |         |
| Python   |         |
| Go       |         |
| Isabelle | v       |
| Lean     | v       |


## Deadlock-freedom proof obligation driver

A deadlock-freedom proof obligation that a theorem prover loads.
It loads a model in infinite mode.
Loading it into a theorem prover lets the user prove it interactively.

| Language | Support                         |
|:--------:|:-------------------------------:|
| English  |                                 |
| Japanese |                                 |
| Python   |                                 |
| Go       |                                 |
| Isabelle | (to be supported in the future) |
| Lean     | (to be supported in the future) |


## Stable-failures refinement proof obligation driver

A stable-failures refinement proof obligation that a theorem prover loads.
It loads two models in infinite mode.
Loading it into a theorem prover lets the user prove it interactively.

| Language | Support |
|:--------:|:-------:|
| English  |         |
| Japanese |         |
| Python   |         |
| Go       |         |
| Isabelle | v       |
| Lean     | v       |


## Guard exhaustiveness judgment driver

A process that, given a trace over a UDS, judges and returns a truth value for each leaf of the syntax tree of logical connectives of the guards evaluated along the way.
It is used to evaluate MC/DC coverage from a set of traces.
It loads a model in finite mode.
Building it produces an executable of the guard exhaustiveness judge.
The reason it listens on a UDS rather than as a child process on standard input/output is to enable in-memory caching across multiple sessions.

The trace format is defined in [GUARD_JUDGE_JSON.md](GUARD_JUDGE_JSON.md).
The values of the guard leaves are not stored in the trace; this driver computes them at judgment time.
A guard item is considered covered only by a run that actually passes through that edge.
When no sequence of edges matches a trace, the driver reports the trace as an error.
When exactly one sequence of edges matches a trace, the driver judges with that sequence.
When several sequences of edges match a trace, `all` or `some` is specified at judgment time.
With `all`, a leaf is considered covered when its value is obtained in every sequence; with `some`, when its value is obtained in some sequence.

| Language | Support                                                        |
|:--------:|:--------------------------------------------------------------:|
| English  | (may be implemented by calling an LLM API in the future)       |
| Japanese | (may be implemented by calling an LLM API in the future)       |
| Python   | (to be supported in the future)                                |
| Go       | v                                                              |
| Isabelle | (to be supported in the future)                                |
| Lean     | (to be supported in the future)                                |


## Differential testing driver

A driver driven by the differential testing harness.
It returns the evaluation results of guards and postconditions in a form the harness can compare.

It answers the following requests over a UDS:

1. Return its own mode (finite or infinite), and the diagram it was made from and the number of its representation in that diagram (the diagram and the number are included in the model at emit time)
2. Return all triples of event, guard, and postcondition
    * If an event is a channel communication, its channel name and the values or types of its parameters must be parsed. Otherwise, the channel name to give to the input is unknown
3. (Finite mode only) Given a pre-state and a channel, return the result of the input
4. (Finite mode only) Given a type, return the result of the value enumerator
5. Given a guard, the pre state variables, and the event parameters, return the evaluation result of that guard
6. (Finite mode only) Given the pre state variables, return the pairs of event and post-state
7. (Infinite mode only) Given the pre and post state variables and the event parameters, return the evaluation result of the postcondition

All values are returned as JSON so that equality can be judged across languages.

The reason it listens on a UDS rather than as a child process on standard input/output is to enable in-memory caching across multiple sessions.

| Language | Support                                                        |
|:--------:|:--------------------------------------------------------------:|
| English  | (may be implemented by calling an LLM API in the future)       |
| Japanese | (may be implemented by calling an LLM API in the future)       |
| Python   | v                                                              |
| Go       | v                                                              |
| Isabelle | (to be supported in the future)                                |
| Lean     | (to be supported in the future)                                |


### Differential testing harness

A CLI tool that drives two differential testing drivers to run differential testing of the guards and postconditions of models.
This finds differences in meaning between models with the same structure.
It is intended for use in migration between languages and in version upgrades.

The two models to compare are made from representations with different numbers of one diagram whose representations are declared with `CSDF-LANG`.
Several representations of the same language may be declared (e.g. `' CSDF-LANG en python python`).
The harness receives the diagram and the representation number from the two differential testing drivers, and maps the edges of the two representations to each other for each group of edges.
The diagrams are compared as byte sequences (they may be compared by hash values).
When the two differential testing drivers return different diagrams, or return the same number, the harness reports an error.

The supported combinations of modes of differential testing drivers are as follows:

|               | Finite mode | Infinite mode |
|:-------------:|:-----------:|:-------------:|
| Finite mode   | Equality    | Inclusion     |
| Infinite mode | Inclusion   | None          |

Finite mode x finite mode reports counterexamples to the following, for the same inputs generated from the inputs and enumerators: the guard results are equal, and for inputs that satisfy the guard, the transitioner results are equal (including order).
Finite mode x infinite mode reports counterexamples, for the same inputs generated from the inputs and enumerators of the finite mode, where the guard results are equal and, for inputs that satisfy the guard of the finite mode, some relation in the list returned by the transitioner of the finite mode does not satisfy (is not included in) the transitioner of the infinite mode.
Infinite mode x infinite mode is not supported (however, if the infinite modes use the same language, the equality of the guards of the models before and after is easy to check).


## Trace validation driver

A process that, given a trace or a failure obtained from an implementation over a UDS, answers whether it is contained in the trace set or the failure set of the model, respectively.
It is used in exploratory testing that searches for a counterexample `π` to `π ∈ traces Impl ⟶ π ∈ traces Spec` and a counterexample `f` to `f ∈ failures Impl ⟶ f ∈ failures Spec`.
Traces are obtained from implementation logs and the like, and judged after the fact.
The format of the given traces and failures is defined in [TRACE_VALIDATION_JSON.md](TRACE_VALIDATION_JSON.md).
The values of a trace become values of the model through the deserialize of DEFS.

The reason it listens on a UDS rather than as a child process on standard input/output is to enable in-memory caching across multiple sessions.

| Language | Support                         |
|:--------:|:-------------------------------:|
| English  |                                 |
| Japanese |                                 |
| Python   | (to be supported in the future) |
| Go       | v                               |
| Isabelle | (to be supported in the future) |
| Lean     | (to be supported in the future) |


## Test driver

An executable that, given a random seed and a test adapter, searches for counterexamples to specification-first stable-failures refinement.
It is used in specification-based testing that searches for a counterexample `π` to `π ∉ traces Spec ⟶ π ∉ traces Impl` and a counterexample `f` to `f ∉ failures Spec ⟶ f ∉ failures Impl`.

The test driver starts the test adapter as a child process and communicates with it over standard input/output by the following procedure.
With `E π = {e. π^<e> ∈ traces Spec}`:

1. Reset the state of the implementation through the adapter
2. Start `π` as the empty sequence
3. Record the time `t`
4. For the state reached after `π`, query the adapter for the pair of stability and the refused event set `R`, and let `A = Σ^✓ − R`
5. If `A ⊈ E π`, record a safety violation (`π^ <e>` with `e ∈ A - E π`)
6. If stable and `(π, R) ∉ failures Spec`, record a liveness violation (`(π, R)`) (in particular, if `R = Σ^✓`, report it as deadlock)
7. Choose one of the following nondeterministically from the random seed, and repeat
    * If stable and `A ∩ E π = ∅`, go back to 1
    * Otherwise, choose one of the possible options based on the seed
      * Fire any `e ∈ A ∩E π`, and
          * if the firing succeeds, append it to the end of `π`, and if `e` is
              * `✓`, go back to 1
              * not `✓`, go back to 3
          * if the firing is refused, a τ transition may have occurred, so go back to 4
      * Or, if unstable, wait a short time and go back to 4 (expecting τ to fire)
          * If still unstable after a fixed time has passed since `t`, report a suspected livelock and go back to 1

A cutoff criterion at a depth bound, or stopping criteria such as a timeout or a target coverage, may additionally be given (without them, it is a process that checks as much as it runs).

Note that, because the firing of τ cannot be controlled, the result can vary even with the same random seed.
To make reproduction as easy as possible, the test driver logs the records of `(π, stability, R)`.

| Language | Support                         |
|:--------:|:-------------------------------:|
| English  |                                 |
| Japanese |                                 |
| Python   | (to be supported in the future) |
| Go       | (to be supported in the future) |
| Isabelle | (to be supported in the future) |
| Lean     | (to be supported in the future) |


### Test adapter

For web E2E tests, the test adapter fires UI events and observes the refused event set through WebDriver BiDi, Playwright, or similar.
Given an event, it must handle an appropriate UI event.
The mapping to DOM elements by UI selectors is embedded in this handling.
In this case, a refusal is the absence, hiddenness, or disabledness of the UI element corresponding to the event, or its being inoperable.
