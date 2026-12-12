Python model
============

Implementation notes: how the Python code meets the model specification
(docs/MODEL.md), the driver guideline (docs/DRIVERS.md) and `emit`'s
obligations (docs/GLUE_PROTOCOL.md, Emitted models). The specifications
decide; this file describes the code.

csdfglue-python has no `emit` yet: its emit, its binding `csdfbmc.model`
(docs/MODEL.md, Language bindings, Python) and its drivers are planned
(#515, 6.1). Until then csdfirbmc walks a Python diagram over the
protocol, and its checkpoint is a pickle, replaced by the dump
(docs/drivers/bmc.md, Dumps and resumption).

**TypeValues.** The name the generator puts in the scope of the
definitions and the atoms is `type_values("T")`. A Python glue's
`type_values` reads the types of its session, given by the `checks`
request; nothing holds types for the process.

The drivers, planned:

```python
def run(stop: Callable[[], bool], m: Model, o: Options) -> Report: ...      # csdfbmc.driver.bmc
def serve(stop: Callable[[], bool], m: Model, t: Transport) -> None: ...    # csdfbmc.driver.anim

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


Paths and flags
---------------

csdfglue-python runs its interpreter with `-I`, which adds `-P` and
leaves the current directory off `sys.path`, to the `-E -s` the launcher
gives (csdfbmc/embed.go). The evaluator protocol's VALUE is written by
csdfbmc/protocol.py.
