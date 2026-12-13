# Annotation

> This document has a Japanese version, [`ANNOTATION_ja.md`](ANNOTATION_ja.md). When you change either, change the other to match.

An annotation is a line written in a diagram that begins with `' CSDF-<name>`.
PlantUML treats it as a line comment, so it is not rendered.

Only information that needs no rendering is written as an annotation, and information that needs rendering is written in a note (e.g. the type information of a channel, which is made explicit in the same way as the types of states).

Some annotations attach to no particular target, and others attach to a target.
An annotation that attaches to a target is written immediately before the declaration of the target.

| Annotation | Target | Meaning                                       |
|:--------------:|:----:|:------------------------------------------:|
| `CSDF-LANG`    | None | Declares language names                           |
| `CSDF-HINT-READS`  | Edge | Declares the pre-state variables that the edge reads |
| `CSDF-HINT-WRITES` | Edge | Declares the post-state variables that the edge writes |


## CSDF-LANG

```plantuml
' CSDF-LANG en python python
```

`CSDF-LANG` lists the representations of the diagram in declaration order.
The same language may be declared more than once.
A diagram that declares no `CSDF-LANG` is treated as if `en` alone were implicitly specified.


## CSDF-HINT-READS and CSDF-HINT-WRITES

```plantuml
' CSDF-HINT-READS n m
' CSDF-HINT-WRITES n
idle --> idle : inc ; n < m ; n + 1
```

The names of state variables are listed separated by whitespace.
The names of state variables do not depend on the language, so they are not written per representation.
The empty set is written by listing no names (e.g. `' CSDF-HINT-WRITES`).
