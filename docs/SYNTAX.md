Composable State Diagram Format
===============================
A string representation of composable state transition models. It is a subset of PlantUML's state diagram grammar rules.


Grammar Rules
-------------
```abnf
diagram = "@startuml" inlineTrivia 0*1(diagramName) LF trivia *((stateDecl / noteDecl) trivia) startEdgeDecl trivia *((edgeDecl / endEdgeDecl / noteDecl) trivia) "@enduml" LF
diagramName = 1*(HTAB / unicode_char)
stateDecl = "state" inlineSeparator stateName inlineSeparator "as" inlineSeparator stateID inlineTrivia LF trivia *(stateVarDecl trivia)
stateVarDecl = stateID inlineTrivia ":" inlineTrivia var inlineTrivia ";" inlineTrivia varType inlineTrivia LF
startEdgeDecl = "[*]" inlineSeparator "-->" inlineSeparator stateID 0*1(inlineTrivia ":" inlineSeparator post *(separator post)) inlineTrivia LF
edgeDecl = stateID inlineSeparator "-->" inlineSeparator stateID inlineTrivia ":" inlineTrivia event 0*1(inlineTrivia ";" inlineTrivia clauses) *(separator ";" inlineTrivia clauses) inlineTrivia LF
clauses = guard 0*1(inlineTrivia ";" inlineTrivia post)
endEdgeDecl = stateID inlineSeparator "-->" inlineSeparator "[*]" 0*1(inlineTrivia ":" inlineSeparator guard *(separator guard)) inlineTrivia LF
separator = inlineTrivia "\n" inlineTrivia
noteDecl = assumeDecl / channelsDecl
assumeDecl = "note" inlineSeparator "as" inlineSeparator noteID inlineTrivia LF *(inlineTrivia LF) inlineTrivia "assume" inlineSeparator assumption inlineTrivia LF *(inlineTrivia LF) inlineTrivia "end" inlineSeparator "note" inlineTrivia LF
channelsDecl = "note" inlineSeparator "as" inlineSeparator noteID inlineTrivia LF 1*(*(inlineTrivia LF) inlineTrivia channelDecl inlineTrivia LF) *(inlineTrivia LF) inlineTrivia "end" inlineSeparator "note" inlineTrivia LF
channelDecl = "channel" inlineSeparator channel 0*1(inlineTrivia ":" inlineTrivia fieldType *(inlineTrivia "." inlineTrivia fieldType))
fieldType = typeAtom
noteID = name
assumption = 1*textElement
stateName = DQUOTE 1*(unicode_char_except_dquote_and_backslash / escape_backslash) DQUOTE ; no \", which PlantUML refuses; read as PlantUML draws it (Text as PlantUML draws it)
escape_backslash = "\\"
stateID = name
var = name
varType = type
type = typeAtom 0*1(inlineTrivia ("⇸" / "->>") inlineTrivia type) ; ⇸ nests to the right
typeAtom = id / "(" inlineTrivia type inlineTrivia ")" ; the id "any" is the type that constrains nothing
event = channel *(inlineTrivia ("?" / "!") inlineTrivia field)
channel = name
field = name
guard = *textElement
post = *textElement
textElement = unicode_char_except_semicolon / block_comment ; never the two characters "\" "n" that start a separator
name = id ; not starting with a digit, not true, false, null or any
id = 1*(unicode_letter / unicode_digit / "_")
trivia = *(LF / HTAB / SP / block_comment / observe_line / representations_line / inputs_line / post_mode_line / language_line / unchanged_line / copies_line / reads_line / lint_disable_line / line_comment / ignore_region)
representations_line = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-REPRESENTATIONS" 2*(1*(HTAB / SP) representation) *(HTAB / SP) LF
representation = name
representation_of = 0*1(representation 1*(HTAB / SP)) ; a representation in a diagram declaring representations, none otherwise
inlineTrivia = *(HTAB / SP / block_comment)
inlineSeparator = 1*(HTAB / SP / block_comment)
line_comment = "'" *unicode_char LF
ignore_region = ignore_begin *ignore_line ignore_end
ignore_begin = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-IGNORE-BEGIN" *(HTAB / SP) LF
ignore_end = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-IGNORE-END" *(HTAB / SP) LF
ignore_line = *unicode_char LF
observe_line = observe_marker (observe_view / var) *(HTAB / SP) LF
observe_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-OBSERVE" 1*(HTAB / SP)
observe_view = name *(HTAB / SP) "=" [*(HTAB / SP) stateID *(*(HTAB / SP) "," *(HTAB / SP) stateID)]
inputs_line = inputs_marker representation_of channel *(HTAB / SP) "=" *(HTAB / SP) name *(HTAB / SP) ";" *(HTAB / SP) position *(*(HTAB / SP) "," *(HTAB / SP) position) *(HTAB / SP) LF
post_mode_line = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-POST-MODE" 1*(HTAB / SP) representation_of ("predicate" / "next-state-func") *(HTAB / SP) LF
language_line = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-LANGUAGE" 1*(HTAB / SP) representation_of id 1*(HTAB / SP) 1*(%x21-7E / %x80-10FFFF) *(HTAB / SP) LF
inputs_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-INPUTS" 1*(HTAB / SP)
position = %x31-39 *DIGIT
; inputs_line is removed with S7′: a channel's input function is then found by name, not declared (docs/NEXT_STATE_FUNCTIONS.md, Input functions)
unchanged_line = unchanged_marker representation_of hint_var *(*(HTAB / SP) "," *(HTAB / SP) hint_var) *(HTAB / SP) LF
unchanged_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-HINT-UNCHANGED" 1*(HTAB / SP)
copies_line = copies_marker representation_of copy *(*(HTAB / SP) "," *(HTAB / SP) copy) *(HTAB / SP) LF
copies_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-HINT-COPIES" 1*(HTAB / SP)
copy = hint_var *(HTAB / SP) ("←" / "<-") *(HTAB / SP) hint_var
reads_line = reads_marker representation_of dep *(*(HTAB / SP) "," *(HTAB / SP) dep) *(HTAB / SP) LF
reads_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-HINT-READS" 1*(HTAB / SP)
dep = hint_var *(HTAB / SP) ":" [*(HTAB / SP) hint_hole *(1*(HTAB / SP) hint_hole)]
hint_hole = "$" var
hint_var = var *("." var)
; a hint_var m.v names the field v of the instance of the map m a promoted edge moves, as csdfpromote writes it (docs/NEXT_STATE_FUNCTIONS.md, Hints under promotion)
; the var before ":" of a dep is a state variable of the edge's target; a hint is data of the edge, not of its post (docs/NEXT_STATE_FUNCTIONS.md, Hints are data of the edge)
; a hint line binds to the edge right after its run of consecutive hint and lint_disable lines (docs/NEXT_STATE_FUNCTIONS.md, unchanged and copies)
; a line spelling CSDF-UNCHANGED or CSDF-COPIES followed by a blank is refused, naming CSDF-HINT-UNCHANGED or CSDF-HINT-COPIES
lint_disable_line = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-LINT-DISABLE" 1*(HTAB / SP) rule_name 1*(HTAB / SP) reason LF ; docs/NO_BUILTIN_SYNTAX.md (Lint suppression)
rule_name = 1*(%x61-7A / DIGIT / "-")
reason = 1*(%x21-7E / %x80-10FFFF) *(1*(HTAB / SP) 1*(%x21-7E / %x80-10FFFF)) *(HTAB / SP)
block_comment = "/'" *(LF / unicode_char_except_squote / (%x27 unicode_char_except_slash)) "'/"
unicode_letter = <any character in Unicode general category L>
unicode_digit = <any character in Unicode general category N>
unicode_char = %x20-7F / %x80-10FFFF
unicode_char_except_dquote_and_backslash = %x20-21 / %x23-5B / %x5D-7F / %x80-10FFFF
unicode_char_except_squote = %x20-26 / %x28-7F / %x80-10FFFF
unicode_char_except_slash = %x20-2E / %x30-7F / %x80-10FFFF
unicode_char_except_semicolon = %x20-3A / %x3C-7F / %x80-10FFFF
```

A label of an edge holds a segment for each representation the diagram
declares by its `representations_line`, separated by `\n`, the two
characters `\` and `n` (docs/REPRESENTATIONS.md). An event, a guard and a
post read up to `;`, `\n` or the end of the line; `\\n` is a backslash and an
`n`, and a `\n` inside a block comment is the comment's. A label with a
separator in a diagram declaring no representations, or with more segments
than the diagram declares representations, is refused. `representation_of`
names a representation the diagram declares when it declares any, and is
empty otherwise. Every tool but `csdfparse` and `csdfswitch` refuses a
diagram declaring representations; `csdfswitch -representation NAME` prints
it in one.

Line comments are accepted between declarations and state-variable lines.
Block comments are accepted wherever horizontal whitespace is accepted, including
inside `event`, `guard`, and `post`. Comments are discarded while parsing.
A line comment whose trimmed text is exactly `CSDF-IGNORE-BEGIN` opens an ignore region
(taking precedence over a plain `line_comment`) that extends through the next line comment
whose trimmed text is exactly `CSDF-IGNORE-END`. `ignore_line` matches any single line that
does not match `ignore_end`, so the region closes at the *first* `CSDF-IGNORE-END` marker
rather than the last (the rule is not greedy). Every line in between, along with both marker
lines, is discarded. Because the markers are themselves PlantUML line comments, the
wrapped content (for example Graphviz directives such as `left to right direction`) is still
rendered by PlantUML while CSDF ignores it. An unterminated ignore region is a parse error.
Outside an ignore region, a line that matches `observe_marker` is an `observe_line`, and
`line_comment` does not match it; inside an ignore region it is an `ignore_line` and is
discarded. The marker is followed by a tab or a space, so `' CSDF-OBSERVED` and
`' CSDF-OBSERVE-X` are plain line comments. Inside `observe_line` only tabs and spaces
separate, never a block comment, as in `ignore_begin`. An `observe_line` declares an observation of a local
diagram (docs/PROMOTION.md, Observations), and PlantUML draws nothing for it.
`' CSDF-OBSERVE c = S₁, …` declares the view `c` of the states `S₁ …`, and
`' CSDF-OBSERVE c =` a view of no state, at which no instance is; `' CSDF-OBSERVE x`
declares the state variable `x`. A view name is distinct from every state ID and every
state variable of the diagram, and a view lists distinct states of the diagram, none its
start state; a variable is one some state holds; a view or variable is declared once. A
diagram with no `observe_line` declares, for each state but its start state, the view of
that state alone named after it, and every variable. A
line that matches `observe_marker` and is not an `observe_line` is a parse error.
The lines `inputs_line`, `unchanged_line` and `copies_line` are matched as an
`observe_line` is, by their markers, and declare a channel's input function and a
next-state function's `unchanged` and `copies` (docs/NEXT_STATE_FUNCTIONS.md, Grammar).
The global diagram of a promotion may hold an `inputs_line` too: it declares the input
function of a channel of the promoted diagram (docs/NEXT_STATE_FUNCTIONS.md, A global
input function).
A diagram that is not a local diagram of a promotion may declare observations; they say
nothing until it is promoted.
A `language_line`, matched as an `observe_line` is, records the language of the glue
that rendered the diagram's markers and the version of its marker spellings
(docs/NO_BUILTIN_SYNTAX.md, The language of a CSDF): `' CSDF-LANGUAGE python 2`. A
diagram records one at most; a global diagram and its local diagrams record one
language, if any, and the promoted diagram records it.
A `lint_disable_line`, matched as an `observe_line` is and one of `trivia`,
sits, alone or in a run of consecutive such lines and hint lines
(docs/NEXT_STATE_FUNCTIONS.md, `unchanged` and `copies`), immediately before an
edge and disables the csdflint rule it names for that edge alone
(docs/NO_BUILTIN_SYNTAX.md, Lint suppression):
`' CSDF-LINT-DISABLE self-transition-repeatable the retry is meant to repeat`.
Its `reason` is opaque text no tool interprets. The parser reads every line
starting with the marker; csdflint, not the parser, refuses with exit 2 a
rule it does not have, a missing reason, a rule repeated in one run and a
run not followed by an edge.
Comment delimiters inside a state name are ordinary text. A clause language's quotes are not the tools': a comment delimiter, `;` or ` ∧ ` inside one is read as anywhere else (` ∧ ` until the major release of docs/NO_BUILTIN_SYNTAX.md, where conjunction is a glue's construct `and`).
An event is a channel followed by its fields, in the CSP style: `c?x` receives `x`
(the environment chooses its value, from those the guard accepts) and `c!y` sends
the value of `y`, which the step already binds: a state variable before the step. An
event names each field once, so `c?x!x`, `c?x?x` and `c!x!x` are refused, naming the
event and the repeated field; a field's name is what the clauses read and what its
type is found by. A sent field ranges over nothing, and a
constant is sent through a state variable that holds it. `tau` is the internal event, and carries no fields. An event names its fields and carries
no value and no expression; anything about a value is said by the guard and the
post, which read a field by its name. Whitespace and comments around `?` and `!`
are removed, so `c ? x` is `c?x`. Composition synchronises on channels, and
`csdfpromote` matches `sync` and `constrain` by the channel, and hiding hides
channels: a hidden field is a value the `tau` chooses, which the clauses still
read by its name. Planned (docs/NEXT_STATE_FUNCTIONS.md, Hidden events keep
their origin): a hidden edge keeps the event it hid as its origin, written as a
`' CSDF-HIDDEN c?x!y` line before the edge, its fields bound by the step rather
than by an ∃ the hiding writes; the edge stays `tau` with no fields. The lines
`hidden_line`, `local_edge_line` and `annotation_line` of docs/NEXT_STATE_FUNCTIONS.md
(Hidden events keep their origin) join `trivia`
when implemented.

Identifiers are not restricted to ASCII: any Unicode letter or digit is accepted, with `_`, so a
state ID or a state variable may be written in Japanese (`承認記録' の承認者 = 操作者`).
PlantUML accepts such identifiers too, which keeps CSDF a subset of PlantUML.
`-` is not part of an identifier, so that a name followed by `-` in a clause
reads as the name and then the text (`$x-1`).

Everything a diagram names is a `name`: a state ID, a state variable, a
channel, a field, a note ID, the names in a clause, and the names in a
global diagram's directives (docs/PROMOTION.md) and a composition
expression's channels. A name is an identifier that does not start with a
digit and is none of the reserved words `true`, `false` and `null`, which
a clause reads as literals, and `any`, the type that constrains nothing;
so a name means the same wherever it is written, and a field or a variable
is never mistaken for a value or a type. A diagram
using such a name is refused, the error naming the reserved word or the
leading digit. A digit may still follow the first character (`s0`, `item2`).
A diagram read from JSON is held to the same rule. Type names (in a
variable's `varType`, a channel declaration, a `<<promote>>` title or an
∃ a glue spells) are not names and are only identifiers.

Every state variable has a type, declared on its line after `;`, and one
type in the whole diagram: two lines declaring one variable of two types
are refused, as is a line declaring none. A type is a name the environment
gives the values of (`TYPES` in a csdfirbmc checks module), `any`, or a map
type `K ⇸ V` (or `K ->> V`), a partial map from `K` to `V`, which nests to
the right (`K ⇸ L ⇸ V` is `K ⇸ (L ⇸ V)`). `any` says nothing of the
variable's values: a prover quantifies over it without a type guard, and
csdfirbmc refuses to enumerate it, so it works only where a clause gives the
value (`$n' == 0`). docs/CLAUSE_DESIGN.md gives the meaning.

The types of an event's fields are declared per channel, in a floating
note of `channel` lines: `channel put : ID.Count` declares the channel
`put` with two fields, of the types `ID` and `Count`, by position; a map
type is written in parentheses there (`channel put : (K ⇸ V)`), and
`channel stop` declares a channel with none. Every channel whose events
carry fields is declared, with the number of fields each of its events
carries; a channel without fields may be left undeclared. A field received
(`c?x`) is of its position's type; a state variable sent (`c!y`) is of the
type of its position, unless that type is `any`. `tau` is internal and
never declared. Composition refuses a channel its two sides declare apart,
and hiding binds a hidden field by its declared type, in an ∃ the glue spells.
A note holds either one `assume` line or `channel` lines, not both. A trace's event
(`csdftracechk`) may carry values where a diagram's names fields, so its
fields may start with a digit, and two of them may carry the same value
(`c!1!1`); its channel is a name.

An `assumeDecl` is PlantUML's floating note holding one `assume` line. It states
what the diagram assumes of its runs as a whole — a fairness assumption such as
"a job whose priority keeps being raised eventually completes" — which no
guard can state, because a guard is about one step. The assumption is opaque text
like a predicate; `csdflivelockfree` and `csdfrefinement` carry it as a hypothesis
of the obligation, and `csdfparallel` gives a composition the assumptions of both
sides. A note is the one PlantUML-only element the grammar admits, so that the
picture shows the assumption next to the diagram; a note for the picture alone,
a note at a side of the diagram (`note bottom`) and an anchored note
(`note left of s`) still go in a `CSDF-IGNORE` region.

A `guard` or a `post` is a *clause*: a conjunction of conjuncts joined by
` ∧ ` (U+2227 with one space on each side; from the major release, the
construct `and`, below), each an atom, text with holes,
written in whatever language its reader takes (natural language, or a formal
language a `csdfirbmc` glue reads). A construct the tools read, such as an
equality or an ∃, is an atom a glue spells as its marker
([NO_BUILTIN_SYNTAX.md](./NO_BUILTIN_SYNTAX.md)): the diagram records that
glue's language by `' CSDF-LANGUAGE NAME VERSION`. Its syntax
is in [Clauses](#clauses) below. A `guard` or `post` that is omitted has no
conjunct, and holds. The structure of a diagram reads a clause up to the `;`
or the end of the line that ends it; `\;` writes a `;` inside one, a `;`
after an odd number of the backslashes PlantUML draws ([Text as PlantUML
draws it](#text-as-plantuml-draws-it)).

At the head of a conjunct, `@` followed by a tool word of earlier releases
(`eq`, `ne`, `in`, `notin`, `update`, `frame`, `at`, `empty`, `exists`,
`inputs`) and `(` is refused, naming `csdflint -rewrite`, which writes it as
a glue's marker; any other `@` is text. A clause not formalised yet is an
atom whose holes are what it reads (README, bounded model checking).

**A post keeps what it does not name, from the major release of
docs/NO_BUILTIN_SYNTAX.md (Posts).** There a post leaves unchanged every
variable whose `$x'` it does not hold, an omitted post keeps every
variable, and a variable is left free only by the construct `any_value`. In the
same release ` ∧ ` and `${term}` are no CSDF syntax: conjunction is the
construct `and` and an entry of a map the construct `index`, both
rendered by a glue, and `?x` is a bound variable in the scope of an
`exists` marker only (any other `?` is text). Every tool that reads a
clause's structure requires a glue. `csdflint -rewrite` writes a diagram
so that it keeps its meaning.

The following symbols are ABNF core rules:

* `DQUOTE`: Double quote
* `SP`: Space
* `LF`: Line feed


Text as PlantUML draws it
-------------------------
A diagram is drawn by PlantUML, which reads the text of a label as Creole,
its markup language. CSDF reads the text as PlantUML draws it, so that what
a reader sees is what the tools read:

- Backslashes are read first. In a state name and in the label of an
  edge, `\\` is a backslash, the pairs read from the left; then, there and
  in a note, `\t` is a tab and `\~` a `~`. So `\\t` in a label is a tab,
  and `\\` in a note two backslashes. Any other backslash is a backslash.
- Then `~` before one of `" # * - . / < [ ] _` is that character, and a
  decimal character reference, `&#N;`, is the character N. `~` before any
  other character is a `~`.
- Markup is refused, since PlantUML would not draw it as written: the wiki
  markers `**`, `//`, `""`, `__`, `--` and `~~` when the same marker follows
  on the line, a link `[[ ]]`, a tag PlantUML reads (`<b>`, `<color:red>`,
  `<U+0041>`, `<&icon>`, `<<x>>` and others), a line break `\n`, `\l` or
  `\r` in a state name or a label, and at the start of a line a bullet `*`,
  a numbered item `#`, a heading `=`, an item of a tree `|_`, a table `|…|`
  or a separator (`----`, `-- x --`).
- A line ending in a backslash that no backslash is before is refused,
  since PlantUML continues it on the next line; write `&#92;`.
- In a state name no `"` is written; write it `&#34;`.

So `x ** 2 + y ** 3` is refused, as PlantUML draws ` 2 + y ` in bold, and is
written `x ~** 2 + y ** 3`; a renaming of CSPm, `P [[a <- b]]`, is written
`P ~[[a <- b]]`. The tools write a text so escaped, only where it is needed.

This holds for a state name and for each part of the label of an edge: its
event, guards and posts. The label is cut into its parts at each separator
and at each `;` PlantUML draws, unless an odd number of the backslashes
PlantUML draws is before it: that `;` is a clause's escaped `;`, as in
`f(a\;b)`. So the parts a reader sees are the parts the tools read:
`a\;b` is drawn `a\;b` and cut nowhere, and `a\\\;b` is drawn `a\;b`
and cut at its `;`. A reference to a `;` where it would end a part is
refused; write `;`. A label starts a line, where PlantUML also reads a first `~`, `#`,
`+`, `-` or `*` as the visibility of a member of a class: a post of a start
edge starting with one is written as a character reference, such as
`&#45;$x' = 1`.

It holds too for a state variable, `s : x ; T`, whose name and type
PlantUML draws in the state: the name is a name as drawn, and the type is
read as drawn. There `\~` is refused, as PlantUML draws it a `~` that
escapes nothing after it, unlike in a label.

It holds too for each part of a directive of a note: the text of an
assume, the name and types of a channel, and the event and guards of a
constrain or a sync, cut as a label is, where `\\` is two backslashes. A line of prose, which no tool reads, is kept as
written.

PlantUML draws a line whole, so a marker in one part of a line may close
in another: `s --> s : a__b ; c__d` underlines `b ; c`. Such a line is an
error, though each part alone holds no markup. A label is drawn a line
between separators each, so a marker never closes past a separator.


Types
-----

```go
package example

type ID string
type StateID ID
type Event string
type Var ID

type StateVar struct {
	Name Var
	Type string
}

type Diagram struct {
	Name      string
	States    map[StateID]State
	StartEdge StartEdge
	Edges     []Edge
	EndEdges  []EndEdge
	Channels  []ChannelDecl
}

type State struct {
	ID   StateID
	Name string
	Vars []StateVar
}

type StartEdge struct {
	Dst  StateID
	Post string
}

type Edge struct {
	Src   StateID
	Dst   StateID
	Event Event
	Guard string
	Post  string
}

type EndEdge struct {
	Src   StateID
	Guard string
}

type Assumption struct {
	ID   string
	Text string
}

type ChannelDecl struct {
	Name   string
	Fields []string
}
```


Semantics
---------
| Syntax Element                             | Corresponding Type | Meaning                                                                                                                                                                  |
|:-------------------------------------------|:-------------------|:-------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `diagram`                                  | `Diagram`          | Represents a declaration of a state transition model.                                                                                                                    |
| `diagramName`                              | `string`           | Optional PlantUML diagram name written on the `@startuml` line. Any text up to the end of the line is accepted, quoted or not, and comment delimiters within it are plain text. Leading and trailing whitespace is removed. It carries no meaning, but it is retained so that printing a parsed diagram reproduces it. |
| `stateDecl`                                | `State`            | Represents a state declaration. Every state an edge names is declared: a diagram whose edge, start edge or end edge names a state it does not declare is refused when it is read, as is one breaking any other rule of a diagram (`core.Diagram.WellFormed`). |
| `stateVarDecl`                             | `StateVar`         | Represents a state variable name and its type.                                                                                                                             |
| `startEdgeDecl`                            | `StartEdge`        | Represents a declaration of transition to the initial state.                                                                                                             |
| `edgeDecl`                                 | `Edge`             | Represents a declaration of a directed edge. A diagram writing two edges alike, of one source, target, event, guard and post as written, is refused, naming both: an edge twice means what it does once (P □ P = P). Alike is as written, not as meant: two guards equal in meaning but written apart, even alpha-equal, are two edges. An end edge is its source alone, so two end edges from one state are two edges alike. A tool building a diagram (hiding, composing, writing an end edge beside other edges as a `tau` edge) merges the edges it makes alike into one, drawn where each was. |
| `endEdgeDecl`                              | `EndEdge`          | Represents a declaration of transition to the end state. It leaves a state with no other edge out, and a diagram whose end edge leaves a state with one is refused: a state that can terminate may refuse every other event (docs/CLAUSE_DESIGN.md), so a step to termination beside other edges is written as a `tau` edge to a state of its own. It has no guard, and a diagram whose end edge has one is refused: the guards of the edges into its state say when it terminates (docs/CLAUSE_DESIGN.md). |
| `assumeDecl`                               | `Assumption`       | Represents an assumption about the runs of the diagram as a whole, written as a floating note holding one `assume` line. `noteID` names it; `assumption` is its natural-language text. |
| `stateName`                                | `string`           | State name. Represents a string with leading and trailing double quotes removed and escapes resolved.                                                                    |
| `escape_backslash`                         | `rune`             | Represents `\`.                                                                                                                                                          |
| `stateID`                                  | `StateID`          | Represents an ID string.                                                                                                                                                 |
| `var`                                      | `Var`              | Represents a variable name.                                                                                                                                              |
| `varType`                                  | `string`           | Represents the state variable's type (`type`). Leading and trailing whitespace is removed.                                                                                |
| `channelsDecl`                             | `[]ChannelDecl`    | Declares channels, each `channelDecl` one: its name and the type of each of its fields, by position.                                                                     |
| `event`                                    | `Event`            | An event: a channel and its `?` (received) and `!` (sent) fields, written without whitespace. `Event.Channel` and `Event.Fields` take it apart, and the syntax tree writes them as `channel` and `fields` next to its `text`. When it is exactly `tau`, it is an internal transition. |
| `guard`                                    | `string`           | Represents a natural language expression of guard conditions.                                                                                                            |
| `post`                                     | `string`           | Represents a natural language expression of post-conditions.                                                                                                             |
| `id`                                       | `string`           | Represents an ID string.                                                                                                                                                 |
| `trivia`                                   | N/A                | Whitespace and comments accepted between declarations.                                                                                                                   |
| `inlineTrivia`                             | N/A                | Horizontal whitespace and block comments accepted inside declarations.                                                                                                  |
| `line_comment`                             | N/A                | PlantUML line comment beginning with `'`. The syntax tree keeps it; it means nothing.                                                                                                 |
| `ignore_region`                            | N/A                | Non-interpreted region delimited by `CSDF-IGNORE-BEGIN`/`CSDF-IGNORE-END` line comments, holding PlantUML-only directives. The syntax tree keeps its lines as written; they mean nothing.                  |
| `observe_line`                             | `Observe`          | An observation the diagram declares: a view of states (`observe_view`, its name and states) or a state variable (`var`). |
| `block_comment`                            | N/A                | PlantUML block comment delimited by `/'` and `'/`. The syntax tree keeps it; it means nothing.                                                                                         |
| `unicode_char_except_dquote_and_backslash` | `rune`             | Represents Unicode characters except double quotes and backslashes.                                                                                                      |
| `unicode_char_except_semicolon`            | `rune`             | Represents Unicode characters except semicolons.                                                                                                                         |


Clauses
-------
The surface syntax of the clause representation in `csdf/clause`, which
follows `docs/CLAUSE_DESIGN.md`: every tool reads guards and posts by it.

```abnf
clause   = [conjunct *(" ∧ " conjunct)]
conjunct = atom                             ; not "@" tool word "(" (see above)
atom     = 1*(text / "$" holeName ["'"])  ; "${" term "}" is refused, naming csdflint -rewrite
term     = literal
         / name ["'"] *("[" term "]" / "." name) ["'"]
         / name "(" [term *(", " term)] ")" ; an environment function
name     = <name, as in the diagram grammar above>
literal  = <a JSON value (RFC 8259) other than null>
holeName = (unicode_letter / "_") *(unicode_letter / unicode_digit / "_")
```

- A literal is a JSON value: an integer (`0`, `-7`, of any size), a float
  (a number with a point or an exponent: `1.0`, `1e2`), a string
  (`"在庫"`, with JSON's escapes), `true`, `false`, an array (`[1, "a"]`,
  ordered) or an object (`{"a": 1}`, a record from string keys). `null` is
  no value. A float is an IEEE 754 binary64: it is rounded to the nearest
  one, and one beyond the largest (`1e400`) and NaN or the infinities,
  which JSON cannot write, are refused. Negative zero (`-0.0`, `-0e5`, or a
  negative number rounded to zero) is read as `0.0`, and `-0` as `0`.
- Literals are equal when they are the same value: `1` and `1.0` are two
  values, an integer and a float, and `"1"` and `true` are neither; two
  floats are equal when they are the same number. An object's key order and
  the spaces in an array or object do not matter. The tools print a literal
  in its canonical form: no spaces, an object's keys sorted, a float
  shortest with a point or an exponent, and a string with its characters as
  they are but `"`, `\`, control characters, `;` (written `\u003b`, since it
  ends a clause on an edge) and `/` (written `\/`, since `/'` begins a comment).
- A literal has no value after the step and is no path: `0'`, `{"a": 1}.a`
  and `[1][0]` are refused. A literal may be a key (`m["k"]`) or an argument
  (`f(1)`); a hole holding one, `${[1, 2]}`, is refused.
- `true`, `false` and `null` are reserved, and a name does not start with a
  digit, so `0` in a term is the integer 0. A clause using one
  as a variable, a field, a function or a bound name is refused.
- A free name must be bound: before the step a state variable of the source
  or a field of the event, after it (primed) a state variable of the target.
  A name nothing binds is refused, never read as a parameter.

- A `$name` hole ends where its name ends (`id`): whatever follows, `[`,
  `.`, `-` or anything else, is the atom's language. One space after a
  hole belongs to the hole when the next character
  could continue a name or is another space, so `$在庫 が`
  reads the hole `在庫` and the text `が`, and `$x  が` the text ` が`.
- `${term}`, which held any term, for indexing, fields, environment
  functions and literals (`${[1, 2]}`), is refused from the major release
  of docs/NO_BUILTIN_SYNTAX.md, naming csdflint -rewrite, which alone reads
  it and writes it as the glue's `index`, `field` or `let`, an environment
  function as the language's call; a literal hole it refuses, to be
  written by hand. Until then, it held them. A trailing `'` primes the
  variable the path starts from: `${m[k].f'}` is the entry at `k` of `m`
  after the step. An environment function has no value after the step.
- Only the variable a term starts from may be primed. A key, `m[k']`, or an
  argument of an environment function, `f(x')`, read after the step is
  refused when the atom is given to a glue: an argument is a value before
  the step or after it, never a mix.
- A glue receives the space that ended a hole back in the text after it,
  when that text goes on with a character that could continue a name, so
  that its own reading of the hole does not run into the text.
- `$` not followed by a letter or `_` is text, so `$100` is text; `${`
  opens the refused `${term}`.
- A text starting a conjunct with `@`, a tool word and `(` is written with
  `\(` for that parenthesis, as the tools print it.
- An ∃ (the `exists` marker of a glue) binds a name, ranging over a type,
  in its body; the innermost binder of a name wins, and a bound variable has
  no value after the step. Authors write it for a choice the system makes
  nondeterministically, letting a variable take any value of the type; tools
  write it when hiding binds a field or promotion chains two moves.
- The `any_value` marker of a glue (`csdfbuiltin.AnyValue($x', "T")` in Go,
  `{|$x' は<|T|>型の任意の値|}` in ja) says the variable `x` takes any value
  of the type `T` after the step; csdfirbmc refuses it over a type whose
  values it cannot list, or of which TYPES gives a sample.
- The name an author binds is a name (not a reserved word, not starting
  with a digit), apart from every name the clause could otherwise read: a
  state variable of the source or the target, a field of the event, an ID of
  a sync, an environment function a clause of the diagram applies (in a
global diagram, every variable of any mode), and the
  name of an enclosing ∃, which it would shadow. A binder taking one
  is refused, so no name is read as two things. A tool's binder is held to
  none of this: its name is only a hint, chosen apart when printed.
  csdfirbmc enumerates the bound variable over the values `TYPES` gives `T`,
  and refuses `T = any`, which has none to enumerate.
- A clause that reads an entry a map does not have, `m[x]` with `x` not in
  the domain of `m`, is false.
- In text, `\` before one of `$ ∧ ; \ ( )` is that character, and before
  anything else, `@` among them, is itself.
- A variable bound by an ∃ is a de Bruijn index inside the tools. The
  tools print it with the name the tool that made it gave (its hint), unless
  that name is free in the clause or bound by an enclosing ∃; then
  with the least `name2`, `name3`, … that is neither (`name_2` after a name
  ending in a digit). A hint that is no identifier is an error, never
  replaced.
- Printing and parsing back gives the same clause: the tools write
  `${name}` where `$name` would read differently (before a space and a
  character that could continue a name, or before a `'` that is text), one
  space between `$name` and a character that could continue a name (a
  letter, a digit or `_`), and a backslash before what would otherwise be
  syntax.


Diagrams of formulas (draft)
----------------------------
**Draft for v3.0.0 (#76); read by `csdf/coreio`, which no tool calls yet.**

A diagram whose clauses are in the syntax above has the structure of the
grammar at the top of this document: states, their variables, a start edge,
edges and end edges. Each guard and post is a clause. A clause written by
an author may hold an ∃, binding names apart from the diagram's
(`coreio.ReadAuthored`); one written by a tool is read without that check
(`coreio.Read`). The types of the variables and the channel notes are
read as above, and what they leave out or contradict is refused.

A global diagram that promotes families is written as:

```
@startuml
' CSDF-LANGUAGE python 2
state "稼働中" as running {
  state "locations : (l : 場所ID) ⇸ Location" as runningLocations <<promote>> {
    !include local/LOCATION.puml
  }
  state "shipments : (s : 出荷ID) ⇸ Shipment" as runningShipments <<promote>> {
    !include local/SHIPMENT.puml
  }
}
[*] --> running

note as move
  sync MOVE : shipments(s).SHIP, locations(from).DEPART, locations(to).ARRIVE ; csdfbuiltin.let($在庫 > 1, $在庫, csdfbuiltin.field(csdfbuiltin.index($locations, $from), "在庫"))
end note
@enduml
```

- A composite state holds a `<<promote>>` block per family, titled
  `map : (ID : Key) ⇸ Type` (or `->>`) as in docs/PROMOTION.md: the map that
  holds the instances, the name of an instance's ID, the type of the IDs, and
  the type of one instance; the map is of the type `Key ⇸ Type`. A title
  `map : ID ⇸ Type`, which gives the IDs no type, is refused with the form to
  write. The block includes the family's local diagram, read relative to the
  global file. The composite state may declare the maps it holds, as
  `running : receipts ; ReceiptId ⇸ Receipt`, of the type the block gives. Its states are the modes
  below, and its edges are the start edge and the hand-written edges between
  modes.
- A local diagram keeps the contract of docs/PROMOTION.md: its start state
  means that the instance does not exist, an edge out of it creates an
  instance and an edge into it deletes one.
- A note, floating, at a side of the diagram or anchored to a block, whose first line is a directive
  holds that one directive; the lines after it are prose. A note whose first
  line is no directive is for the picture and is skipped. The directive is:
  - `sync EVENT : target, … [; clause]` — the instances that take EVENT
    together. A target is `map(id)`, which takes the local event named
    EVENT, or `map(id).event`, which takes `event`; two targets of one map
    bind two instances, whose IDs the expansion says differ. The clause after
    `;` is the sync's guard: it reads the maps and the targets' IDs, and
    what it reads of a bound instance is carried by the event, as far as
    the instance's local diagram observes it.
- A local diagram's `CSDF-OBSERVE` lines declare what the clauses of the
  global diagram may read of its instances (docs/PROMOTION.md,
  Observations); a local diagram with none observes a view of each
  state, named after it, and every variable. The `at` construct names declared views,
  `m[k].x` a declared variable, and `m[k]` is read only when every
  variable of the local diagram is declared.
- `CSDF-IGNORE` regions, `'` comments and preprocessor lines such as
  `!define` are for the picture and are skipped.
- A second `sync` of one event, a second block of one map, and
  `!include_many` or `!includesub` are refused.

- `constrain EVENT ; guard` is read as docs/PROMOTION.md says: its guard
  is conjoined onto every generated edge matching the event in channel and
  field directions, and may read any map.

- Several global states are modes. A mode holds the maps it declares
  (`mode : map ; …`) or has a `<<promote>>` block for, and every mode holds
  every family's map. Exactly one block of a map includes its local diagram;
  the others are bodyless. A mode holding a map without a block for it has
  the family frozen there.
- A mode may declare variables that are no family's map (`mode : v ; T`,
  inside a composite mode or under a plain one): the controller's own
  variables, each of its type, one in every mode. A floating note of
  `channel` lines declares the channels of the hand-written edges, as in a
  diagram; a channel with fields is declared.
- A hand-written edge between modes, `src --> dst : EVENT?f… ; guard ; post`,
  reads the maps as they are, its source's controller variables and its own
  received fields; its post writes its target's controller variables, and
  primes a map only as its frame `m' = m`, which promotion writes if left
  out (from the major release of docs/NO_BUILTIN_SYNTAX.md, Controller
  posts, it primes no map). It has no `!` field and no primed read in its guard, and it is not on
  a channel that a generated edge of the global diagram carries. There is
  no end edge.
- The post of the global start edge says the `empty` construct of maps, which start
  empty anyway, and gives the start mode's controller variables their
  values; any other post is refused (from the major release of
  docs/NO_BUILTIN_SYNTAX.md, Controller posts, it primes no map).
- A floating `assume` note is carried into the expansion; an anchored one is
  refused.

`csdfpromote` reads a global diagram with this reader and prints the
expansion core.Promote gives, glossed by `-template` ([PROMOTION.md](./PROMOTION.md)).


Global Diagram Format
---------------------
The grammar above is what every tool reads. `csdfpromote` reads an upper-compatible
one on top of it, in which a diagram may also declare a promotion. The directives
are spelled in PlantUML's own syntax, so that a hand-written global diagram still
renders; `csdfpromote` lifts them out and prints a diagram of the grammar above.
Refer to PROMOTION.md for what they mean.

```abnf
globalDiagram   = "@startuml" inlineTrivia 0*1(diagramName) LF trivia
                  *((stateDecl / compositeState / preprocessorLine / noteBlock) trivia)
                  startEdgeDecl trivia
                  *((edgeDecl / endEdgeDecl / noteBlock / preprocessorLine) trivia)
                  "@enduml" LF

compositeState  = "state" inlineSeparator stateName inlineSeparator "as" inlineSeparator stateID
                  inlineTrivia "{" LF trivia
                  *((stateVarDecl / promoteBlock / preprocessorLine) trivia)
                  "}" LF

promoteBlock    = "state" inlineSeparator promoteTitle inlineSeparator "as" inlineSeparator stateID
                  inlineSeparator "<<promote>>"
                  0*1(inlineTrivia "{" LF trivia includeLine trivia "}") inlineTrivia LF
promoteTitle    = DQUOTE var inlineTrivia ":" inlineTrivia "(" inlineTrivia param inlineTrivia ":" inlineTrivia type inlineTrivia ")" inlineTrivia ("⇸" / "->>") inlineTrivia type DQUOTE
includeLine     = "!include" inlineSeparator path inlineTrivia LF

noteBlock       = "note" inlineSeparator ("as" inlineSeparator noteID / noteAnchor / noteSide) inlineTrivia LF
                  *(noteLine LF)
                  inlineTrivia "end" inlineSeparator "note" inlineTrivia LF
noteAnchor      = noteSide inlineSeparator "of" inlineSeparator stateID
noteSide        = "left" / "right" / "top" / "bottom"
noteLine        = *unicode_char_except_LF
noteID          = name

syncBody        = "sync" inlineSeparator eventName inlineTrivia ":" inlineTrivia mapRef *(inlineTrivia "," inlineTrivia mapRef)
constrainBody   = "constrain" inlineSeparator event inlineTrivia ";" inlineTrivia guard
mapRef          = var inlineTrivia "(" inlineTrivia param inlineTrivia ")"

preprocessorLine = "!" *unicode_char_except_LF LF
path            = 1*(unicode_char_except_space) / DQUOTE 1*(unicode_char_except_dquote) DQUOTE
param           = name
eventName       = channel
```

| Syntax Element     | Corresponding Type | Meaning                                                                                                                                                                                 |
|:-------------------|:-------------------|:------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `globalDiagram`    | `GlobalDiagram`    | A diagram together with the directives lifted out of it. What is left is a `Diagram` of the grammar above, with the composite states flattened into ordinary ones.                        |
| `compositeState`   | `State`            | An ordinary state whose braces hold its state variables and the `<<promote>>` blocks of the families that move in it. Nesting anything else is an error.                                   |
| `promoteBlock`     | `Promote`          | One family of instances. The title names the map, the parameter the instance ID is written as with the type of the IDs, and the type of one instance; the alias is a PlantUML identifier and carries no meaning. A block with no body only says that the family moves in that state too. |
| `includeLine`      | `string`           | The local diagram of the family. Exactly one block per map carries it.                                                                                                                    |
| `noteBlock`        | `Sync`/`Constrain` | A directive when its first non-empty line starts with `sync` or `constrain`; a note for the reader otherwise, and then discarded.                                                          |
| `noteAnchor`       | `Anchor`           | The block the note points at, which is drawn as a line. A floating `note as <id>` points at nothing: PlantUML's state diagrams have no `<id> .. <state>` link.                              |
| `noteSide`         | N/A                | The side the note is drawn on: of the block of a `noteAnchor`, or of the diagram for a note with no `of` (`note bottom`), which is read as an anchored note is.                          |
| `preprocessorLine` | N/A                | A PlantUML preprocessor line such as `!define` or `!ifndef`. The syntax tree keeps it as written; `csdfpromote` discards it, and it is how a local diagram hides its PlantUML-only lines when it is included.                              |

A plain diagram that is an expansion holds what its families are
(docs/PROMOTION.md, Output): a state whose braces hold its variables and a
`<<family>>` block per family, titled as the `<<promote>>` block it comes
from; one block of each map holds the local states, their variables, the
start edge into the state that is absence and the `CSDF-OBSERVE` lines of
its local diagram, and nothing else. It is no directive and expands
nothing.

What this grammar has and the plain one does not (a preprocessor line, a
state with a stereotype or a block, a note) is what `csdf.Plain` hints at
promotion for when it refuses it in a global diagram (`isGlobalSyntax` in
`csdf/plain.go`); a change to either grammar changes that list.

The Syntax Tree as JSON
-----------------------
`csdfparse` prints the concrete syntax tree of a diagram, plain or global
(`csdf.Parse`, `cst.SyntaxTree`), as one JSON object. It says what is
written and nothing of what it means: no directive is expanded, no
`!include` resolved (`csdfcstinclude` resolves them, and prints such a tree
again), and no clause turned into a formula. Every element of
the source is kept in the order written; whitespace is not. Each node has a
`line` and a `col`, 1-based, the column counted in Unicode code points,
where it starts, and a body lists its elements in that order: a comment
written inside a line comes after the element of that line.

The object is `{"kind": "csdf-syntax-tree", "version": 6, "path", "name",
"line", "col", "body"}`. `path` is the file the source was read from, left
out for standard input; `name` is the rest of the `@startuml` line; `body`
is the list of elements. Each element has a `kind`:

| `kind`       | Fields                                   | Source                                                                                                  |
|:-------------|:-----------------------------------------|:--------------------------------------------------------------------------------------------------------|
| `comment`    | `text`, `block`                          | `' text`, or `/' text '/` when `block` is true.                                                         |
| `pragma`     | `name`, `arg`, `tree`                    | `!name arg`, such as `!include local/A.puml` (`arg` is the path as written) or `!define PROMOTED`. `tree` is left out until `csdfcstinclude` resolves the `!include`: then it is the syntax tree of the file named, an object of this same shape whose `path` is the file read. |
| `ignore`     | `lines`                                  | A CSDF-IGNORE region: the lines between its markers, as written.                                        |
| `observe`    | `name`, `view`, `states`                 | A CSDF-OBSERVE line: a view of `states` when `view` is true, else a state variable.                      |
| `representations` | `names`                             | A CSDF-REPRESENTATIONS line: the representations the diagram declares, in order. |
| `inputs`     | `representation`, `body_col`, `channel`, `function`, `positions` | A CSDF-INPUTS line: the input function `function` of the received fields at `positions`, from 1, of the edges on `channel`; removed with S7′ (docs/NEXT_STATE_FUNCTIONS.md, Input functions). |
| `unchanged`  | `representation`, `body_col`, `text`     | A CSDF-HINT-UNCHANGED line: its body as written (docs/NEXT_STATE_FUNCTIONS.md). |
| `copies`     | `representation`, `body_col`, `text`     | A CSDF-HINT-COPIES line: its body as written (docs/NEXT_STATE_FUNCTIONS.md). |
| `reads`      | `representation`, `body_col`, `text`     | A CSDF-HINT-READS line: its body as written (docs/NEXT_STATE_FUNCTIONS.md). |
| `post_mode`  | `representation`, `body_col`, `mode`     | A CSDF-POST-MODE line: the post mode the diagram is in, written by hand or by a tool, which writes it as the line before `@enduml` (docs/DIRECTIVES.md, docs/NEXT_STATE_FUNCTIONS.md). |
| `language`   | `representation`, `body_col`, `name`, `version` | A CSDF-LANGUAGE line: the language and the marker version the diagram records (docs/NO_BUILTIN_SYNTAX.md). |
| `lint_disable` | `rule`, `reason`                       | A CSDF-LINT-DISABLE line: the csdflint rule it disables on the edge after its run of such lines and hint lines and its reason, each `""` when not written (docs/NO_BUILTIN_SYNTAX.md, Lint suppression). |
| `state`      | `id`, `label`, `stereotype`, `body`      | `state "label" as id`, with `<<stereotype>>` if written, and `body`, the elements of its `{ … }` block, if it has one. |
| `state_var`  | `end_line`, `state`, `name`, `name_pos`, `type` | `state : name ; type`; `name_pos` is `{"line", "col"}`, where `name` is written; `type` is left out when not written. |
| `start_edge` | `end_line`, `dst`, `segments`            | `[*] --> dst : post \n post …`; `segments` is its posts, in the order written, `[]` when none is written. |
| `edge`       | `src`, `dst`, `event`, `segments`, `end_line` | `src --> dst : event ; guard ; post \n ; guard ; post …`; `segments` is its segments, each `{"line", "col", "guard", "post"}`, in the order written, `[]` when no clause is written. |
| `end_edge`   | `end_line`, `src`, `segments`            | `src --> [*] : guard \n guard …`; `segments` is its guards, in the order written, `[]` when none is written; csdf.Plain refuses an end edge with a guard (docs/CLAUSE_DESIGN.md). |
| `note`       | `id`, or `side` and `of`, `lines`        | `note as id`, `note side` (with no `of`), or `note side of of`, and its lines up to `end note`, blank ones left out and line comments among them where written. |

An `event` is `{"line", "col", "text", "channel", "fields"}`, each field
`{"dir": "?" | "!", "name"}`. The `end_line` of an edge or a `state_var` is
the line it ends on: its own, unless a block comment in it continues onto
later lines. The `representation` of an `inputs`,
`post_mode`, `language`, `unchanged` or `copies` is the representation the
line names, `""` when it names none, and its `body_col` the column its body
starts at, after the representation. A `guard` or `post` is `null` when it is not
written, and otherwise a clause, `{"line", "col", "text", "conjuncts"}`:
`text` as written, and `conjuncts` its syntax tree (Clauses), each node with
a `kind` and its `offset` into `text`, in code points:

| `kind`    | Fields                     | Source                                                                    |
|:----------|:---------------------------|:--------------------------------------------------------------------------|
| `atom`    | `parts`                    | Text and holes; a part is `{"kind": "text", "text"}` or a `hole`.          |
| `hole`    | `braced`, `term`           | `$name` or `$name'` (`braced` false), or, in a tree of the grammar of step 2 only, `${term}`. |
| `exists`  | `name`, `type`, `body`     | In a tree of the grammar of step 2 (NO_BUILTIN_SYNTAX.md) only: `@exists(name : type) (body)`, the name and type as written. |
| `builtin` | `op`, `args`, `states`, `function`, `inputs` | In a tree of the grammar of step 2 only: `@op(args, states)`; for `@inputs(function | inputs | fields)`, `function`, and `inputs` how many of `args`, from the first, are its inputs, until `@inputs` is removed with S7′. |
| `var`     | `name`, `primed`           | A variable by the name written, primed when a prime follows the name.     |
| `lit`     | `text`                     | A literal as written.                                                     |
| `index`   | `map`, `key`               | `map[key]`.                                                               |
| `field`   | `of`, `name`               | `of.name`.                                                                |
| `app`     | `fn`, `args`               | `fn(args)`.                                                               |
| `prime`   | `of`                       | A path with a prime after it, `m[k].f'`.                                  |

A line of a note is an element too. When the first line of the note opens a
directive, each line is read as one, or as prose; otherwise every line is
prose:

| `kind`      | Fields                     | Source                                                                  |
|:------------|:---------------------------|:------------------------------------------------------------------------|
| `assume`    | `segments`, `end_line`     | `assume text \n text …`; `segments` is its texts, in the order written. |
| `channel`   | `name`, `fields`           | `channel name : T1.T2`, each type as written.                           |
| `sync`      | `event`, `targets`, `segments`, `end_line`| `sync event : map(id).event, … ; guard \n ; guard …`, each target `{"map", "id", "event"}`, `event` left out when not written; `segments` is its guards, `null` for one not written, `[]` when no `;` is written. |
| `constrain` | `event`, `segments`, `end_line` | `constrain event ; guard \n ; guard …`; `segments` as a sync's.        |
| `text`      | `text`                     | Any other line.                                                         |

The tree is not the diagram the tools evaluate. That is `core.DiagramDoc`,
which `csdfpromote -format json` writes (README.md).
