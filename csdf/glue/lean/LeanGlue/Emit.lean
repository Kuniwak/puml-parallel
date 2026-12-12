import LeanGlue.Py

/-! emit of a proof glue (docs/PROOF_MODEL.md, What a proof glue
receives): the model of a diagram with its checks data, written as the
reference glue writes it (csdf/proofmodel, Emit), beside the base library
of the model, and a shape it does not translate refused by the same name. -/

namespace LeanGlue.Emit

open PyVal

/-- The base module of values, CsdfValue, as the skeleton writes it. -/
def valueText : String := include_str "../../../proofmodel/CsdfValue.lean"

/-- The base library of the model, CsdfModel. -/
def modelText : String := include_str "../../../proofmodel/CsdfModel.lean"

/-- The module the model of the one diagram of an obligation is written in. -/
def modelModule : String := "Csdf_Diagram"

/-- The modules the models of the Spec and the Impl of a refinement are
written in. -/
def specModule : String := "Csdf_Spec"
def implModule : String := "Csdf_Impl"

/-- Reading a request, an error of which is answered as the reference glue
answers it: the text of the error. -/
abbrev Emit := ExceptT String Py

/-- The error of a shape emit does not translate, named by shape. -/
def refused (shape : String) : Emit α :=
  throw s!"emit does not translate {shape} yet (docs/PROOF_MODEL.md, Implementation order)"

/-- The string of v, a malformed request when it is none. -/
def str (v : PyVal) : Py String :=
  match v with
  | .str s => pure s
  | _ => throw (.malformed s!"{v.repr} is no string")

/-- The field key of the object v, none when it has none or it is null. -/
def opt (v : PyVal) (key : String) : Option PyVal :=
  match v.get? key with
  | some .null => none
  | o => o

/-- The items of the field key of v. -/
def list (v : PyVal) (key : String) : Py (Array PyVal) := do (← v.item key).items

/-- The items of the key of the checks data, none when it is left out, as
every key but csdf-checks and types may be (docs/GLUE_COMMANDS.md, Checks
data and checks code). -/
def given (checks : PyVal) (key : String) : Py (Array PyVal) :=
  match opt checks key with
  | some l => l.items
  | none => pure #[]

/-- The string of the field key of v. -/
def strField (v : PyVal) (key : String) : Py String := do str (← v.item key)

/-- The names a model reads: the variables of each state, the type of each
variable and the types of the fields of each channel, of the diagram's
JSON, with the sets of the types and the functions of the environment, in
the order of their names, of the checks data. -/
structure Model where
  vars : List (String × Array String)
  types : List (String × String)
  channels : PyVal
  sets : PyVal
  env : Array String

/-- The variables of the control state c, none when the diagram's JSON
gives it none. -/
def Model.varsOf (m : Model) (c : String) : Array String :=
  ((m.vars.find? (·.1 == c)).map (·.2)).getD #[]

def conj (parts : List String) : String := " ∧ ".intercalate parts

def disj : List String → String
  | [] => "False"
  | ps => " ∨ ".intercalate (ps.map fun p => s!"({p})")

/-- The string literal of a name of the diagram, refused when it holds a
character a literal could not hold alike in every prover. -/
def name (n : String) : Emit String := do
  if n.any fun c => c.toNat < 0x20 || c.toNat > 0x7e || c == '\'' || c == '"' || c == '\\' then
    refused s!"the name \"{n}\""
  return s!"\"{n}\""

/-- The DEFS name of the set of values of the type t. -/
def typeSet (m : Model) (t : String) : Emit String := do
  if t.contains '⇸' then refused s!"the map type {t}"
  match opt m.sets t with
  | some v => str v
  | none => throw s!"the checks data gives no type {t}"

def nth (s : String) (i : Nat) : String := s!"{s}.csdf_vars[{i}]!"

/-- What the state named s holds at the control state c: c, its variables
of their types, and no ghost. -/
def holds (m : Model) (s c : String) : Emit (List String) := do
  let lit ← name c
  let vars := m.varsOf c
  let mut out := [s!"{s}.csdf_control = {lit}", s!"{s}.csdf_vars.length = {vars.size}", s!"{s}.csdf_ghosts = []"]
  for h : i in [0:vars.size] do
    let some (_, t) := m.types.find? (·.1 == vars[i])
      | ExceptT.lift (throw (.malformed s!"the variable {vars[i]} has no type"))
    out := out ++ [s!"{nth s i} ∈ {← typeSet m t}"]
  return out

/-- What the free variables of a clause read: the variables of the control
state pre before the step at the state named before, those of post after
it at after, and the fields bound. -/
structure Scope where
  pre : String := ""
  post : String := ""
  fields : List (String × String) := []
  before : String := ""
  after : String := ""

def ref (m : Model) (sc : Scope) (free : PyVal) : Emit String := do
  let n ← strField free "name"
  let primed := (opt free "primed").any (equal · (.bool true))
  if !primed then
    if let some b := sc.fields.find? (·.1 == n) then return b.2
  let (state, s) := if primed then (sc.post, sc.after) else (sc.pre, sc.before)
  if let some i := (m.varsOf state).findIdx? (· == n) then return nth s i
  if primed then throw s!"the variable {n}' is not held after the step"
  throw s!"the variable {n} is not held before the step"

/-- The argument of args a hole reads. -/
def argument (args : Array String) (hole : PyVal) : Py String :=
  match hole with
  | .int k => match args[k.toNat]? with
    | some a => pure a
    | none => throw (.malformed s!"no argument {k}")
  | v => throw (.malformed s!"{v.repr} is no index of an argument")

/-- The text of an atom, each hole the value its argument reads, or the
application of the function of the environment it is. -/
def atom (m : Model) (sc : Scope) (a : PyVal) : Emit String := do
  let fn ← strField a "function"
  let mut args := #[]
  for t in ← (← a.item "args").items do
    let kind ← strField t "kind"
    if kind != "free" then refused s!"the term {kind}"
    args := args.push s!"({← ref m sc t})"
  if let some k := m.env.findIdx? (· == fn) then
    return "(" ++ " ".intercalate (s!"csdf_env_{k}" :: args.toList) ++ ")"
  let text ← a.item "text"
  let mut out ← str (← text.index 0)
  let holes ← (← a.item "holes").items
  for h : i in [0:holes.size] do
    out := out ++ (← argument args holes[i]) ++ (← str (← text.index (i + 1)))
  return s!"({out})"

/-- The formulas of the conjuncts of a clause. -/
def clauses (m : Model) (sc : Scope) (conjuncts : Array PyVal) : Emit (List String) :=
  conjuncts.toList.mapM fun c => do
    match ← strField c "kind" with
    | "atom" => atom m sc c
    | "builtin" => refused s!"the builtin {← strField c "op"}"
    | "exists" => refused "an ∃"
    | kind => refused s!"the construct {kind}"

def init (m : Model) (d : PyVal) : Emit String := do
  let c ← strField d "init"
  let parts ← holds m "s" c
  let post ← clauses m { post := c, after := "s" } (← list d "init_post")
  return conj (parts ++ post)

def edge (m : Model) (e : PyVal) : Emit String := do
  let src ← strField e "src"
  let dst ← strField e "dst"
  let pre ← holds m "s" src
  let post ← holds m "s'" dst
  let mut sc : Scope := { pre := src, post := dst, before := "s", after := "s'" }
  let channel ← strField e "channel"
  let mut event := "csdf_event.Csdf_Tau"
  let mut binders := #[]
  if channel != "tau" then
    let lit ← name channel
    let ts ← match m.channels.get? channel with
      | some ts => ts.items
      | none => pure #[]
    let fields ← list e "fields"
    let mut values := #[]
    for h : i in [0:fields.size] do
      let f := fields[i]
      let n ← strField f "name"
      if (← strField f "dir") == "!" then
        values := values.push (← ref m { pre := src, before := "s" } (obj [("name", .str n)]))
        continue
      let some t := ts[i]? | throw s!"the channel {channel} declares no type of its field {i + 1}"
      let typed ← typeSet m (← str t)
      let b := s!"csdf_f_{i}"
      sc := { sc with fields := (n, b) :: sc.fields }
      values := values.push b
      binders := binders.push (b, typed)
    event := s!"csdf_event.Csdf_Event {lit} [{", ".intercalate values.toList}]"
  let guard ← clauses m sc (← list e "guard")
  let effect ← clauses m sc (← list e "post")
  let body := binders.foldr (fun (b, typed) body => s!"(∃ {b} ∈ {typed}, {body})")
    (conj ([s!"e = {event}"] ++ guard ++ effect))
  return conj (pre ++ post ++ [body])

def ends (d : PyVal) : Emit String := do
  let parts ← (← list d "ends").toList.mapM fun e => do return s!"s.csdf_control = {← name (← strField e "src")}"
  return disj parts

/-- The definitions of the model of the diagram d with the checks data:
its initial states, its transitions and the states an end edge leaves, and
the functions of its environment in the order of their names. -/
structure Parts where
  init : String
  trans : String
  ends : String
  env : Array String
  deriving Inhabited

def parts (d checks : PyVal) : Emit Parts := do
  -- A diagram recording no language has none (core.DiagramDoc).
  let language ← match opt d "language" with
    | some l => pure (some (← strField l "name"))
    | none => pure none
  if language != some "lean" then
    throw "the diagram is not written in lean"
  let mode ← strField d "post_mode"
  if mode != "predicate" then refused s!"the post mode {mode}"
  if !(← list d "families").isEmpty then refused "a promoted diagram"
  if !(← list d "assumes").isEmpty then refused "an assume note"
  if !(← given checks "ghosts").isEmpty then refused "a ghost"
  let mut vars := []
  let mut types := []
  let declared ← d.item "vars"
  for c in ← declared.items do
    let c ← str c
    let mut names := #[]
    for v in ← (← declared.item c).items do
      let n ← strField v "name"
      names := names.push n
      types := (n, ← strField v "type") :: types
    vars := (c, names) :: vars
  let env := (← ((← given checks "environment").mapM str : Py _)).qsort (· < ·)
  let m : Model := { vars, types, channels := ← d.item "channels", sets := ← checks.item "types", env }
  let init ← init m d
  let trans ← (← list d "edges").toList.mapM (edge m)
  let ends ← ends d
  return { init, trans := disj trans, ends, env }

/-- The number of holes of a function of the environment: of $_ in its name. -/
def holeCount (f : String) : Nat := (f.splitOn "$_").length - 1

/-- The variables of the functions of the environment env. -/
def variables (env : Array String) : String :=
  String.join (env.toList.zipIdx.map fun (f, k) =>
    s!"variable (csdf_env_{k} : {String.join (List.replicate (holeCount f) "Val → ")}Prop)\n")
  ++ (if env.isEmpty then "" else "\n")

/-- The modules of DEFS, of the files defs, in the order of their names. -/
def defsModules (defs : List String) : List String :=
  (defs.map fun f => ((f.dropSuffix? ".lean").map (·.toString)).getD f).mergeSort (· ≤ ·)

/-- The function of the parameter param whose body is body, binding
nothing when body is False, which reads no parameter, so Lean warns of no
unused variable. -/
def leanFun (param body : String) : String :=
  if body == "False" then "fun _ => False" else s!"fun {param} => {body}"

/-- The model module named theory of the diagram d with the checks data,
importing defs, the modules of DEFS. -/
def module (theory : String) (d checks : PyVal) (defs : List String) : Emit String := do
  if ![modelModule, specModule, implModule].contains theory then
    throw s!"no model theory \"{theory}\": give {modelModule}, {specModule} or {implModule}"
  let p ← parts d checks
  let imports := "CsdfModel" :: defsModules defs
  return String.join (imports.map (s!"import {·}\n")) ++ s!"\nset_option linter.style.nameCheck false\n\nnamespace {theory}\n\n"
    ++ variables p.env
    ++ s!"def csdf_init : Set csdf_state := {leanFun "s" p.init}\n\n"
    ++ s!"def csdf_trans : Set (csdf_state × csdf_event × csdf_state) := {leanFun "(s, e, s')" p.trans}\n\n"
    ++ s!"def csdf_ends : Set csdf_state := {leanFun "s" p.ends}\n\n"
    ++ s!"end {theory}\n"

/-- The string field key of the request r, default when r has none. -/
def optStr (r : PyVal) (key default : String) : Py String :=
  match opt r key with
  | some v => str v
  | none => pure default

/-- The answer to emit: the base library and the model of the diagram d
with the checks data in the module theory, importing defs, by file name;
an error answered with its text. -/
def answer (theory : String) (d checks : PyVal) (defs : List String) : Py PyVal := do
  match ← (module theory d checks defs).run with
  | .error e => return obj [("error", .str e)]
  | .ok text => return obj [("files", obj [("CsdfModel.lean", .str modelText), ("CsdfValue.lean", .str valueText), (theory ++ ".lean", .str text)])]

/-- The module the theorem of an obligation is written in. -/
def obligationModule : String := "Csdf_Obligation"

/-- The definition name of the model of p in the module theory, applied to
the functions of the environment its text calls, as emit writes a call. -/
def Parts.ref (p : Parts) (theory name text : String) : String :=
  let env := (List.range p.env.size).filterMap fun k =>
    let f := s!"csdf_env_{k}"
    if (text.splitOn s!"({f} ").length > 1 || (text.splitOn s!"({f})").length > 1 then some f else none
  if env.isEmpty then s!"{theory}.{name}" else "(" ++ " ".intercalate (s!"{theory}.{name}" :: env) ++ ")"

/-- The model modules an obligation of kind is stated over, one for each
diagram it takes. -/
def theories : String → List String
  | "refinement" => [specModule, implModule]
  | _ => [modelModule]

/-- The definitions init, trans and ends of the model of p in the module
theory, as an obligation reads them. -/
def Parts.sides (p : Parts) (theory : String) : List String :=
  [p.ref theory "csdf_init" p.init, p.ref theory "csdf_trans" p.trans, p.ref theory "csdf_ends" p.ends]

/-- The theorem named n that the model of p in the module theory is
livelock free. -/
def livelockFree (n : String) (p : Parts) (theory : String) : String × String :=
  (n, " ".intercalate ("csdf_livelock_free" :: (p.sides theory).take 2))

/-- The theorems of kind, in mode for a refinement, over the models of ps:
each its name and statement. -/
def theorems (kind mode : String) (checks : PyVal) (ps : List Parts) : Emit (List (String × String)) := do
  let p := ps.head!
  let i := p.ref modelModule "csdf_init" p.init
  let t := p.ref modelModule "csdf_trans" p.trans
  let e := p.ref modelModule "csdf_ends" p.ends
  match kind with
  | "invariant" =>
    let invs ← given checks "invariants"
    if invs.isEmpty then throw "the checks data gives no invariant"
    invs.toList.zipIdx.mapM fun (inv, k) => do
      return (s!"invariant_{k}", s!"csdf_invariant {i} {t} {← strField inv "holds"}")
  | "deadlock-free" => return [("deadlock_free", s!"csdf_deadlock_free {i} {t} {e}")]
  | "livelock-free" => return [livelockFree "livelock_free" p modelModule]
  | "refinement" =>
    let spec := ps[0]!
    let impl := ps[1]!
    let both := " ".intercalate (spec.sides specModule ++ impl.sides implModule)
    match mode with
    | "trace" => return [("refines_t", s!"csdf_traces_refine {both}")]
    | "stable-failure" => return [("refines_f", s!"csdf_failures_refine {both}")]
    | "failures-divergence" =>
      return [("refines_f", s!"csdf_failures_refine {both}"),
        livelockFree "spec_livelock_free" spec specModule, livelockFree "impl_livelock_free" impl implModule]
    | m => throw s!"no mode of refinement \"{m}\": give trace, stable-failure or failures-divergence"
  | k => throw s!"no kind of obligation \"{k}\""

/-- The files of the theorems of kind, in mode for a refinement, over the
models of the diagrams ds with the checks data, and the lakefile building
them with defs, the files of DEFS. -/
def obligation (kind mode : String) (ds : Array PyVal) (checks : PyVal) (defs : List String) : Emit (List (String × String)) := do
  let ms := theories kind
  if ds.size != ms.length then throw s!"an obligation of {kind} takes {ms.length} diagram(s), not {ds.size}"
  let ps ← ds.toList.mapM (parts · checks)
  let thms ← theorems kind mode checks ps
  let text := String.join (ms.map (s!"import {·}\n")) ++ s!"\nset_option linter.style.nameCheck false\n\nnamespace {obligationModule}\n\n"
    ++ variables ps.head!.env
    ++ String.join (thms.map fun (n, st) => s!"theorem {n} : {st} := by\n  sorry\n\n")
    ++ s!"end {obligationModule}\n"
  let roots := ["CsdfValue", "CsdfModel"] ++ defsModules defs ++ ms ++ [obligationModule]
  let lakefile := "name = \"csdf_obligation\"\ndefaultTargets = [\"CsdfObligation\"]\n\n"
    ++ "[[require]]\nname = \"mathlib\"\nscope = \"leanprover-community\"\n\n"
    ++ "[[lean_lib]]\nname = \"CsdfObligation\"\nroots = [" ++ ", ".intercalate (roots.map (s!"\"{·}\"")) ++ "]\n"
  return [(obligationModule ++ ".lean", text), ("lakefile.toml", lakefile)]

/-- The answer to obligation: the files of the theorems; an error answered
with its text. -/
def obligationAnswer (kind mode : String) (ds : Array PyVal) (checks : PyVal) (defs : List String) : Py PyVal := do
  match ← (obligation kind mode ds checks defs).run with
  | .error e => return obj [("error", .str e)]
  | .ok files => return obj [("files", obj (files.map fun (n, t) => (n, .str t)))]

end LeanGlue.Emit
