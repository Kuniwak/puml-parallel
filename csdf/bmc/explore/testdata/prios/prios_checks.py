"""The checks module of PRIOS.puml here, and the input function Jobs its
CSDF-INPUTS line names."""

TYPES = {
    "N": list(range(8)),
    "Prio": [0, 1],
    "Lane": ["a", "b", "c"],
}


def Jobs(n, load):
    """The job after n, of each priority: none after 4."""
    if n >= 4:
        return []
    return [(n + 1, p) for p in type_values("Prio")]


INVARIANTS = {
    "load <= 3": lambda load: load <= 3,
}
