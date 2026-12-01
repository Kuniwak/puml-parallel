"""The definition the atoms of diagram_python.json use."""


def spare(members, k):
    """How many more checkouts the member k of members may make."""
    return 3 - members[k]["checkouts"]
