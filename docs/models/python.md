Python model
============

Implementation notes: how the Python code meets the model specification
(docs/models/README.md), the driver guideline (docs/drivers/README.md) and `emit`'s
obligations (docs/glues/README.md, Emitted models). The specifications
decide; this file describes the code.

csdfglue-python has no `emit` yet: its emit, its binding `csdfbmc.model`
(docs/models/README.md, Language bindings, Python) and its drivers are planned
(#515, 6.1). Until then csdfirbmc walks a Python diagram over the
protocol, and its checkpoint is a pickle, replaced by the dump
(docs/drivers/bmc.md, Further: Dumps and resumption).

**Values.** The operations on values the drivers need
(docs/models/README.md, Values, states and events), planned with the
binding: equality and hashing as Python's `==` and `hash` of a value of
csdfbmc; writing a Python literal as `repr`; reading one back by
`ast.literal_eval`; reading and writing VALUE (docs/glues/README.md,
Values) as the protocol's codec does today.

**TypeValues.** The name the generator puts in the scope of the
definitions and the atoms is `type_values("T")`. A Python glue's
`type_values` reads the types of its session, given by the `checks`
request; nothing holds types for the process.

The drivers, planned:

```python
def run(stop: Callable[[], bool], m: Model, o: Options) -> Report: ...      # csdfbmc.driver.bmc
Receive = Callable[[Callable[[], bool]], bytes]                             # csdfbmc.driver.wire
Send = Callable[[Callable[[], bool], bytes], None]
@dataclass(frozen=True)
class Transport:
    receive: Receive
    send: Send
def remote(t: Transport) -> Model: ...
def serve(stop: Callable[[], bool], m: Model, t: Transport) -> None: ...    # csdfbmc.driver.anim
def serve(stop: Callable[[], bool], m: Model, t: Transport) -> None: ...    # csdfbmc.driver.server

@dataclass(frozen=True)
class Options:                                                              # csdfbmc.driver.difftest
    max_states: int            # required, > 0
    jobs: int                  # required, > 0
def run(stop: Callable[[], bool], program: Model, proof: Model, o: Options) -> Difference: ...
```

A library function's options have no defaults: a `jobs` or `max_states`
of 0 is refused as an error. Concurrent parts run in threads, behind a
lock where they share state. The signals SIGINT and SIGTERM set the stop
token. A dump is read and written by `csdfbmc.dump`, its runtime
`sys.version` and the platform.


Types in DEFS
-------------

The helpers of csdfbmc.values build a DOMAIN (docs/glues/README.md,
Types in DEFS):

| DOMAIN | Python |
| --- | --- |
| the values listed | `("a", "b")` |
| a sample of values and those beyond it | `sample(values, beyond)` |
| records of fields, in order | `record(x=XS, y=YS)` |
| records never listed | `on_demand_record(x=XS, y=YS)` |
| partial maps of at most n keys | `partial_map(KS, VS, n)` |

The name enumerating a type is `type_values("T")` (TypeValues above).

A checks function's names are its parameters' names, and `null` in the
checks data is refused as `None` in a checks module is.

Stubs
-----

`emit --aot python` writes the stubs in `stubs/vN/csdf_stubs.py`; a post
in next-state-function mode returns `list[dict]`.


Paths
-----

The evaluator protocol's VALUE is written by csdfbmc/protocol.py.
