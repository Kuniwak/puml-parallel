# Language glue

> This document has a Japanese version, [`GLUE_ja.md`](GLUE_ja.md). When you change either, change the other to match.

A language glue is an executable that gives the CSDF tools the features of a particular language implementation.
When a CSDF tool needs language-specific processing, it does not process it itself but calls the glue to process it.
This moves support for new languages into the glue and keeps the CSDF tools simple.


## Name

A language glue is an executable named `csdfglue-<lang>[-<variant>]` (variants are described below).

A CSDF tool looks up a language glue on PATH from the language name, without a variant.
The command-line argument `-evaluator "<lang>=<CMD> [<ARG>...]"` of a CSDF tool overrides, for the given language name, the command of the language glue to start.
With it, users can add a glue for a language that is not officially supported, specify a variant of a language glue, or add command-line arguments.


## Communication

A language glue and a tool communicate over standard input/output with JSON Lines.
The tool sends one request per line, and the language glue returns one response per line for each request.
The tool may send a request only when it has not sent any request yet, or after it has received a response.
That is, a request that does not wait for the response is not allowed.

When a language glue process starts and how long it lives are implementation-dependent.


## Variant

`csdfglue-*-noprover` is a language glue that does not start the theorem prover and instead supports emit and render quickly.
Since theorem provers often let users declare user-defined operators, the syntax analysis for parse and lint often needs additional steps by the user (e.g. generating .olean files with Lean's lake build).
The additional steps enable accurate parse and lint, but they have the drawbacks that the process can run arbitrary code and thus be unsafe, and that it is slow.

For any theorem prover `X`, if both `csdfglue-X` and `csdfglue-X-noprover` exist, their emit and render results must match byte-to-byte.


## Glue methods

The features of a language glue are provided by glue methods.
The glue methods are as follows:

| Method   | Description                                              |
|:--------:|:--------------------------------------------------------:|
| hello    | Returns the metadata of the glue                         |
| emit     | Outputs the model in the format of the language.         |
| parse    | Parses the language into IST.                            |
| render   | Renders IST as a string in the language.                 |
| lint     | Checks the diagram and the user extension file.          |

Glue methods must be externally pure, with the file system as the environment.
They need not be pure internally.
For example, caching responses is fine.

The methods supported by each language glue are as follows:

| Language glue                | hello | emit                                                   | parse | render | lint |
|:----------------------------:|:-----:|:------------------------------------------------------:|:-----:|:------:|:----:|
| `csdfglue-en`                | v     | (to be supported with an LLM API in the future)        | v     | v      |      |
| `csdfglue-ja`                | v     | (to be supported with an LLM API in the future)        | v     | v      |      |
| `csdfglue-python`            | v     | v                                                      | v     | v      | v    |
| `csdfglue-go`                | v     | v                                                      | v     | v      | v    |
| `csdfglue-isabelle`          | v     | v                                                      | v     | v      | v    |
| `csdfglue-lean`              | v     | v                                                      | v     | v      | v    |
| `csdfglue-isabelle-noprover` | v     | v                                                      |       | v      |      |
| `csdfglue-lean-noprover`     | v     | v                                                      |       | v      |      |

If, in the course of running a glue method, a language glue can run arbitrary user-defined code, then for the user's safety the language glue refuses to run it unless `CSDF_UNSAFE_ALLOW_EVAL=1` is explicitly set as an environment variable (any value other than `1`, including when unset, is treated as disabled).
When it refuses to run, whether it falls back safely or fails as a whole is implementation-dependent for the language glue.
The reason for an environment variable rather than a command-line argument is that specifying it at every tool start is tedious.


### Notation of methods

Methods are specified by Design by Contract (DbC).
Writing "postcondition" to mean "DbC postcondition" is confusing with the CSDF postcondition, so this document writes "postcondition (DbC)".
Note that the precondition of every glue method is true.
Therefore only the postcondition (DbC) is written under "Output".


### Common definitions

#### Method names

```typescript
type Method = "HELLO" | "EMIT" | "PARSE" | "RENDER" | "LINT";
```


#### Error response

A language glue sometimes returns an error.
An error response is represented as follows:

```typescript
type ErrorResponse = {
  "protocol": 4;
  "error": string;
};
```

Error messages must never be compared (not even in tests).
This keeps freedom in error messages.

When a CSDF tool receives an error message from a language glue, it always shows it to the user without swallowing it.


### hello

hello returns the metadata of each glue.


#### Input

```typescript
type HelloRequest = {
  "method": "HELLO";
  "protocol": 4;
};
```

#### Output

If protocol is a version the glue supports,

```typescript
type HelloResponse = {
  "protocol": 4;
  "glue_name": string; // The name of the glue. If the binary name is "csdfglue-X", it is "X".
  "glue_version": string; // The version of the glue.
  "supported_methods": Method[]; // The array of supported glue methods. Order is arbitrary.
  "supported_lang": string; // The supported language name.
};
```

Otherwise, it returns an error response.


### emit

emit receives the model of a diagram and the number of the representation to output, and generates code for a model that each language can interpret, together with metadata (the source text and the number of the representation used).

A language glue may know the location of the model to emit and the location of the user extension file (it need not know them).

A language glue must not know how to build the emitted model (this includes Lean's elaborate).
Building the emitted model and linking the driver are the user's responsibility.
This keeps the language glue loosely coupled with the language implementation, while users can build with any language implementation and build options they like.


#### Input

```typescript
type EmitRequest = {
  "method": "EMIT";
  "protocol": 4;
  "defs": string | undefined; // The path to the user extension file. A relative path is resolved from the cwd of the CSDF tool. May be omitted when there is no DEFS.
  "lang_index": number; // The number of the representation to output. The index (0-based) into langs of Model.
  "model": Model; // The internal representation of the model to compile.
};
```


#### Output

The conditions under which the postcondition (DbC) of emit gives an error vary by language implementation, so they are not defined uniformly here.

If it succeeds,

```typescript
type EmitResponse = {
  "protocol": 4;
  "files": string[]; // The paths of the written files relative to out_dir. Sorted in lexicographic order.
};
```

Otherwise, it returns an error response.


### parse

parse converts the representation of each language into IST.
The `name` of an identifier is the name of a state variable or channel parameter independent of the representation, and parse removes the language-specific spelling (e.g. Perl's `$`).

#### Input

```typescript
type ParseRequest = {
  "method": "PARSE";
  "protocol": 4;
  "defs": string | undefined; // The path to the user extension file. A relative path is resolved from the cwd of the CSDF tool. May be omitted when there is no DEFS.
  "texts": string[]; // The strings of guards or postconditions to parse. As written in the diagram.
};
```


#### Output

The conditions under which the postcondition (DbC) of parse gives an error vary by language implementation, so they are not defined uniformly here.

If it succeeds,

```typescript
type ParseResult = {"ok": true; "ist": IST}
                 | {"ok": false; "message": string};

type ParseResponse = {
  "protocol": 4;
  "results": ParseResult[]; // In the same order as texts
};
```

Like the message of an error response, the error message of a syntax error must not be compared either.

Otherwise, it returns an error response.


### render

render converts IST into the representation of each language.
render adds the language-specific spelling of identifiers.

#### Input

```typescript
type RenderRequest = {
  "method": "RENDER";
  "protocol": 4;
  "ists": IST[];
};
```


#### Output

The conditions under which the postcondition (DbC) of render gives an error vary by language implementation, so they are not defined uniformly here.

If it succeeds,

```typescript
type Part = {"type": "PART_TEXT"; "text": string}
          | {"type": "PART_CHAN_PARAM"; "text": string}
          | {"type": "PART_PRE_VAR"; "text": string}
          | {"type": "PART_POST_VAR"; "text": string};

type RenderResult = {"ok": true; "parts": Part[]}
                  | {"ok": false; "message": string};

type RenderResponse = {
  "protocol": 4;
  "results": RenderResult[]; // In the same order as ists
};
```

Like the message of an error response, the error message of a rendering error must not be compared either.

Otherwise, it returns an error response.


### lint

lint performs a simple static check of the representation of each language.
How far lint checks (whether it parses or not) is up to each language glue.

#### Input

```typescript
type LintRequest = {
  "method": "LINT";
  "protocol": 4;
  "defs": string | undefined; // The path to the user extension file. A relative path is resolved from the cwd of the CSDF tool. May be omitted when there is no DEFS.
  "model": Model; // The internal representation of the model to check.
  "lang_index": number; // The number of the representation to check. The index (0-based) into langs of Model.
};
```


#### Output

The postcondition (DbC) of lint varies by language implementation, so it is not defined uniformly here.

```typescript
type Severity = "ERROR" // Running it certainly causes a problem.
              | "WARNING" // A problem may occur.
              | "STYLE_PROBLEM" // A problem of coding style only.

type LintResponse = {
  "protocol": 4;
  "diagnostics": Diagnostic[]; // The problems found. Empty if none. Order is arbitrary.
};

// scope lists the IDs of the promote states enclosing the target, from the outside in. Empty in the outermost diagram
type Location = LocationTarget
              | {"type": "LOC_ANNOTATION"; "target": LocationTarget; "name": string} // A ' CSDF-* line attached to target. name is the name following CSDF-
              | {"type": "LOC_GLOBAL_ANNOTATION"; "name": string}; // A ' CSDF-* line not attached to a particular target (e.g. CSDF-LANG). name is the name following CSDF-

type LocationTarget = {"type": "LOC_EDGE"; "scope": StateID[]; "src": StateID; "dst": StateID; "lang": Lang | undefined; "event": string; "guard": string; "post": string}
                    | {"type": "LOC_START_EDGE"; "scope": StateID[]; "dst": StateID; "lang": Lang | undefined; "post": string}
                    | {"type": "LOC_END_EDGE"; "scope": StateID[]; "src": StateID}
                    | {"type": "LOC_STATE_VAR"; "scope": StateID[]; "state": StateID; "var_name": StateVarName}
                    | {"type": "LOC_DEFS"; "path": string} 

type Diagnostic = {
  "message": string;
  "severity": Severity;
  "at": Location;
};
```
