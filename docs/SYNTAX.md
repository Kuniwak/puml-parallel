# Diagram notation

> This document has a Japanese version, [`SYNTAX_ja.md`](SYNTAX_ja.md). When you change either, change the other to match.

CSDF is a strict subset of the grammar of PlantUML state diagrams.
That is, whatever CSDF accepts, PlantUML must accept.
A description that PlantUML does not accept (e.g. `\"` in a state name) is also a syntax error in CSDF.


## Grammar rules

```abnf
diagram       = "@startuml" [SP diagramName] LF [representationsLine] *(stateDecl / promoteDecl / channelsDecl) startEdgeDecl *(edgeDecl / endEdgeDecl / syncNote / constrainNote) "@enduml" LF
diagramName   = 1*unicode_char

stateDecl     = "state" SP stateName SP "as" SP stateID [SP "{" LF *(stateDecl / promoteDecl / edgeDecl / endEdgeDecl) "}"] LF *stateVarDecl
stateVarDecl  = stateID ":" [lang ":"] var ";" type LF
stateName     = DQUOTE 1*(unicode_char_except_dquote_and_backslash / "\\") DQUOTE

promoteDecl   = "state" SP DQUOTE var DQUOTE SP "as" SP stateID SP "<<promote>>" [SP "{" LF "!include" SP path LF "}"] LF *promoteParamDecl
promoteParamDecl = stateID ":" [lang ":"] var ";" type ";" type LF ; the argument name of the ID, the type of the ID, the type of the instance

channelsDecl  = "note" SP "as" SP name LF 1*(channelDecl LF) "end" SP "note" LF
channelDecl   = "channel" SP [lang ":"] channel [":" type]

syncNote      = "note" SP "as" SP name LF 1*(syncDecl LF) "end" SP "note" LF
syncDecl      = "sync" SP [lang ":"] channel ":" syncArg *("," syncArg)
syncArg       = var "(" var ")" ; dictionary (the argument name of the ID)
constrainNote = "note" SP ("left" / "right" / "top" / "bottom") SP "of" SP stateID LF 1*(constrainDecl LF) "end" SP "note" LF
constrainDecl = "constrain" SP [lang ":"] event ";" guard

representationsLine = "'" SP "CSDF-LANG" 2*(SP name) LF

startEdgeDecl = "[*]" SP "-->" SP stateID [":" [lang ":"] post] LF
edgeDecl      = stateID SP "-->" SP stateID ":" [lang ":"] event [";" guard [";" post]] LF
lang          = name
endEdgeDecl   = stateID SP "-->" SP "[*]" LF

event         = "tau" / name / channel ("." / "?" / "!") opaque ; tau is the internal event. tau cannot be used as name or channel
opaque        = 1*unicode_char_except_semicolon_and_separator ; the value cannot be omitted
guard         = *textElement
post          = *textElement
textElement   = unicode_char_except_semicolon

stateID = name
var     = name
channel = name
name    = 1*(unicode_letter / unicode_digit / "_") ; does not begin with a digit
```

In a diagram that declares `CSDF-LANG`, one edge is written as one line per representation, with the name of the representation at the beginning of the label.
The representations of the same edge are written consecutively in the order of the declared representations.
Consecutive declarations must have the same source and the same target, and the names of their representations must be in the order of the declaration.
A missing representation, a wrong order, or a mismatch of source or target is a syntax error.
The same applies to start edges, declarations of state variables, declarations of promote arguments, and declarations of `channel`, `sync`, and `constrain`.
A diagram without the declaration cannot have names of representations.
It is a syntax error for the representations of the declaration of the same state variable to disagree on the name of the state variable (only the type differs per representation).
What follows `.`, `?`, or `!` is opaque to the parser, and the glue is responsible for its interpretation.

Two or more edges whose written forms (source, label, target) match lexically cannot be written in the same scope.
This makes edges unique by their content.
The uniqueness of edges is used by lint and others.

Whitespace and comments (`'` line comments and `/' … '/` block comments) are handled the same as in PlantUML.
`~` is handled the same as in PlantUML.

The end edge `s --> [*]` is a ✓ edge and has no label.
In a diagram that is not a local diagram, no other edge leaves a state that an end edge leaves.
Therefore, a state that accepts ✓ refuses everything other than ✓ in a stable state.
To let termination be chosen alongside other events, move by a `tau` edge to a state that only terminates (e.g. `idle --> idle_term : tau` and `idle_term --> [*]`).

Start edges and end edges can also be written in the following forms, which have an event and a guard (which diagram allows which form is defined in [`PROMOTION.md`](PROMOTION.md)):

```abnf
localStartEdgeDecl = "[*]" SP "-->" SP stateID ":" [lang ":"] event [";" guard [";" post]] LF
localEndEdgeDecl   = stateID SP "-->" SP "[*]" ":" [lang ":"] event [";" guard] LF
```

Annotations (lines that begin with `' CSDF-<name>`) are defined in [`ANNOTATION.md`](ANNOTATION.md).


## Data structures

```typescript
// Concrete syntax tree (CST). The values of guards, postconditions, and events are kept as strings without parsing.
type CST = {
  "name": string | undefined;
  "langs": string[] | undefined; // The CSDF-LANG declaration. undefined in a diagram without the declaration
  "decls": Decl[]; // In written order
};

type Decl = StateDecl | PromoteDecl | ChannelsDecl | StartEdgeDecl | EdgeDecl | EndEdgeDecl | SyncNote | ConstrainNote;

type StateDecl = {
  "type": "STATE";
  "line": number;
  "id": string;
  "name": string;
  "vars": {"lang": string | undefined; "name": string; "type": string}[]; // In written order
  "children": Decl[]; // Nested declarations. In written order
};

type PromoteDecl = {
  "type": "PROMOTE";
  "line": number;
  "id": string;
  "dict": string;
  "params": {"lang": string | undefined; "id_param": string; "id_type": string; "item_type": string}[]; // In written order
  "include": string | undefined;
};

type ChannelsDecl = {
  "type": "CHANNELS";
  "line": number;
  "id": string;
  "channels": {"lang": string | undefined; "name": string; "type": string | undefined}[]; // In written order
};

type StartEdgeDecl = {
  "type": "START_EDGE";
  "line": number;
  "dst": string;
  "lang": string | undefined; // The name of the representation at the beginning of the label
  "post": string | undefined;
};

type EdgeDecl = {
  "type": "EDGE";
  "line": number;
  "src": string;
  "dst": string;
  "lang": string | undefined; // The name of the representation at the beginning of the label
  "event": EventDecl;
  "guard": string | undefined;
  "post": string | undefined;
};

type EventDecl = {"type": "TAU"}
               | {"type": "EVENT"; "name": string}
               | {"type": "CHAN" | "RECV" | "SEND"; "name": string; "value": string}; // value is opaque

type SyncNote = {
  "type": "SYNC";
  "line": number;
  "id": string;
  "syncs": {"lang": string | undefined; "channel": string; "args": {"dict": string; "id_param": string}[]}[]; // In written order
};

type ConstrainNote = {
  "type": "CONSTRAIN";
  "line": number;
  "target": string; // The ID of the state the note is attached to
  "constrains": {"lang": string | undefined; "event": EventDecl; "guard": string}[]; // In written order
};

type EndEdgeDecl = {
  "type": "END_EDGE";
  "line": number;
  "src": string;
};
```
