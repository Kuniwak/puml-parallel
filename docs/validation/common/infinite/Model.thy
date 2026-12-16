(* The parts an infinite-mode model gives (MODEL_ja.md), and the built-in binding.
   The graph API (states, decl, state_id, edges, label) is the same in both modes;
   init, guard and trans are predicates. A receive ranges over the channel's whole type,
   so the inputs are not a part here. *)
theory Model imports Main begin

(* A bound event: τ, ✓, or a visible event on a channel, carrying a value or none. *)
datatype 'c ev = Tau | Tick | Vis 'c

(* An unbound event: the pattern the label gives. An event carries no state variable,
   so a pattern needs no state. *)
datatype ('h, 'v) pat = PTau | PTick | PSig 'h | PRecv 'h | PSend 'h 'v

(* The built-in binding: which bound events a pattern stands for. *)
fun binds :: "('h, 'v) pat \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> bool" where
  "binds PTau b \<longleftrightarrow> b = Tau"
| "binds PTick b \<longleftrightarrow> b = Tick"
| "binds (PSig h) b \<longleftrightarrow> b = Vis (h, None)"
| "binds (PRecv h) b \<longleftrightarrow> (\<exists>v. b = Vis (h, Some v))"
| "binds (PSend h v) b \<longleftrightarrow> b = Vis (h, Some v)"

(* The connective tree of a guard; a leaf names a value of the guard analyser. *)
datatype gtree = Leaf nat | And "gtree list" | Or "gtree list" | Not gtree

(* A JSON value: the argument of the structural guard evaluator. *)
datatype json = JNull | JBool bool | JNum int | JStr string
  | JArr "json list" | JObj "(string \<times> json) list"

locale model =
  fixes init     :: "'s \<Rightarrow> bool"                                  (* init_infinite *)
    and states   :: "'sid list"                                   (* states *)
    and decl     :: "'sid \<Rightarrow> (string \<times> string) list"                (* decl *)
    and state_id :: "'s \<Rightarrow> 'sid"                                   (* state_id *)
    and edges    :: "('sid \<times> 'e \<times> 'sid option) list"                (* edges *)
    and label    :: "'e \<Rightarrow> string \<times> ('h, 'v) pat"               (* label *)
    and guard    :: "'e \<Rightarrow> 's \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> bool"         (* guard_infinite *)
    and trans    :: "'e \<Rightarrow> 's \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> 's \<Rightarrow> bool"   (* trans_infinite *)

end
