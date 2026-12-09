import LeanGlue.Py

/-! The table of the constructs every glue's markers read,
csdfbmc/constructs/constructs.json (csdfbmc.construct_table), as the Lean
glue spells them. -/

namespace LeanGlue

/-- A construct: its name in a FORM, whether it is a TERM, the shapes of its
arguments, the shape of the rest and how many of them at least, how many of
its last shapes it may leave out, the keys of its FORM when it holds its
arguments as an object, and its marker function in Lean. -/
structure Construct where
  name : String
  term : Bool
  shapes : Array String
  rest : Option String
  least : Nat
  optional : Nat
  fields : Option (Array String)
  spelling : String
  deriving Inhabited

private def table : String := include_str "../../../../csdfbmc/constructs/constructs.json"

private def strings (v : Option PyVal) : Array String :=
  match v with
  | some (.list xs) => xs.filterMap fun | .str s => some s | _ => none
  | _ => #[]

private def readRow (r : PyVal) : Construct :=
  let str (k : String) : String := match r.get? k with | some (.str s) => s | _ => ""
  { name := str "name"
    term := match r.get? "term" with | some (.bool b) => b | _ => false
    shapes := strings (r.get? "shapes")
    rest := match r.get? "rest" with | some (.str s) => some s | _ => none
    least := match r.get? "least" with | some (.int n) => n.toNat | _ => 0
    optional := match r.get? "optional" with | some (.int n) => n.toNat | _ => 0
    fields := if r.has "fields" then some (strings (r.get? "fields")) else none
    spelling := match (r.get? "spellings").bind (·.get? "lean") with | some (.str s) => s | _ => "" }

/-- The constructs, in the order of the table. -/
def constructs : Array Construct :=
  match Json.loads table with
  | .ok (.list rows) => rows.map readRow
  | _ => panic! "constructs.json is no list"

def construct? (name : String) : Option Construct := constructs.find? (·.name == name)

def bySpelling? (spelling : String) : Option Construct := constructs.find? (·.spelling == spelling)

end LeanGlue
