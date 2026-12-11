"""The definitions of PRIOS.puml here that its checks data
(prios_checks.json) names, and the input function Jobs its CSDF-INPUTS
line names, which enumerates the priorities by type_values."""


def N():
    return tuple(range(8))


def Prio():
    return (0, 1)


def Lane():
    return ("a", "b", "c")


def Jobs(n, load):
    """The job after n, of each priority: none after 4."""
    if n >= 4:
        return []
    return [(n + 1, p) for p in type_values("Prio")]


def load_within_three(load):
    return load <= 3
