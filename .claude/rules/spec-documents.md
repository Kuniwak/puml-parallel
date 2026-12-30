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
- A term is defined before it is used, or links to its definition. A pointer (「その名前の削減」) names a thing that stands in the sentences before it, not in a table below; name the thing itself. A definition taken from outside names its source.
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
- A document of a protocol whose requests have several kinds of responses shows a CSDF diagram with the requests and the responses as events, so that a reader sees which response follows which request.
- The guards, the post-conditions and the types of a diagram are written in Isabelle (the infinite mode), never in a natural language, in which an undefined word passes for a definition. The functions they use are in a `*_Spec.thy`, and the document says what each returns. `python3 docs/validation/common/finite/diagrams.py` writes the theory by which Isabelle checks every expression and proves that each post-condition determines the post-state from the pre-state and the event. A value left open is listed in `OPEN` there, and a different response has a different event.
- Requests with different fields, or allowed in different states, are different methods, events and commands (`CHOOSE_EVENT`, `ENTER_EVENT`), so that a diagram needs no guard to tell them apart.
- A thing that has a name in these documents is called by it (モデルの実行, トレース, 送信式), never by a new word (道筋).
- A condition is written by the defined thing itself (「RFC 8785 の正規形の文字列が等しい」), not by a vague word that a later sentence defines (「JSON として等しい」).
- A sentence puts its longer phrases before its shorter ones, and then needs no 「、」 between them (野内良三『日本語作文術』). 「、」 stands where a shorter phrase comes first to follow the sentence before, between clauses, in an enumeration, and where the sentence would be ambiguous without it, such as where a phrase would attach to the next word (「事後条件が、無限モードの事後条件を満たす事後状態を返す」). No 「、」 follows the topic of a reason (「条件6を課すのはドライバーが等しい状態を1つにまとめるからである」).
- A function the text tells the user to use, which some target language lacks, is in the table of what CSDF gives.
- A change to the meaning of the specification needs the maintainer's approval first; a change to the wording alone says so in the commit.
