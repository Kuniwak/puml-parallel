"""The identity of an IR (INTERNAL_REPRESENTATION_ja.md#同一性), which emit embeds in the model and the difftest driver
returns: the SHA-256, in lowercase hexadecimal, of the UTF-8 of the RFC 8785 canonical JSON of the IR JSON."""
import hashlib

from builtin_json import canonical


def fingerprint(m):
    """The identity of the IR JSON m."""
    return hashlib.sha256(canonical(m).encode("utf-8")).hexdigest()
