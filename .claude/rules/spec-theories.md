---
paths:
  - "docs/validation/common/infinite/*_Spec.thy"
---

# Specification theories

A maintainer audits every declaration of these files, one by one.
A remark on one declaration is a remark on its kind: find the criterion behind it, check every declaration of every `*_Spec.thy` and every document against the criterion, and fix them all in one change.
Then add the criterion here, or to a test if a machine can check it.

`docs/validation/test_spec_names.py` checks what a machine can. The rest is this list.
CI does not run it: run it before every commit of these files.

## Names

- A name alone, read in the middle of another definition, tells what the function does, no more and no less. Test: write what a reader would guess from the name, and compare it with the comment.
- A name does not say only that two things agree or match: it says what is equal (`common_channels_have_same_type`), or names the set one of them belongs to (`possible_leaf_values`).
- A name in the section of an operation carries the operation's word. What several operations use stands in a section before them.
- One word names one concept, in all theories, in the prototype (`common/finite`) and in the documents.
- The unsafe and the safe version of a function are told apart by name: a function without a suffix returns `result` and checks its precondition; `_error` returns the reason alone; `_unsafe` skips the checks of its namesake.
- A function applied to one item has the plain name, and the function that applies it to all of them has `_all`.
- A function of the Isabelle library is used under its own name, not defined again.

## Comments

- Every function has a comment that says what it returns, in terms of its arguments.
- A precondition the function does not check is written as 「前提：」, with what holds when it is broken.
- A comment says no more than the definition does, and does not repeat what the definition shows.
