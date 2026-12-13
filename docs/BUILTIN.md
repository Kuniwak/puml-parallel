# Built-ins

> This document has a Japanese version, [`BUILTIN_ja.md`](BUILTIN_ja.md). When you change either, change the other to match.

Built-ins are the types and functions that CSDF requires every language to handle.
Built-ins are defined in the IST, and how each language represents them is up to the language glue.
If the language has an equivalent feature, the language glue uses it (e.g. Python's `tuple` and `dict`); otherwise, the language glue provides a definition (e.g. Go).


## Built-in types

| Built-in type    | Meaning                                                                            |
|:-------------:|:-------------------------------------------------------------------------------:|
| `tuple 'a 'b` | A pair of a value of `'a` and a value of `'b`. Three or more values are nested (e.g. `tuple A (tuple B C)`). |
| `dict 'k 'v`  | A finite partial map from keys to values.                                                  |

The `'k` of `dict 'k 'v` may have a type constraint depending on the language.
The language glue may restrict the types allowed for `'k` (or may not).


## Built-in functions

| Built-in function | Type                        | Meaning                                                            |
|:------------:|:-------------------------:|:---------------------------------------------------------------:|
| `fst`        | `tuple 'a 'b → 'a`         | Returns the first value of the pair.                                           |
| `snd`        | `tuple 'a 'b → 'b`         | Returns the second value of the pair.                                           |
| `at`         | `dict 'k 'v → 'k → 's → bool` | Returns whether the instance of the key exists and is in the local state (`'s` is the type of the states generated from the local diagram). |
