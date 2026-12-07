import LeanGlue.Py

/-! The texts the glues give alike, in every language a glue is written in,
csdfbmc/messages/messages.json (csdfbmc.protocol, and the Go package
csdfbmc/messages), as csdfbmc/constructs shares its tables. -/

namespace LeanGlue.Messages

private def table : String := include_str "../../../../csdfbmc/messages/messages.json"

/-- The text of key in messages.json. -/
private def text (key : String) : String :=
  match Json.loads table with
  | .ok v => match v.get? key with
    | some (.str s) => s
    | _ => panic! s!"messages.json has no {key}"
  | _ => panic! "messages.json is no object"

/-- The why of lint_function refusing a next-state function with a primed
hole: it reads the values before the step and returns those after it. -/
def whyReadsAfterStep : String := text "why_reads_after_step"

end LeanGlue.Messages
