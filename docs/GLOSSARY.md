# Glossary

> This document has a Japanese version, [`GLOSSARY_ja.md`](GLOSSARY_ja.md). When you change either, change the other to match.

This document defines the meanings of uncommon terms that appear in the documents of the CSDF tools.
When a term appears repeatedly across documents and explaining its definition each time is redundant, add it here.


## CSDF tools

The collective name of the CLI tools that puml-parallel provides.


## IST

Inner Syntax Tree. See [`INNER_SYNTAX_TREE.md`](INNER_SYNTAX_TREE.md).


## Model

A labeled state transition model whose labels are triples of an event, a guard, and a postcondition, as handled in CSDF. See [`MODEL.md`](MODEL.md).


## Driver

A component that takes a model as input and adds various features to it.
Typically, a driver is built by linking with a model, and it adds the interfaces that the model needs. See [`DRIVER.md`](DRIVER.md).


## Language glue

The collective name of the CLI tools that add the features of a specific language to the CSDF tools. See [`GLUE.md`](GLUE.md).


## Language name

The name of a programming language or a natural language.
A diagram declares it with `CSDF-LANG`.
It is written only with ASCII lowercase letters and digits.

The name of a programming language is the name of that language.
The name may include a version (e.g. `python3`).

The name of a natural language is its two-letter code in [ISO 639-1:2002](https://en.wikipedia.org/wiki/ISO_639-1).


## User extension file (DEFS)

A file that provides user-defined types and user-defined constants (including functions).
For details, see [`MODEL.md`](MODEL.md#user-extension-file-defs).


## Built-ins

The types and functions that CSDF provides in every language. See [`BUILTIN.md`](BUILTIN.md).
