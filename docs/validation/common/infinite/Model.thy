(* The parts an infinite-mode model gives. Every part is a predicate. *)
theory Model imports Main begin

(* A bound event: τ, ✓, or a visible event carrying its value. *)
datatype 'c ev = Tau | Tick | Vis 'c

(* The connective tree of a guard; a leaf names a value of the guard analyser. *)
datatype gtree = Leaf nat | And "gtree list" | Or "gtree list" | Not gtree

locale model =
  fixes init   :: "'s \<Rightarrow> bool"                       (* init_infinite *)
    and events :: "'s \<Rightarrow> 'e \<Rightarrow> 'u \<Rightarrow> bool"            (* events_infinite: edge and unbound event *)
    and bind   :: "'s \<Rightarrow> 'u \<Rightarrow> 'c ev \<Rightarrow> bool"         (* the inputs: which bound events an unbound one stands for *)
    and guard  :: "'e \<Rightarrow> 's \<Rightarrow> 'c ev \<Rightarrow> bool"         (* guard_infinite *)
    and trans  :: "'e \<Rightarrow> 's \<Rightarrow> 'c ev \<Rightarrow> 's \<Rightarrow> bool"   (* trans_infinite *)

end
