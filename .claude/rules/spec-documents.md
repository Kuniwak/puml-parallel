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
- A section's first sentence answers the question the reader opened the section with: what the thing in the heading is or does. How it is written, parsed or represented in a type comes after its meaning. A section does not start with a code block, a table or a list.
- A definition says 「XはYである。これをZという」, in this order. 「したがって」 introduces only what follows from the sentences before it, never a definition.
- A paragraph explains the thing in the heading. An example needs no explanation of another matter: write a smaller example instead.
- A sentence that denies something (「〜だけである」「〜をもたない」) is needed only if a reader would otherwise expect it. A trace of a former design is deleted.
- An optional field of a request says what its absence and its presence each mean, and names the requests that may have it.
- A section on one construct tells what that construct alone does, and how the result differs without it. What every construct shares is said once, before them.
- A reader understands a document without opening the theory: a function's name stands beside the explanation, not in place of it.
- File names abbreviate one concept alike (`IR_ja.md`, `IR_COMMANDS_ja.md`).
- Every case is covered: ✓, `tau`, the empty list, the absent value, and both sides of a symmetric operation.
- Every method and command states its error conditions, and then its result with 「エラーを返さないとき」.
- イベント and イベントパターン, フィールド and フィールドの値, ヒント and the declaration of a hint are different things.
- A type, its comment and the text around it agree. An example that differs between the finite and the infinite mode shows both.
- A matter is written in one document, and the others link to it.
- A change to the meaning of the specification needs the maintainer's approval first; a change to the wording alone says so in the commit.
