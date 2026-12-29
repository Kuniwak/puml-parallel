---
paths:
  - "docs/*_ja.md"
---

# Wording of the specification documents

A maintainer audits every paragraph of these files, one by one.
A remark on one paragraph is a remark on its kind: find the criterion behind it, check every document and the comments of `docs/validation/common/infinite/*_Spec.thy` against the criterion, and fix them all in one change.
Then add the criterion here, or to a test if a machine can check it.

`docs/validation/test_spec_documents.py` checks what a machine can (one term per concept, banned words, links, JSON examples). The rest is this list.
CI does not run it: run it before every commit of these files.

- A sentence is needed only if an incorrect implementation becomes correct when it is deleted, or if it gives the reason for a choice. Delete what is self-evident or said elsewhere.
- A requirement is observable from outside: write what the result depends on or equals, not what a tool reads, holds or knows.
- A term is defined before it is used, or links to its definition. A definition taken from outside names its source.
- A sentence has its subject and its object. A section's first sentence is a full sentence, not a noun.
- Every case is covered: ✓, `tau`, the empty list, the absent value, and both sides of a symmetric operation.
- Every method and command states its error conditions, and then its result with 「エラーを返さないとき」.
- イベント and イベントパターン, フィールド and フィールドの値, ヒント and the declaration of a hint are different things.
- A type, its comment and the text around it agree. An example that differs between the finite and the infinite mode shows both.
- A matter is written in one document, and the others link to it.
- A change to the meaning of the specification needs the maintainer's approval first; a change to the wording alone says so in the commit.
