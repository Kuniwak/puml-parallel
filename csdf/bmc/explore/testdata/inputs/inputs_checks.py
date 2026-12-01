"""The checks module of INPUTS.puml here, and the input function Jobs its
CSDF-INPUTS line names."""

TYPES = {
    "N": list(range(8)),
    "Prio": [0, 1],
    "Lane": ["a", "b", "c"],
}


def Jobs(n, load):
    """The jobs a start may take after n, each with its lane: none after 4."""
    if n >= 4:
        return []
    return [(n + 1, "a"), (n + 2, "c"), (n + 2, "b"), (n, "a")]


INVARIANTS = {
    "load <= 3": lambda load: load <= 3,
}
