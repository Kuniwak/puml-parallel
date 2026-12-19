"""The equality and the canonical form of IRs (INTERNAL_REPRESENTATION_ja.md#等しさと正規形). The canonical form, which
emit embeds in the model and the difftest driver returns, is the RFC 8785 canonical JSON text of the IR JSON; two IRs
are equal exactly when their canonical forms are equal as strings."""
from builtin_json import canonical


def equal(m1, m2):
    """Whether the IR JSON m1 and m2 are equal: their canonical forms are equal as strings."""
    return canonical_form(m1) == canonical_form(m2)


def canonical_form(m):
    """The canonical form of the IR JSON m."""
    return canonical(m)
