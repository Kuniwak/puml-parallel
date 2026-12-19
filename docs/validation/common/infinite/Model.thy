(* The parts an infinite-mode model gives (MODEL_ja.md), and the built-in binding.
   state_id, edges, name and pattern are the same in both modes;
   init, guard and trans are predicates. A receive ranges over the channel's whole type,
   so the inputs are not a part here. *)
theory Model imports Main begin

(* An event (FDR's Event): τ, ✓, or a visible event on a channel, carrying a value or none. *)
datatype 'c ev = ETau | ETick | EVis 'c

(* An event pattern: what the pattern part gives. An event carries no state variable,
   so a pattern needs no state. *)
datatype ('h, 'v) pat = PTau | PTick | PSig 'h | PRecv 'h | PSend 'h 'v

(* The built-in binding: which events a pattern stands for. *)
fun binds :: "('h, 'v) pat \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> bool" where
  "binds PTau b \<longleftrightarrow> b = ETau"
| "binds PTick b \<longleftrightarrow> b = ETick"
| "binds (PSig h) b \<longleftrightarrow> b = EVis (h, None)"
| "binds (PRecv h) b \<longleftrightarrow> (\<exists>v. b = EVis (h, Some v))"
| "binds (PSend h v) b \<longleftrightarrow> b = EVis (h, Some v)"

(* The tree of the operators on booleans of a guard: Op f ts gives the value of an operator from those of its operands
   by f, and a leaf names a value of the guard analyser. *)
datatype gtree = Leaf nat | Op "bool list \<Rightarrow> bool" "gtree list"

locale model =
  fixes init     :: "'s \<Rightarrow> bool"                                  (* init_infinite *)
    and state_id :: "'s \<Rightarrow> 'sid"                                   (* state_id *)
    and edges    :: "('sid \<times> 'e \<times> 'sid option) list"                (* edges *)
    and name     :: "'e \<Rightarrow> string"                                (* name *)
    and pattern  :: "'e \<Rightarrow> ('h, 'v) pat"                         (* pattern *)
    and guard    :: "'e \<Rightarrow> 's \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> bool"         (* guard_infinite *)
    and trans    :: "'e \<Rightarrow> 's \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> 's \<Rightarrow> bool"   (* trans_infinite *)

end
