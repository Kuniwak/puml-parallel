import LeanGlue.Emit
import LeanGlue.Markers
import LeanGlue.Messages
import LeanGlue.Wire

/-! The requests of the evaluator protocol the Lean proof glue answers, as
csdfglue-lean-noprover answers them (csdf/glue/noprover,
csdf/internal/pyprotocol), and lint, which only this glue answers. -/

namespace LeanGlue.Protocol

open PyVal

def protocol : Int := 3
def language : String := "lean"

/-- The lint of an atom: why it is not a term of Lean, none when it is. -/
abbrev Lint := Array String → Array Nat → IO (Option String)

/-- The cutting of an atom into tokens, as Lean's lexer cuts it. -/
abbrev Scan := Markers.Seq → Py (Array Markers.Token)

/-- One session of the glue: DEFS, the files defs answers by their base
names, whether hello has been answered, the lint of an atom, and the
scan lift cuts atoms by. -/
structure Session where
  defs : List (String × String)
  lint : Lint
  scan : IO Scan
  greeted : Bool := false

private def malformed (msg : String) : Err := .malformed msg

/-- field: the field name of request, or a malformed request when it has none. -/
def field (r : PyVal) (name : String) : Py PyVal :=
  match r.get? name with
  | some v => pure v
  | none => throw (malformed s!"a request {((r.get? "op").getD .null).repr} carries {strRepr name}")

/-- The top-level conjuncts of a FORM, those of a nested and in their
place; a FORM that is no and is its one conjunct (pyprotocol.ConjunctsOf). -/
partial def conjunctsOf (form : PyVal) : Array PyVal :=
  match form.get? "and" with
  | some (.list fs) => fs.foldl (fun out f => out ++ conjunctsOf f) #[]
  | _ => #[form]

/-- The answer to lift of a FORM lifted, null for an atom kept opaque: with
its conjuncts, each an ATOM as the glue writes it, an inner atom as it is
and any other by render (pyprotocol.LiftAnswer). -/
def liftAnswer (lifted : PyVal) (render : PyVal → Py PyVal) : Py PyVal := do
  if lifted matches .null then return obj [("lifted", .null)]
  let mut conjuncts := #[]
  for f in conjunctsOf lifted do
    match f.get? "atom" with
    | some atom => conjuncts := conjuncts.push atom
    | none => conjuncts := conjuncts.push (← render f)
  return obj [("lifted", lifted), ("conjuncts", .list conjuncts)]

/-- x + y of two values, as far as define adds them. -/
def add (x y : PyVal) (op : String := "+") : Py PyVal :=
  match x, y with
  | .str a, .str b => pure (.str (a ++ b))
  | .str _, _ => throw (typeError s!"can only concatenate str (not \"{y.typeName}\") to str")
  | .list a, .list b => pure (.list (a ++ b))
  | .list _, _ => throw (typeError s!"can only concatenate list (not \"{y.typeName}\") to list")
  | _, _ => throw (typeError s!"unsupported operand type(s) for {op}: '{x.typeName}' and '{y.typeName}'")

/-- v[1:] of a list or a string. -/
def tail (v : PyVal) : Py (Array PyVal) :=
  match v with
  | .list xs => pure (xs.extract 1 xs.size)
  | .str s => pure ((s.toList.drop 1).toArray.map fun c => .str (String.singleton c))
  | _ => throw (typeError s!"'{v.typeName}' object is not subscriptable")

/-- The answer to lint or lint_function: the atom parsed as a term of Lean,
unless refuse, given its role and the atom, says why not first. -/
def lintBy (s : Session) (r : PyVal) (refuse : PyVal → PyVal → Py (Option String)) : IO (Py PyVal) := do
  let checked : Py (Except String (Array String × Array Nat)) := do
    let atom ← field r "atom"
    if let some why ← refuse (← field r "role") atom then
      return .error why
    return .ok (Markers.unflatten (← Markers.flatten atom))
  match checked with
  | .error e => return .error e
  | .ok (.error why) => return .ok (obj [("ok", .bool false), ("why", .str why)])
  | .ok (.ok (text, holes)) =>
    match ← (s.lint text holes).toBaseIO with
    | .ok none => return .ok (obj [("ok", .bool true)])
    | .ok (some why) => return .ok (obj [("ok", .bool false), ("why", .str why)])
    | .error e => return .ok (obj [("error", .str s!"cannot lint with Lean: {e}")])

/-- params[hole]. -/
def subscript (params hole : PyVal) : Py PyVal :=
  match params, hole with
  | .list _, .int i => params.index i
  | .list _, .bool b => params.index (if b then 1 else 0)
  | .list _, _ => throw (typeError s!"list indices must be integers or slices, not {hole.typeName}")
  | .dict _, .str k => params.item k
  | .dict _, _ => throw (.py "KeyError" hole.repr)
  | .str _, .int i => params.index i
  | _, _ => throw (typeError s!"'{params.typeName}' object is not subscriptable")

def define (r : PyVal) : Py PyVal := do
  if let some target := r.get? "target" then
    if !(target matches .null) && !equal target (.str language) then
      return obj [("error", .str s!"this glue reads {language}, not {target.pyStr}")]
  let params ← field r "params"
  if let some atom := r.get? "atom" then
    let text ← atom.item "text"
    let mut out ← text.index 0
    let holes ← (← atom.item "holes").items
    let pieces ← tail text
    for (h, piece) in holes.zip pieces do
      out ← add out (← add (← subscript params h) piece) "+="
    return obj [("definition", out)]
  if let some function := r.get? "function" then
    let words := #[function] ++ (← params.items)
    let mut parts : Array String := #[]
    for h : k in [0:words.size] do
      match words[k] with
      | .str s => parts := parts.push s
      | w => throw (typeError s!"sequence item {k}: expected str instance, {w.typeName} found")
    return obj [("definition", .str (" ".intercalate parts.toList))]
  let _ ← field r "type"
  return obj [("definition", .null)]

def lintRequest (s : Session) (r : PyVal) : IO (Py PyVal) :=
  lintBy s r fun role _ => do
    if !equal role (.str "guard") && !equal role (.str "post") then
      throw (valueError s!"lint asks of an atom in the role 'guard' or 'post', not {role.repr}")
    return none

/-- The lint_function request: lint of a next-state function, whose role is
post, refused first when it reads a value after the step. -/
def lintFunctionRequest (s : Session) (r : PyVal) : IO (Py PyVal) :=
  lintBy s r fun role atom => do
    if !equal role (.str "post") then
      throw (valueError s!"lint_function asks of an atom in the role 'post', not {role.repr}")
    if (← (← atom.item "primed").items).any fun p => equal p (.bool true) then
      return some Messages.whyReadsAfterStep
    return none

/-- request_handler: the answer to a request read from the wire. -/
def handle (s : Session) (r : PyVal) : IO (Session × Py PyVal) := do
  let op := (r.get? "op").getD .null
  if equal op (.str "hello") then
    let p := (r.get? "protocol").getD .null
    if !equal p (.int protocol) then
      let shown := match r.get? "protocol" with | some v => v.repr | none => "1"
      return (s, .ok (obj [("error", .str s!"this glue speaks protocol {protocol}, not {shown}")]))
    return ({ s with greeted := true }, .ok (obj [
      ("language", .str language), ("protocol", .int protocol), ("provides", .list #[.str "proof", .str "rendering", .str "emit"]),
      ("markers", .str "2"), ("reads", .list #[.str "1", .str "2"]), ("supports", .list #[.str "lift", .str "lint", .str "lint_function"])]))
  if !s.greeted then
    return (s, .ok (obj [("error", .str "say hello first: the protocol is agreed on by hello")]))
  match op with
  | .str "define" => return (s, define r)
  | .str "emit" => return (s, do
      Emit.answer (← Emit.optStr r "theory" Emit.modelModule) (← field r "diagram") (← field r "checks") (s.defs.map (·.1)))
  | .str "obligation" => return (s, do
      Emit.obligationAnswer (← Emit.str (← field r "kind")) (← Emit.optStr r "mode" "") (← (← field r "diagrams").items)
        (← field r "checks") (s.defs.map (·.1)))
  | .str "defs" => return (s, .ok (obj [("files", obj (s.defs.map fun (name, text) => (name, .str text)))]))
  | .str "render" => return (s, do return obj [("atom", ← Markers.render (← field r "form") (← field r "primed"))])
  | .str "lift" =>
    match ← s.scan.toBaseIO with
    | .error e => return (s, .ok (obj [("error", .str s!"cannot lift with Lean: {e}")]))
    | .ok scan =>
    return (s, do
      let atom ← field r "atom"
      match Markers.lift scan atom with
      | .error (.marker m) => return obj [("error", .str m)]
      | .error e => throw e
      | .ok v => liftAnswer v (Markers.render · (← field atom "primed")))
  | .str "lint" => return (s, ← lintRequest s r)
  | .str "lint_function" => return (s, ← lintFunctionRequest s r)
  | _ => return (s, .ok (obj [("error", .str s!"this proof glue has no request {op.repr}")]))

/-- request_from_wire: a request with the values it carries read from the tagged encoding. -/
def requestFromWire (r : PyVal) : Py PyVal := do
  let mut out := r
  if let some values := r.get? "values" then
    let lists ← values.items
    let mut read := #[]
    for vs in lists do
      read := read.push (PyVal.list (← (← vs.items).mapM Wire.fromWire))
    out := out.set "values" (.list read)
  if let some form := r.get? "form" then
    out := out.set "form" (← Wire.formValues Wire.fromWire form)
  if let some envs := r.get? "envs" then
    for env in ← envs.items do
      match env with
      | .dict kvs => for (_, v) in kvs do let _ ← Wire.fromWire v
      | _ => throw (.py "AttributeError" s!"'{env.typeName}' object has no attribute 'items'")
  return out

private def errorAnswer : Err → PyVal
  | .py cls msg => obj [("error", .str s!"{cls}: {msg}")]
  | .malformed msg => obj [("error", .str s!"malformed request: {msg}")]
  | .marker msg => obj [("error", .str s!"MarkerError: {msg}")]

/-- serve: the answer to one line, as one line of JSON. -/
def answer (s : Session) (line : String) : IO (Session × String) := do
  let read : Py (PyVal × PyVal) := do
    let request ← Json.loads line
    match request with
    | .dict _ => return (request, ← requestFromWire request)
    | _ => throw (valueError s!"a request is a JSON object, not {request.repr}")
  match read with
  | .error e => return (s, (errorAnswer e).dumps)
  | .ok (wire, r) =>
    let (s, a) ← handle s r
    let a := match a with
      | .error (.malformed m) => obj [("error", .str s!"malformed request: {m}")]
      | .error e => errorAnswer e
      | .ok v => v
    let toWire : Py PyVal := do
      if equal ((wire.get? "op").getD .null) (.str "lift") && !a.has "error" then
        if let some lifted := a.get? "lifted" then
          if !(lifted matches .null) then return a.set "lifted" (← Wire.formValues Wire.toWire lifted)
      return a
    match toWire with
    | .ok v => return (s, v.dumps)
    | .error e => return (s, (errorAnswer e).dumps)

end LeanGlue.Protocol
