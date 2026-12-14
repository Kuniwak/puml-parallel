# Model

> This document has a Japanese version, [`MODEL_ja.md`](MODEL_ja.md). When you change either, change the other to match.

A model is a state transition model whose labels are triples of an event, a guard, and a postcondition.
A state transition model has a finite mode for bounded model checking and animation, and an infinite mode for theorem proving.

A model consists of the following components; the user compiles it with each programming language's implementation and uses it in combination with a driver (a type parameter means a type the model does not fix: `'s` is a state, `'t` is a type, and `'v` is a value):

| Component        | Description                                                                                                                                                  | Finite mode                              | Infinite mode                             | Soundness condition                                   |
|:----------------:|:------------------------------------------------------------------------------------------------------------------------------------------------------------:|:----------------------------------------:|:-----------------------------------------:|:-----------------------------------------------------:|
| Initializer      | A function that gives the initial states.                                                                                                                    | `init_finite: 's list`                   | `init_infinite: 's set`                   | `set init_finite ⊆ init_infinite`                    |
| Transitioner     | A function that gives the transition relation.                                                                                                               | `trans_finite: 's => (event * 's) list`  | `trans_infinite: 's => (event * 's) set`  | `∀s. set (trans_finite s) ⊆ trans_infinite s`       |
| Input            | A function that gives the received parameters of a channel. In finite mode it may sample.                                                                    | `input_finite: 's => channel => 'v list` | `input_infinite: 's => channel => 'v set` | `∀s c. set (input_finite s c) ⊆ input_infinite s c` |
| Value enumerator | The set of values assumed when the state variables satisfying a postcondition are nondeterministic. In finite mode it may sample.                            | `values_finite: 't => 'v list`           | `values_infinite: 't => 'v set`           | `∀t. set (values_finite t) ⊆ values_infinite t`     |

The soundness conditions must be actually provable in an implementation that handles infinite mode (typically a theorem prover).
The soundness conditions also require every component to be pure and exception-free.
The CSDF compiler and the user must define the components so that they satisfy the soundness conditions.
If a component is unsound, the behavior of the model is undefined.

Sampling in finite mode is done only by the input and the value enumerator.
That is, if the input and the value enumerator return the same values as in infinite mode, the initializer and the transitioner of finite mode must give the same meaning as in infinite mode.
The input and the value enumerator are called only when the initializer and the transitioner choose values.
The behavior of the model when a guard or a postcondition calls the input or the value enumerator is undefined.

A safety violation found in finite mode is also a violation in infinite mode.
On the other hand, a deadlock or a liveness violation found in finite mode can be a false positive because of values thinned out by sampling.
This is accepted (because investigating the cause of a found violation reveals it at once).

The finite predicate mode (POST-MODE) is abolished, and the modes are unified into finite mode and infinite mode.


## Internal representation

```typescript
type ModelVersion = number;

type Lang = string;
type Repr<T> = T[]; // Values per representation, in the same order as the Model's langs

type StateID = string;

type StateVarName = string;

type State = {
  "name": string;
  "parent": StateID | undefined; // The enclosing state. undefined for the outermost state
  "vars": { [name in StateVarName]: Repr<string> };
};

type EventID = string;

type ChannelID = string;

type Channel = {
  "name": ChannelID;
  "param_type": Repr<string>;
};

type Event = {"type": "EVENT"; "name": EventID}
           | {"type": "TAU"; "original": Event | PromotedTau | undefined} // A tau written in the diagram has no original
           | {"type": "TICK"}
           | {"type": "CHAN"; "name": ChannelID; "literal": Repr<string>}
           | {"type": "RECV"; "name": ChannelID; "free_ident": Repr<string>}
           | {"type": "SEND"; "name": ChannelID; "bound_ident": Repr<string>}

type PromotedTau = { // A tau arising from a tau of a local diagram in a Promotion. It keeps which instance of which Promotion moved
  "type": "PROMOTED_TAU";
  "promote": StateID; // The promote state
  "original": Event; // The tau of the local diagram
};

type Hints = { // Hints the user declared. The tools do not check their correctness
  "reads": StateVarName[] | undefined; // The pre-state variables the guard and the postcondition read. undefined if not declared
  "writes": StateVarName[] | undefined; // The post-state variables the postcondition writes. undefined if not declared
};

type Edge = {
    "type": "EDGE";
    "src": StateID;
    "dst": StateID;
    "event": Event;
    "guard": Repr<string>;
    "post": Repr<string>;
    "hints": Hints;
};

type StartEdge = {
    "type": "START_EDGE";
    "dst": StateID;
    "post": Repr<string>;
};

type EndEdge = {
    "type": "END_EDGE";
    "src": StateID;
    "event": {"type": "TICK"};
};

type LocalStartEdge = { // An edge that creates an instance of a local diagram
    "type": "LOCAL_START_EDGE";
    "dst": StateID;
    "event": Event;
    "guard": Repr<string>;
    "post": Repr<string>;
};

type LocalEndEdge = { // An edge that deletes an instance of a local diagram
    "type": "LOCAL_END_EDGE";
    "src": StateID;
    "event": Event;
    "guard": Repr<string>;
};

type CSDFText = string;

type Promote = {
  "parent": StateID; // The state enclosing the promote state
  "dict": StateVarName; // The state variable of the dictionary holding the items
  "id_param": Repr<string>; // The name of the parameter that writes an item's ID
  "id_type": Repr<string>;
  "item_type": Repr<string>;
  "model": LocalModel | undefined; // The model of the local diagram. undefined for a promote state without !include
};

type Model = {
  "version": ModelVersion;
  "langs": Lang[];
  "states": {
    [id in StateID]: State;
  };
  "channels": {
    [id in ChannelID]: Channel;
  };

  "start_edge": StartEdge;
  "edges": Edge[];
  "end_edges": EndEdge[];

  "promotes": {
    [id in StateID]: Promote; // Per ID of a promote state
  };

  "raw": CSDFText;
};

type LocalModel = { // The model of a local diagram brought in by a Promotion's !include
  "states": {
    [id in StateID]: State;
  };
  "channels": {
    [id in ChannelID]: Channel;
  };
  "start_edges": LocalStartEdge[];
  "edges": Edge[];
  "end_edges": LocalEndEdge[];
  "promotes": {
    [id in StateID]: Promote;
  };
};
```


## Information for state space reduction

The hints `reads` and `writes` of an edge are used by the bounded model checking driver to reduce the state space (partial order reduction, cone of influence).
`reads` is the pre-state variables the guard and the postcondition read.
`writes` is the post-state variables the postcondition writes.

The user declares `reads` and `writes` with the edge annotations `CSDF-HINT-READS` and `CSDF-HINT-WRITES`.
The tools do not derive `reads` and `writes` from the guard or the postcondition, and do not check whether the declarations are correct.
An error in a declaration is the user's responsibility, and the result of a reduction under a wrong declaration is not guaranteed.
When there is an edge without a declaration, the driver does not perform the reductions that need it.
The symmetric types used for symmetry reduction are declared in DEFS.


## User extension file (DEFS)

A user extension file is a file that provides user-defined types and user-defined constants (including functions).
This file is defined by the user (the tools may provide a template).
The user extension file meets all of the following needs:

* Referring to a user-defined type in the type of a state variable on the model
* Referring to a user-defined constant in a guard, a postcondition, or a transition function
* Defining an input
* Defining a value enumerator
* Serializing a value on the model to JSON
* Deserializing JSON to a value on the model
* Defining a property (monitor) checked by bounded model checking

The tools and the language glue refer to definitions in DEFS by name.
A name is determined by attaching a prefix to a channel name or a type name (`<c>` is the channel name and `<T>` the type name, written as is):
The prefix separates the first character of the channel name or the type name from the rules of the language (characters not allowed at the start, and Go's distinction between exported and unexported).

| Definition       | Python                 | Go                          |
|:----------------:|:----------------------:|:---------------------------:|
| Input            | `input_<c>`            | `Input<c>`                  |
| Value enumerator | `values_<T>`           | `Values<T>`                 |
| serialize        | `to_json_<T>`          | `ToJSON<T>`                 |
| deserialize      | `from_json_<T>`        | `FromJSON<T>`               |

The conventions for the language of a theorem prover are defined by its language glue.
emit generates serialize and deserialize for the CSDF built-in types and for the language types that correspond to JSON value types (boolean, integer, string, array, null).
Because JSON numbers are too coarse, only integers are covered.
The user can override them by writing a definition with the same name in DEFS.

serialize and deserialize must satisfy the following.
For any value `v`, the value obtained by serializing `v` and then deserializing it equals `v`.
The values obtained by deserializing two JSON texts that are equal as JSON are equal.
Here the equality of values is the language's structural equality (deep equal), and the equality of JSON is structural equality that ignores the order of object keys.


## Types

The types of states and events (which state variables each state has, which events the diagram has, and which type of value each channel carries) are generated from the diagram and included in the generated code.
The type of the value a channel carries is declared in a note of the diagram.
The types of state variables and values themselves are only referred to by the type names written in the diagram, and are not generated.
The referent is a user-defined type in DEFS, a built-in type of the language, or a CSDF built-in type (such as `tuple`).
The glue decides how to represent the generated types.
Type checking is left to the language implementation.
When the types of the diagram and DEFS do not match, the build of the model alone or of the model combined with a driver fails.


## Events

An event carries at most one value (following Hoare's CSP).
Mixing sending and receiving (CSPm's `c?x!y`) is not supported.
This is because, in the following grammar rule, literals that differ by language can appear, so literals are cut out by the simplest possible rule and their parsing is left to the glue.

```
Event ::= tau | EventName | ChannelName.Literal | ChannelName?Identifier | ChannelName!BoundName
```

`tau` is an internal event and carries no value.
Internal choice and timeouts are written with `tau` edges.

To carry multiple values, they are combined into one value with a CSDF built-in type such as `tuple`.

A `c` that carries no value is called an event.
It is called a channel only for `c.x`, `c!x`, and `c?y`.

A literal is a literal of the target language.
Therefore, for example, `c.1` and `c."1"` differ in many languages.

`?` is receiving, so it takes only a free variable.
Its range is given by the input.
The guard and the postcondition can read the received value (`{ s −c.v→ s' | v ∈ inputs(s, c) ∧ G[x:=v] ∧ R[x:=v] }`).
Therefore the glue rejects `c?$x`.
To restrict the received value to `$x`, write `c!$x`.

`!` takes only bound variables: a constant in DEFS, a pre-state variable `$x`, or a post-state variable `$x'`.
`c!$x'` is an external choice for the value and an internal choice for the post-state: `{ s −c.v→ s' | G ∧ R ∧ v = s'.x }`
To make it an internal choice, write `c!$x` after a τ edge.


## Edge names

The name of an edge is the pair of the scope path (the titles of the promotions and the nested states enclosing the edge, listed from the outside in) and the written form (source, label, destination).
An edge must not be named by a number or by order of appearance.
This is because the name would change each time an edit of the file adds or removes edges, and a mix-up of a name written somewhere would go unnoticed.


## Semantics

The meaning of a model is defined by the CSP stable-failures semantics.

A post-state variable that the postcondition of infinite mode does not write takes an arbitrary value.
The tools do not add a condition that it "does not change".
The user writes the unchanged variables in each postcondition.


## Combinators

Several combinators are defined on models.


| Component        | Parallel composition | Promotion         | Hiding       |
|:----------------:|:--------------------:|:-----------------:|:------------:|
| Initializer      | `join_init`          | `promote_init`    |              |
| Transitioner     | `join_trans`         | `promote_trans`   | `hide_trans` |
| Input            |                      | `promote_input`, `sync_input` |              |
| Value enumerator |                      |                   |              |

| Combinator      | Type | Meaning |
|:---------------:|:----:|:-------:|
| `join_init`     | TODO | TODO    |
| `join_trans`    | TODO | TODO    |
| `promote_init`  | TODO | TODO    |
| `promote_trans` | TODO | TODO    |
| `promote_input` | TODO | The input of one dictionary. It returns values of `tuple K V` for a receive and of `K` for an event. |
| `sync_input`    | TODO | The input of an edge combined by sync. It returns the product of the results of each dictionary's `promote_input`, in the order written in sync, as right-nested `tuple` values. |

Hiding replaces the specified events with τ.
However, the τ remembers the original event.
This is so that the postcondition can still be computed after hiding (by calling the input) and so that more information is available when debugging; it does not appear in traces.


## Support per language

Each language supports the following modes:

| Language | Finite mode                          | Infinite mode |
|:--------:|:------------------------------------:|:-------------:|
| English  |                                      |               |
| Japanese |                                      |               |
| Python   | v                                    |               |
| Go       | v                                    |               |
| Isabelle | (to be implemented in the future)    | v             |
| Lean     | (to be implemented in the future)    | v             |
