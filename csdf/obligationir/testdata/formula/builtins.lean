import Mathlib.Data.List.Sort
import Mathlib.Order.RelClasses
import Mathlib.SetTheory.Cardinal.Order

set_option linter.style.nameCheck false

inductive Val where
  | ValInt (i : Int)
  | ValFloat (neg : Bool) (sig : Nat) (exp : Int)
  | ValString (s : String)
  | ValBool (b : Bool)
  | ValArray (xs : List Val)
  | ValDict (kvs : List (String × Val))
  | ValRecord (state : Val) (fields : List (String × Val))
  | ValMap (kvs : List (Val × Val))

instance : Inhabited Val := ⟨.ValInt 0⟩

inductive St where
  | St_s (csdf_v_t : Val) (csdf_v_m : Val) -- s (t, m)

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- 鍵
opaque csdf_type__u9375u : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- m
opaque csdf_type_m : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- t
opaque csdf_type_t : Val → Prop

-- Values are well ordered, as every type is (the library's WellOrderingRel):
-- a linear order the keys of a map are sorted in.
noncomputable instance : LinearOrder Val := IsWellOrder.linearOrder WellOrderingRel

-- A value is well formed when every map in it has distinct keys, sorted,
-- and every float in it is in its canonical form.
inductive csdf_wf : Val → Prop where
  | int (i : Int) : csdf_wf (.ValInt i)
  | float (s : Bool) (m : Nat) (e : Int) : m % 2 = 1 ∨ (s = false ∧ m = 0 ∧ e = 0) →
      csdf_wf (.ValFloat s m e)
  | string (s : String) : csdf_wf (.ValString s)
  | bool (b : Bool) : csdf_wf (.ValBool b)
  | array (xs : List Val) : (∀ x ∈ xs, csdf_wf x) → csdf_wf (.ValArray xs)
  | dict (kvs : List (String × Val)) : (∀ p ∈ kvs, csdf_wf p.2) → csdf_wf (.ValDict kvs)
  | record (st : Val) (fs : List (String × Val)) : csdf_wf st → (∀ p ∈ fs, csdf_wf p.2) →
      csdf_wf (.ValRecord st fs)
  | map (kvs : List (Val × Val)) : (kvs.map Prod.fst).Nodup → (kvs.map Prod.fst).SortedLE →
      (∀ p ∈ kvs, csdf_wf p.1) → (∀ p ∈ kvs, csdf_wf p.2) → csdf_wf (.ValMap kvs)

def csdf_is_map : Val → Prop
  | .ValMap _ => True
  | _ => False

def csdf_in (k m : Val) : Prop :=
  match m with
  | .ValMap kvs => ∃ v, (k, v) ∈ kvs
  | _ => False

open Classical in
noncomputable def csdf_index (m k : Val) : Val :=
  match m with
  | .ValMap kvs => if h : ∃ v, (k, v) ∈ kvs then Classical.choose h else .ValBool false
  | _ => .ValBool false

theorem csdf_unique : ∀ (kvs : List (Val × Val)), (kvs.map Prod.fst).Nodup →
    ∀ k v w, (k, v) ∈ kvs → (k, w) ∈ kvs → v = w
  | [], _, _, _, _, hv, _ => by simp at hv
  | (j, x) :: rest, hn, k, v, w, hv, hw => by
    simp only [List.map_cons, List.nodup_cons, List.mem_map] at hn
    simp only [List.mem_cons, Prod.mk.injEq] at hv hw
    rcases hv with ⟨rfl, rfl⟩ | hv <;> rcases hw with ⟨hk, rfl⟩ | hw
    · rfl
    · exact absurd ⟨(k, w), hw, rfl⟩ hn.1
    · subst hk; exact absurd ⟨(k, v), hv, rfl⟩ hn.1
    · exact csdf_unique rest hn.2 k v w hv hw

theorem csdf_map_half : ∀ (a b : List (Val × Val)), (a.map Prod.fst).Nodup →
    (∀ k, (csdf_in k (.ValMap a) ↔ csdf_in k (.ValMap b)) ∧
      (csdf_in k (.ValMap a) → csdf_index (.ValMap a) k = csdf_index (.ValMap b) k)) →
    ∀ p, p ∈ a → p ∈ b := by
  intro a b na h p hp
  obtain ⟨k, v⟩ := p
  have ina : ∃ v, (k, v) ∈ a := ⟨v, hp⟩
  have inb : ∃ v, (k, v) ∈ b := (h k).1.mp ina
  have he := (h k).2 ina
  simp only [csdf_index, dif_pos ina, dif_pos inb] at he
  have v1 : Classical.choose ina = v := csdf_unique a na k _ _ (Classical.choose_spec ina) hp
  rw [← v1, he]
  exact Classical.choose_spec inb

-- Entries of distinct keys, sorted, are in the order of their keys.
theorem csdf_sorted_entries (kvs : List (Val × Val)) (n : (kvs.map Prod.fst).Nodup)
    (s : (kvs.map Prod.fst).SortedLE) : kvs.Pairwise (fun p q => p.1 < q.1) :=
  List.pairwise_map.mp (List.sortedLT_iff_nodup_and_sortedLE.mpr ⟨n, s⟩).pairwise

-- Two well-formed maps holding the same entries are one.
theorem csdf_map_ext : ∀ (n m : Val), csdf_wf n → csdf_wf m → csdf_is_map n → csdf_is_map m →
    (∀ (k : Val), (csdf_in k n ↔ csdf_in k m) ∧ (csdf_in k n → csdf_index n k = csdf_index m k)) → n = m := by
  intro n m wn wm hn hm h
  cases wn <;> cases wm <;> simp only [csdf_is_map] at hn hm
  case map.map a na sa _ _ b nb sb _ _ =>
    have perm : a.Perm b := (List.perm_ext_iff_of_nodup na.of_map nb.of_map).mpr fun p =>
      ⟨csdf_map_half a b na h p,
       csdf_map_half b a nb (fun k => ⟨(h k).1.symm, fun i => ((h k).2 ((h k).1.mpr i)).symm⟩) p⟩
    rw [perm.eq_of_pairwise (fun _ _ _ _ h1 h2 => absurd (lt_trans h1 h2) (lt_irrefl _))
      (csdf_sorted_entries a na sa) (csdf_sorted_entries b nb sb)]

def csdf_empty (csdf_v_m : Val) : Prop :=
  csdf_is_map csdf_v_m ∧ (∀ (csdf_v_k : Val), ¬csdf_in csdf_v_k csdf_v_m)

def csdf_update (csdf_v_n csdf_v_m csdf_v_k csdf_v_v : Val) : Prop :=
  csdf_is_map csdf_v_n ∧ csdf_is_map csdf_v_m ∧ (csdf_in csdf_v_k csdf_v_n ∧ csdf_index csdf_v_n csdf_v_k = csdf_v_v ∧ (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))))

def csdf_frame0 (csdf_v_n csdf_v_m : Val) : Prop :=
  csdf_is_map csdf_v_n ∧ csdf_is_map csdf_v_m ∧ (∀ (csdf_v_j : Val), True → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))

def csdf_frame1 (csdf_v_n csdf_v_m csdf_v_k1 : Val) : Prop :=
  csdf_is_map csdf_v_n ∧ csdf_is_map csdf_v_m ∧ (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k1)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))

def csdf_at : Val → Val → Prop
  | .ValRecord st _, s => st = s
  | _, _ => False

def csdf_state__u2euA : Val := .ValInt 0

def csdf_state__u2euB : Val := .ValInt 1

theorem csdf_lemma_1 : ∀ (csdf_v_m : Val) (csdf_v_k : Val), csdf_empty csdf_v_m → (¬csdf_in csdf_v_k csdf_v_m) :=
  fun _ k h => And.right h k

theorem csdf_lemma_2 : ∀ (csdf_v_n : Val) (csdf_v_m : Val) (csdf_v_k : Val) (csdf_v_v : Val), csdf_update csdf_v_n csdf_v_m csdf_v_k csdf_v_v → (csdf_in csdf_v_k csdf_v_n ∧ csdf_index csdf_v_n csdf_v_k = csdf_v_v ∧ (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))) :=
  fun _ _ _ _ h => And.right (And.right h)

theorem csdf_lemma_3 : ∀ (csdf_v_n : Val) (csdf_v_m : Val), csdf_frame0 csdf_v_n csdf_v_m → (∀ (csdf_v_j : Val), True → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))) :=
  fun _ _ h => And.right (And.right h)

theorem csdf_lemma_4 : ∀ (csdf_v_n : Val) (csdf_v_m : Val) (csdf_v_k1 : Val), csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 → (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k1)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))) :=
  fun _ _ _ h => And.right (And.right h)

theorem csdf_lemma_5 : ∀ (csdf_v_t : Val), ¬(csdf_at csdf_v_t csdf_state__u2euA ∧ csdf_at csdf_v_t csdf_state__u2euB) :=
  by
    intro t h
    cases t <;> simp_all [csdf_at, csdf_state__u2euA, csdf_state__u2euB]
    all_goals (obtain ⟨rfl, h2⟩ := h; simp at h2)

def init (s' : St) : Prop :=
  ∃ (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ csdf_empty csdf_v_m_u27u)

def step (s s' : St) : Prop :=
  (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euA ∧ csdf_at csdf_v_t_u27u csdf_state__u2euB ∧ csdf_frame0 csdf_v_m_u27u csdf_v_m)) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euB ∧ csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_update csdf_v_m_u27u csdf_v_m csdf_v_k csdf_v_t)))) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euB ∧ csdf_at csdf_v_t_u27u csdf_state__u2euB ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k ∧ (¬csdf_in csdf_v_k csdf_v_m_u27u))))) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ ((csdf_at csdf_v_t csdf_state__u2euA ∨ csdf_at csdf_v_t csdf_state__u2euB) ∧ csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ csdf_frame0 csdf_v_m_u27u csdf_v_m))

inductive Reachable : St → Prop where
  | base (s : St) : init s → Reachable s
  | step (s s' : St) : Reachable s → step s s' → Reachable s'

def tauStep (s s' : St) : Prop :=
  (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euA ∧ csdf_at csdf_v_t_u27u csdf_state__u2euB ∧ csdf_frame0 csdf_v_m_u27u csdf_v_m)) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euB ∧ csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_update csdf_v_m_u27u csdf_v_m csdf_v_k csdf_v_t)))) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euB ∧ csdf_at csdf_v_t_u27u csdf_state__u2euB ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k ∧ (¬csdf_in csdf_v_k csdf_v_m_u27u))))) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ ((csdf_at csdf_v_t csdf_state__u2euA ∨ csdf_at csdf_v_t csdf_state__u2euB) ∧ csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ csdf_frame0 csdf_v_m_u27u csdf_v_m))

theorem livelock_free :
    WellFounded (fun s' s => Reachable s ∧ tauStep s s') := by
  sorry
