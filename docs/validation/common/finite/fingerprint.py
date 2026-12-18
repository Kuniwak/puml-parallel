"""The equality and the fingerprint of IRs (INTERNAL_REPRESENTATION_ja.md#等しさと指紋). Two IRs are equal when their
JSON are equal as structures; the fingerprint, which emit embeds in the model and the difftest driver returns, is the
SHA-256, in lowercase hexadecimal, of the UTF-8 of the RFC 8785 canonical JSON of the IR JSON."""
import hashlib

from builtin_json import canonical


def equal(m1, m2):
    """Whether the IR JSON m1 and m2 are equal: equal as structures, the members of an object in any order."""
    return m1 == m2


def fingerprint(m):
    """The fingerprint of the IR JSON m."""
    return hashlib.sha256(canonical(m).encode("utf-8")).hexdigest()
