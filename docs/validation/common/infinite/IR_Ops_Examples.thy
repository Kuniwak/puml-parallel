(* The examples of validation/{hide,parallel,promotion-single} run through the operations of IR_Ops_Spec,
   and counterexamples that the operations reject or keep. *)
theory IR_Ops_Examples imports IR_Ops_Spec begin

abbreviation T :: "string \<Rightarrow> part" where "T s \<equiv> Text s"
abbreviation pre :: "string \<Rightarrow> part" where "pre v \<equiv> Sub (PreVar v v)"
abbreviation post :: "string \<Rightarrow> part" where "post v \<equiv> Sub (PostVar v v)"
abbreviation prm :: "string \<Rightarrow> part" where "prm v \<equiv> Sub (ChanParam v v)"

definition nat_ty :: ty where "nat_ty = TyName ''nat''"

(* The name of an edge drawn in the enclosing diagram, and in the local diagram of runningReceipts. *)
abbreviation dn :: "string \<Rightarrow> string \<Rightarrow> string \<Rightarrow> edge_name" where "dn s l t \<equiv> Drawn [] s [l] t"
abbreviation ln :: "string \<Rightarrow> string \<Rightarrow> string \<Rightarrow> edge_name" where "ln s l t \<equiv> Drawn [''runningReceipts''] s [l] t"

(* The coin box (validation/hide/input.json). *)
definition cb_e0 :: edge where
  "cb_e0 = \<lparr>e_name = dn ''idle'' ''coin?x'' ''idle'', e_src = ''idle'', e_dst = ''idle'', e_event = Recv ''coin'' ''x'',
     e_guard = Opaque [T ''0 < '', prm ''x'', T '' & '', pre ''n'', T '' + '', prm ''x'', T '' <= 3''],
     e_post = Opaque [post ''n'', T '' = '', pre ''n'', T '' + '', prm ''x''], e_reads = None, e_writes = None\<rparr>"
definition cb_e1 :: edge where
  "cb_e1 = \<lparr>e_name = dn ''idle'' ''vend'' ''done'', e_src = ''idle'', e_dst = ''done'', e_event = EvName ''vend'',
     e_guard = Opaque [T ''2 <= '', pre ''n''], e_post = Opaque [post ''n'', T '' = '', pre ''n'', T '' - 2''],
     e_reads = None, e_writes = None\<rparr>"
definition cb :: model where
  "cb = \<lparr>m_states = [(''idle'', \<lparr>st_name = ''Idle'', st_parent = None, st_vars = [(''n'', nat_ty)]\<rparr>),
                    (''done'', \<lparr>st_name = ''Done'', st_parent = None, st_vars = [(''n'', nat_ty)]\<rparr>)],
     m_channels = [(''coin'', nat_ty)],
     m_start = \<lparr>s_name = dn ''[*]'' ''n = 0'' ''idle'', s_dst = ''idle'', s_post = Opaque [post ''n'', T '' = 0'']\<rparr>,
     m_edges = [cb_e0, cb_e1], m_ends = [\<lparr>t_name = Drawn [] ''done'' [] ''[*]'', t_src = ''done''\<rparr>], m_promotes = [], m_syncs = []\<rparr>"

(* hide: vend becomes tau with vend as its original; nothing else changes (validation/hide/output.json). *)
lemma "hide [''vend''] cb = Ok (cb\<lparr>m_edges := [cb_e0, cb_e1\<lparr>e_event := Tau (Some (EvName ''vend''))\<rparr>]\<rparr>)"
  by eval

(* The customer (validation/parallel/input.json, right operand). *)
definition cu :: model where
  "cu = \<lparr>m_states = [(''c0'', \<lparr>st_name = ''C0'', st_parent = None, st_vars = []\<rparr>),
                    (''c1'', \<lparr>st_name = ''C1'', st_parent = None, st_vars = []\<rparr>)],
     m_channels = [(''coin'', nat_ty)],
     m_start = \<lparr>s_name = Drawn [] ''[*]'' [] ''c0'', s_dst = ''c0'', s_post = Opaque [T ''True'']\<rparr>,
     m_edges = [\<lparr>e_name = dn ''c0'' ''coin!3'' ''c1'', e_src = ''c0'', e_dst = ''c1'', e_event = Send ''coin'' (Opaque [T ''3'']),
                  e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''], e_reads = None, e_writes = None\<rparr>,
                \<lparr>e_name = dn ''c1'' ''vend'' ''c1'', e_src = ''c1'', e_dst = ''c1'', e_event = EvName ''vend'',
                  e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''], e_reads = None, e_writes = None\<rparr>],
     m_ends = [], m_promotes = [], m_syncs = []\<rparr>"

definition par_out :: "model result" where "par_out = parallel [''coin'', ''vend''] cb cu"

(* parallel: the two edges of validation/parallel/output.json, with x replaced by the sent 3 and n renamed n_1. *)
lemma "(case par_out of Ok m \<Rightarrow> map (\<lambda>e. (e_src e, e_dst e, e_event e)) (m_edges m) | Err e \<Rightarrow> []) =
  [(''idle__c0'', ''idle__c1'', Send ''coin'' (Opaque [T ''3''])), (''idle__c1'', ''done__c1'', EvName ''vend'')]"
  by eval

lemma "(case par_out of Ok m \<Rightarrow> e_guard (hd (m_edges m)) | Err e \<Rightarrow> Conj []) =
  Conj [Opaque [T ''0 < '', Sub (Opaque [T ''3'']), T '' & '', Sub (PreVar ''n_1'' ''n_1''), T '' + '', Sub (Opaque [T ''3'']), T '' <= 3''],
        Opaque [T ''True'']]"
  by eval

lemma "(case par_out of Ok m \<Rightarrow> (map fst (m_states m), s_dst (m_start m), m_ends m) | Err e \<Rightarrow> ([], [], [])) =
  ([''idle__c0'', ''idle__c1'', ''done__c0'', ''done__c1''], ''idle__c0'', [])"
  by eval

(* Counterexample: an edge outside the sync set is not dropped; it moves on its own in every state of the other side,
   and the other side's state variables stay unchanged. *)
lemma "(case parallel [] cb cu of Ok m \<Rightarrow> length (m_edges m) | Err e \<Rightarrow> 0) = 8"
  by eval

lemma "(case parallel [] cu cb of Ok m \<Rightarrow> e_post (hd (m_edges m)) | Err e \<Rightarrow> Conj []) =
  Conj [Opaque [T ''True''], unchanged ''n_2'']"
  by eval

(* Instance events against plain events. A plain receive takes the pair of the key and the local value. *)
abbreviation cp :: "string \<Rightarrow> ist" where "cp v \<equiv> ChanParam v v"
definition w3 :: ist where "w3 = Opaque [T ''w'']"

lemma "unify (Inst ''rs'' ''k'' (Recv ''c'' ''x'')) (Recv ''c'' ''y'') =
         Some (Inst ''rs'' ''k'' (Recv ''c'' ''x''), [], [], [(''y'', Tuple (cp ''k'') (cp ''x''))])"
      "unify (Recv ''c'' ''y'') (Inst ''rs'' ''k'' (Send ''c'' (Opaque [pre ''n'']))) =
         Some (Inst ''rs'' ''k'' (Send ''c'' (Opaque [pre ''n''])), [], [(''y'', Tuple (cp ''k'') (Opaque [pre ''n'']))], [])"
      "unify (Inst ''rs'' ''k'' (EvName ''c'')) (Recv ''c'' ''y'') = Some (Inst ''rs'' ''k'' (EvName ''c''), [], [], [(''y'', cp ''k'')])"
      "unify (Inst ''rs'' ''k'' (Inst ''xs'' ''j'' (Recv ''c'' ''x''))) (Recv ''c'' ''y'') =
         Some (Inst ''rs'' ''k'' (Inst ''xs'' ''j'' (Recv ''c'' ''x'')), [], [], [(''y'', Tuple (cp ''k'') (Tuple (cp ''j'') (cp ''x'')))])"
  by eval+

(* A plain send or literal decides the instance: its received parts become projections of the sent value,
   and its determined parts become guards; the composed event is the plain send. *)
lemma "unify (Inst ''rs'' ''k'' (Recv ''c'' ''x'')) (Send ''c'' w3) = Some (Send ''c'' w3, [], [(''k'', Fst w3), (''x'', Snd w3)], [])"
      "unify (Send ''c'' w3) (Inst ''rs'' ''k'' (Send ''c'' (Opaque [pre ''n'']))) =
         Some (Send ''c'' w3, [Equal (Opaque [pre ''n'']) (Snd w3)], [], [(''k'', Fst w3)])"
      "unify (Inst ''rs'' ''k'' (EvName ''c'')) (Chan ''c'' w3) = Some (Chan ''c'' w3, [], [(''k'', w3)], [])"
      "unify (Inst ''rs'' ''k'' (Inst ''xs'' ''j'' (Recv ''c'' ''x''))) (Send ''c'' w3) =
         Some (Send ''c'' w3, [], [(''k'', Fst w3), (''j'', Fst (Snd w3)), (''x'', Snd (Snd w3))], [])"
  by eval+

(* Two instance events: the keys are unified, the right one renamed to the left one, simultaneously with the local parts. *)
lemma "unify (Inst ''rs'' ''k'' (Recv ''c'' ''x'')) (Inst ''qs'' ''x'' (Recv ''c'' ''k'')) =
         Some (Inst ''rs'' ''k'' (Recv ''c'' ''x''), [], [], [(''x'', cp ''k''), (''k'', cp ''x'')])"
      "substs [(''x'', cp ''k''), (''k'', cp ''x'')] (Conj [cp ''x'', cp ''k'']) = Conj [cp ''k'', cp ''x'']"
  by eval+

(* Counterexample: an instance event and a plain event without a value do not unify, and parallel composition
   reports the name instead of dropping both edges. *)
definition ev_coin :: model where
  "ev_coin = cu\<lparr>m_channels := [], m_edges := [(hd (m_edges cu))\<lparr>e_event := EvName ''coin''\<rparr>]\<rparr>"
lemma "unify (Inst ''rs'' ''k'' (Recv ''c'' ''x'')) (EvName ''c'') = None"
      "parallel [''coin''] cb ev_coin = Err ''an event and a channel share a name''"
      "parallel [''coin''] cb cu \<noteq> Err ''an event and a channel share a name''"
  by eval+

(* Counterexample: state IDs that collide once joined by __ are an error, not a silent merge. *)
definition collide :: "string \<Rightarrow> model" where
  "collide i = cu\<lparr>m_states := [(i, \<lparr>st_name = i, st_parent = None, st_vars = []\<rparr>)], m_edges := []\<rparr>"
lemma "parallel [] (cu\<lparr>m_states := [(''a__b'', \<lparr>st_name = ''x'', st_parent = None, st_vars = []\<rparr>),
                                     (''a'', \<lparr>st_name = ''y'', st_parent = None, st_vars = []\<rparr>)], m_edges := []\<rparr>)
                     (cu\<lparr>m_states := [(''c'', \<lparr>st_name = ''z'', st_parent = None, st_vars = []\<rparr>),
                                     (''b__c'', \<lparr>st_name = ''w'', st_parent = None, st_vars = []\<rparr>)], m_edges := []\<rparr>)
       = Err ''state ID collision''"
  by eval

(* Counterexample: a channel whose type differs between the operands is an error. *)
lemma "parallel [''coin''] cb (cu\<lparr>m_channels := [(''coin'', TyName ''int'')]\<rparr>) = Err ''channel type mismatch''"
  by eval

(* The renaming keeps the two sides apart: a left name never equals a right name. *)
lemma rename_apart: "v @ ''_1'' \<noteq> w @ ''_2''"
proof
  assume "v @ ''_1'' = w @ ''_2''"
  then have "last (v @ ''_1'') = last (w @ ''_2'')" by simp
  then show False by simp
qed

(* The receipts (validation/promotion-single/input.json). *)
definition rc_local :: local_model where
  "rc_local = Local
     [(''pending'', \<lparr>st_name = ''Pending'', st_parent = None, st_vars = [(''amount'', nat_ty)]\<rparr>),
      (''accepted'', \<lparr>st_name = ''Accepted'', st_parent = None, st_vars = [(''amount'', nat_ty)]\<rparr>)]
     [(''arrive'', nat_ty)]
     [\<lparr>ls_name = ln ''[*]'' ''arrive?v'' ''pending'', ls_dst = ''pending'', ls_event = Recv ''arrive'' ''v'',
        ls_guard = Opaque [T ''0 < '', prm ''v''], ls_post = Opaque [post ''amount'', T '' = '', prm ''v'']\<rparr>]
     [\<lparr>e_name = ln ''pending'' ''accept'' ''accepted'', e_src = ''pending'', e_dst = ''accepted'', e_event = EvName ''accept'',
        e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''], e_reads = None, e_writes = None\<rparr>,
      \<lparr>e_name = ln ''pending'' ''tau'' ''pending'', e_src = ''pending'', e_dst = ''pending'', e_event = Tau None,
        e_guard = Opaque [T ''100 < '', pre ''amount''], e_post = Opaque [post ''amount'', T '' = 100''],
        e_reads = None, e_writes = None\<rparr>]
     [\<lparr>le_name = ln ''accepted'' ''remove'' ''[*]'', le_src = ''accepted'', le_event = EvName ''remove'', le_guard = Opaque [T ''True'']\<rparr>]
     [] []"

definition rc_promote :: promote where
  "rc_promote = Promote ''running'' ''receipts'' ''k'' (TyName ''ReceiptId'') (Some rc_local) []"

definition rc :: model where
  "rc = \<lparr>m_states = [(''running'', \<lparr>st_name = ''Running'', st_parent = None, st_vars = [(''receipts'', TyName ''dict'')]\<rparr>),
                    (''runningReceipts'', \<lparr>st_name = ''receipts'', st_parent = Some ''running'', st_vars = []\<rparr>)],
     m_channels = [], m_start = \<lparr>s_name = dn ''[*]'' ''receipts = empty'' ''running'', s_dst = ''running'', s_post = Opaque [post ''receipts'', T '' = empty'']\<rparr>,
     m_edges = [], m_ends = [], m_promotes = [(''runningReceipts'', rc_promote)], m_syncs = []\<rparr>"

definition rc_out :: "model result" where "rc_out = promote rc"

(* promotion-single: the promote state goes, four self-loops on running appear, with the events and channels of
   validation/promotion-single/output.json. *)
lemma "(case rc_out of Ok m \<Rightarrow> (map fst (m_states m), map (\<lambda>e. (e_src e, e_dst e, e_event e)) (m_edges m), m_channels m)
                      | Err e \<Rightarrow> ([], [], [])) =
  ([''running''],
   [(''running'', ''running'', Recv ''arrive'' ''v''), (''running'', ''running'', Recv ''accept'' ''k''),
    (''running'', ''running'', Tau (Some (Recv ''tau'' ''k''))), (''running'', ''running'', Recv ''remove'' ''k'')],
   [(''arrive'', TyTuple (TyName ''ReceiptId'') nat_ty), (''accept'', TyName ''ReceiptId''),
    (''tau'', TyName ''ReceiptId''), (''remove'', TyName ''ReceiptId'')])"
  by eval

(* The creating edge requires the instance to be absent and puts it at its destination. *)
lemma "(case rc_out of Ok m \<Rightarrow> (e_guard (hd (m_edges m)), e_post (hd (m_edges m))) | Err e \<Rightarrow> (Conj [], Conj [])) =
  (Conj [Absent (PreVar ''receipts'' ''receipts'') (Fst (ChanParam ''v'' ''v'')),
         Opaque [T ''0 < '', Sub (Snd (ChanParam ''v'' ''v''))]],
   Conj [Conj [At (PostVar ''receipts'' ''receipts'') (Fst (ChanParam ''v'' ''v'')) ''pending'',
               Opaque [Sub (Member (Snd (Subscript (PostVar ''receipts'' ''receipts'') (Fst (ChanParam ''v'' ''v'')))) ''amount''),
                       T '' = '', Sub (Snd (ChanParam ''v'' ''v''))],
               Others (PostVar ''receipts'' ''receipts'') (PreVar ''receipts'' ''receipts'') (Fst (ChanParam ''v'' ''v''))],
         Conj []])"
  by eval

(* Counterexample: two promotions whose local diagrams give one channel different types are an error unless synced. *)
definition rc2 :: model where
  "rc2 = rc\<lparr>m_states := m_states rc @ [(''shelf'', \<lparr>st_name = ''s'', st_parent = Some ''running'', st_vars = []\<rparr>)],
           m_promotes := m_promotes rc @ [(''shelf'', Promote ''running'' ''shelves'' ''j'' (TyName ''ShelfId'') (Some rc_local) [])]\<rparr>"
lemma "promote rc2 = Err ''channel type clash between promotions''"
  by eval

(* Synced, the clash goes: one combined edge per pair, its parameter the nested pair. *)
lemma "(case promote (rc2\<lparr>m_syncs := [(''arrive'', [(''receipts'', ''k''), (''shelves'', ''j'')]),
                                        (''accept'', [(''receipts'', ''k''), (''shelves'', ''j'')]),
                                        (''remove'', [(''receipts'', ''k''), (''shelves'', ''j'')])]\<rparr>)
        of Ok m \<Rightarrow> map_of (m_channels m) ''arrive'' | Err e \<Rightarrow> None) =
  Some (TyTuple (TyTuple (TyName ''ReceiptId'') nat_ty) (TyTuple (TyName ''ShelfId'') nat_ty))"
  by eval

(* A local diagram that promotes two dictionaries in its state shelf (nested Promotion), with its own syncs. *)
definition nest_local :: "sync list \<Rightarrow> local_model" where
  "nest_local sy = Local
     [(''shelf'', \<lparr>st_name = ''Shelf'', st_parent = None, st_vars = [(''receipts'', TyName ''dict''), (''shelves'', TyName ''dict'')]\<rparr>),
      (''shelfR'', \<lparr>st_name = ''receipts'', st_parent = Some ''shelf'', st_vars = []\<rparr>),
      (''shelfS'', \<lparr>st_name = ''shelves'', st_parent = Some ''shelf'', st_vars = []\<rparr>)]
     [] [] [] []
     [(''shelfR'', Promote ''shelf'' ''receipts'' ''k'' (TyName ''ReceiptId'') (Some rc_local) []),
      (''shelfS'', Promote ''shelf'' ''shelves'' ''j'' (TyName ''ShelfId'') (Some rc_local) [])]
     sy"

(* Counterexample: a local diagram's syncs are not dropped; without them its two dictionaries clash,
   with them the synced channel is the nested pair, as in the enclosing diagram. *)
lemma "flatten (nest_local []) = Err ''channel type clash between promotions''"
  by eval

lemma "(case flatten (nest_local [(c, [(''receipts'', ''k''), (''shelves'', ''j'')]). c \<leftarrow> [''arrive'', ''accept'', ''remove'']])
        of Ok L \<Rightarrow> (map_of (l_channels L) ''arrive'', l_promotes L, l_syncs L) | Err e \<Rightarrow> (None, [], [])) =
  (Some (TyTuple (TyTuple (TyName ''ReceiptId'') nat_ty) (TyTuple (TyName ''ShelfId'') nat_ty)), [], [])"
  by eval

(* Counterexample: tau cannot be synced. *)
lemma "promote (rc\<lparr>m_syncs := [(''tau'', [(''receipts'', ''k'')])]\<rparr>) = Err ''tau cannot be synced''"
  by eval

(* Counterexample: a sync combines the edges of one dictionary at least; one with none is an error, not a channel of no type. *)
lemma "promote (rc\<lparr>m_syncs := [(''accept'', [])]\<rparr>) = Err ''a sync needs a dictionary''"
  by eval

(* Counterexample: constrain e?q matches the receive edges on e only, and binds q to the lifted parameter. *)
lemma "(case promote (rc\<lparr>m_promotes := [(''runningReceipts'', Promote ''running'' ''receipts'' ''k'' (TyName ''ReceiptId'')
                                          (Some rc_local) [(CRecv ''arrive'' ''q'', Opaque [prm ''q'', T '' ok''])])]\<rparr>)
        of Ok m \<Rightarrow> map (\<lambda>e. length (case e_guard e of Conj gs \<Rightarrow> gs | g \<Rightarrow> [g])) (m_edges m) | Err e \<Rightarrow> []) = [3, 2, 2, 2]"
  by eval

section \<open>Hints\<close>

definition hinted :: "edge \<Rightarrow> edge" where
  "hinted e = e\<lparr>e_reads := Some [''n''], e_writes := Some [''n'']\<rparr>"

definition cbh :: model where "cbh = cb\<lparr>m_edges := map hinted (m_edges cb)\<rparr>"

definition hints :: "model result \<Rightarrow> (var_name list option \<times> var_name list option) list" where
  "hints r = (case r of Ok m \<Rightarrow> map (\<lambda>e. (e_reads e, e_writes e)) (m_edges m) | Err e \<Rightarrow> [])"

(* parallel: an edge moving alone keeps its own hints, renamed; the frame n_2' = n_2 of the other side
   neither reads nor writes n_2, so n_2 is in neither. *)
lemma "(case parallel [] cbh cbh of Ok m \<Rightarrow> (e_reads (hd (m_edges m)), e_writes (hd (m_edges m)), e_post (hd (m_edges m)))
        | Err e \<Rightarrow> (None, None, Conj [])) =
  (Some [''n_1''], Some [''n_1''], Conj [rename ''_1'' (e_post cb_e0), unchanged ''n_2''])"
  by eval

(* parallel: a synced edge has the union of the two edges' hints. *)
lemma "hints (parallel [''coin'', ''vend''] cbh (cbh\<lparr>m_ends := []\<rparr>)) =
  [(Some [''n_1'', ''n_2''], Some [''n_1'', ''n_2'']), (Some [''n_1'', ''n_2''], Some [''n_1'', ''n_2''])]"
  by eval

(* Counterexample: a synced edge one of whose edges declares no hints declares none, not the other edge's. *)
lemma "hints (parallel [''coin'', ''vend''] cbh cu) = [(None, None), (None, None)]"
  by eval

(* hide keeps the hints. *)
lemma "hints (hide [''vend''] cbh) = hints (Ok cbh)"
  by eval

(* A self-loop of the receipt that declares it changes nothing. *)
definition ping :: edge where
  "ping = \<lparr>e_name = ln ''pending'' ''ping'' ''pending'', e_src = ''pending'', e_dst = ''pending'', e_event = EvName ''ping'',
     e_guard = Opaque [T ''True''], e_post = Opaque [post ''amount'', T '' = '', pre ''amount''],
     e_reads = Some [], e_writes = Some []\<rparr>"

definition rc_with :: "edge list \<Rightarrow> (constrain_form \<times> ist) list \<Rightarrow> model" where
  "rc_with es cs = rc\<lparr>m_promotes := [(''runningReceipts'', Promote ''running'' ''receipts'' ''k'' (TyName ''ReceiptId'')
     (Some (Local (l_states rc_local) (l_channels rc_local) (l_starts rc_local) (l_edges rc_local @ es) (l_ends rc_local) [] []))
     cs)]\<rparr>"

(* promote: a lifted edge reads the dictionary, and writes it unless the instance stays in its local state with
   its local state variables declared unchanged; ping writes nothing. Counterexample: the tau self-loop on pending
   declares no writes, so it may change the instance and writes the dictionary. *)
lemma "hints (promote (rc_with [ping] [])) =
  [(Some [''receipts''], Some [''receipts'']), (Some [''receipts''], Some [''receipts'']),
   (Some [''receipts''], Some [''receipts'']), (Some [''receipts''], Some []), (Some [''receipts''], Some [''receipts''])]"
  by eval

(* Counterexample: a constrain's guard may read any state variable, so the edges it applies to declare no reads. *)
lemma "hints (promote (rc_with [] [(CRecv ''arrive'' ''q'', Opaque [prm ''q'', T '' ok''])])) =
  [(None, Some [''receipts'']), (Some [''receipts''], Some [''receipts'']),
   (Some [''receipts''], Some [''receipts'']), (Some [''receipts''], Some [''receipts''])]"
  by eval

(* promote: an edge combined by a sync has the union of its edges' hints. *)
lemma "(case promote (rc2\<lparr>m_syncs := [(c, [(''receipts'', ''k''), (''shelves'', ''j'')]). c \<leftarrow> [''arrive'', ''accept'', ''remove'']]\<rparr>) of
          Ok m \<Rightarrow> [(e_reads e, e_writes e). e \<leftarrow> m_edges m, e_event e = Recv ''accept'' ''accept'']
        | Err e \<Rightarrow> []) =
  [(Some [''receipts'', ''shelves''], Some [''receipts'', ''shelves''])]"
  by eval

section \<open>Edge names\<close>

lemma comp1_eq: "concat (map (\<lambda>y. if P y then [f y] else []) ys) = map f (filter P ys)"
  by (induct ys) auto

lemma comp2_eq:
  "[f x y. x \<leftarrow> xs, y \<leftarrow> ys, P x y] = map (\<lambda>(x, y). f x y) (filter (\<lambda>(x, y). P x y) (List.product xs ys))"
  by (induct xs) (auto simp: comp1_eq filter_map comp_def)

lemma distinct_comp2:
  assumes "distinct xs" "distinct ys" "inj_on (\<lambda>(x, y). f x y) (set xs \<times> set ys)"
  shows "distinct [f x y. x \<leftarrow> xs, y \<leftarrow> ys, P x y]"
proof -
  have "distinct (filter (\<lambda>(x, y). P x y) (List.product xs ys))"
    using assms(1,2) by (simp add: distinct_product)
  moreover have "inj_on (\<lambda>(x, y). f x y) (set (filter (\<lambda>(x, y). P x y) (List.product xs ys)))"
    using assms(3) by (rule inj_on_subset) auto
  ultimately show ?thesis by (simp only: comp2_eq distinct_map)
qed

lemma sync_edge_name: "sync_edge a b = Some e \<Longrightarrow> e_name e = Synced (e_name a) (e_name b)"
  by (auto simp: sync_edge_def split: option.splits prod.splits)

lemma synced_names:
  "map e_name [e. a \<leftarrow> xs, b \<leftarrow> ys, synced S a, synced S b, e \<leftarrow> (case sync_edge a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
   = [Synced (e_name a) (e_name b). a \<leftarrow> xs, b \<leftarrow> ys, synced S a \<and> synced S b \<and> sync_edge a b \<noteq> None]"
proof (induct xs)
  case Nil then show ?case by simp
next
  case (Cons a xs)
  have "map e_name [e. b \<leftarrow> ys, synced S a, synced S b, e \<leftarrow> (case sync_edge a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
        = [Synced (e_name a) (e_name b). b \<leftarrow> ys, synced S a \<and> synced S b \<and> sync_edge a b \<noteq> None]"
    by (induct ys) (auto simp: sync_edge_name split: option.splits cong: if_cong)
  with Cons show ?case by (simp cong: if_cong)
qed

lemma left_names:
  "map e_name [left_edge a r. a \<leftarrow> xs, \<not> synced S a, r \<leftarrow> ys] = [OnRight (e_name a) (fst r). a \<leftarrow> xs, r \<leftarrow> ys, \<not> synced S a]"
  by (induct xs) (auto simp: left_edge_def comp1_eq)

lemma right_names:
  "map e_name [right_edge l b. l \<leftarrow> xs, b \<leftarrow> ys, \<not> synced S b] = [OnLeft (fst l) (e_name b). l \<leftarrow> xs, b \<leftarrow> ys, \<not> synced S b]"
  by (induct xs) (auto simp: right_edge_def comp1_eq)

lemma distinct_names: "distinct (map e_name es) \<Longrightarrow> distinct es \<and> inj_on e_name (set es)"
  by (simp add: distinct_map)

(* parallel names its edges apart: if the edge names and the state IDs of each operand are distinct,
   so are the edge names of the composition. *)
theorem parallel_names_distinct:
  assumes ok: "parallel S L R = Ok M"
    and dl: "distinct (map e_name (m_edges L))" and dr: "distinct (map e_name (m_edges R))"
    and sl: "distinct (map fst (m_states L))" and sr: "distinct (map fst (m_states R))"
  shows "distinct (map e_name (m_edges M))"
proof -
  let ?A = "[Synced (e_name a) (e_name b). a \<leftarrow> m_edges L, b \<leftarrow> m_edges R, synced S a \<and> synced S b \<and> sync_edge a b \<noteq> None]"
  let ?B = "[OnRight (e_name a) (fst r). a \<leftarrow> m_edges L, r \<leftarrow> m_states R, \<not> synced S a]"
  let ?C = "[OnLeft (fst l) (e_name b). l \<leftarrow> m_states L, b \<leftarrow> m_edges R, \<not> synced S b]"
  from ok have "map e_name (m_edges M) = ?A @ ?B @ ?C"
    by (auto simp: parallel_def synced_names left_names right_names Let_def split: if_splits)
  moreover have "distinct ?A"
    using distinct_names[OF dl] distinct_names[OF dr] by (intro distinct_comp2) (auto simp: inj_on_def)
  moreover have "distinct ?B"
    using distinct_names[OF dl] sr by (intro distinct_comp2) (auto simp: inj_on_def distinct_map)
  moreover have "distinct ?C"
    using distinct_names[OF dr] sl by (intro distinct_comp2) (auto simp: inj_on_def distinct_map)
  moreover have "set ?A \<inter> set ?B = {}" "set ?A \<inter> set ?C = {}" "set ?B \<inter> set ?C = {}"
    by auto
  ultimately show ?thesis by auto
qed

(* A diagram with one state s and one self-loop on it. *)
definition one_loop :: "state_id \<Rightarrow> model" where
  "one_loop s = cu\<lparr>m_states := [(s, \<lparr>st_name = s, st_parent = None, st_vars = []\<rparr>)],
     m_start := \<lparr>s_name = Drawn [] ''[*]'' [] s, s_dst = s, s_post = Opaque [T ''True'']\<rparr>,
     m_edges := [\<lparr>e_name = dn s ''vend'' s, e_src = s, e_dst = s, e_event = EvName ''vend'',
                   e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''], e_reads = None, e_writes = None\<rparr>]\<rparr>"

(* Counterexample: the IDs that joined two IDs by __ collided. With the edge IDs s and u, the left edge moving in
   the right state u and the right edge moving in the left state s both got s__u. Their names differ. *)
lemma "(case parallel [] (one_loop ''s'') (one_loop ''u'') of Ok m \<Rightarrow> map e_name (m_edges m) | Err e \<Rightarrow> []) =
  [OnRight (dn ''s'' ''vend'' ''s'') ''u'', OnLeft ''s'' (dn ''u'' ''vend'' ''u'')]"
  by eval

(* One dictionary moved in two states; pausedReceipts has no body. *)
definition rc3 :: model where
  "rc3 = rc\<lparr>m_states := m_states rc @
       [(''paused'', \<lparr>st_name = ''Paused'', st_parent = None, st_vars = [(''receipts'', TyName ''dict'')]\<rparr>),
        (''pausedReceipts'', \<lparr>st_name = ''receipts'', st_parent = Some ''paused'', st_vars = []\<rparr>)],
     m_promotes := m_promotes rc @ [(''pausedReceipts'', Promote ''paused'' ''receipts'' ''k'' (TyName ''ReceiptId'') None [])]\<rparr>"

(* Counterexample: the IDs that joined the dictionary and the local edge's ID gave the two lifted copies of a local
   edge one ID. Their names differ by the promote state. *)
lemma "(case promote rc3 of Ok m \<Rightarrow> map e_name (m_edges m) | Err e \<Rightarrow> []) =
  [Lifted j n. j \<leftarrow> [''runningReceipts'', ''pausedReceipts''],
     n \<leftarrow> [ln ''[*]'' ''arrive?v'' ''pending'', ln ''pending'' ''accept'' ''accepted'', ln ''pending'' ''tau'' ''pending'',
          ln ''accepted'' ''remove'' ''[*]'']]"
  by eval

end
