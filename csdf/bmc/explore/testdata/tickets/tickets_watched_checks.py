"""A checks module of TICKETS.puml here whose invariant and ghost watch
the tickets, which ties them together, while the memo stays outside the
cone of influence."""

TYPES = {
    "TicketId": ["t1", "t2"],
    "Small": [0, 1],
}

GHOSTS = {
    "filed": (0, {"FILE": lambda filed: filed + 1}),
}

INVARIANTS = {
    "one ticket at a time": lambda tickets: len(tickets) < 2,
}
