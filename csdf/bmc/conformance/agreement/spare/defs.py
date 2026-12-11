"""The definitions the atoms of diagram_python.json use."""


def spare(members, k):
    """How many more checkouts the member k of members may make."""
    return 3 - members[k]["checkouts"]


def settled(members, k):
    """Whether the member k of members has checked out nothing, read by
    clear of its entry."""
    return clear(members[k])


def clear(r):
    """Whether the member r has a count of checkouts, and it is 0."""
    return "checkouts" in r and r["checkouts"] == 0
