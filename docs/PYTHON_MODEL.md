Python model
============


Drivers
-------

```python
def run(stop: Callable[[], bool], m: Model, o: Options) -> Report: ...      # csdfbmc.driver.bmc
def serve(stop: Callable[[], bool], m: Model, t: Transport) -> None: ...    # csdfbmc.driver.anim

@dataclass(frozen=True)
class Options:                                                              # csdfbmc.driver.difftest
    max_states: int            # required, > 0
    jobs: int                  # required, > 0
    env: dict[str, bool]       # {} gives none
def run(stop: Callable[[], bool], program: Model, proof: Model, o: Options) -> Difference: ...
```
