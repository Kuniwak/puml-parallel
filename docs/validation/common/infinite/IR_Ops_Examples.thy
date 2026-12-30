(* The examples of validation/{hide,parallel,promotion-single} run through the operations of IR_Ops_Spec,
   and counterexamples that the operations reject or keep. *)
theory IR_Ops_Examples imports IR_Ops_Spec begin

abbreviation T :: "string \<Rightarrow> part" where "T s \<equiv> Text s"
(* The identifiers, whether the isabelle glue's parse reads them or an operation renames or generates them. *)
abbreviation cp :: "string \<Rightarrow> ist" where "cp v \<equiv> RecvVar v"
abbreviation pre :: "string \<Rightarrow> part" where "pre v \<equiv> Sub (PreVar v)"
abbreviation post :: "string \<Rightarrow> part" where "post v \<equiv> Sub (PostVar v)"
abbreviation prm :: "string \<Rightarrow> part" where "prm v \<equiv> Sub (cp v)"

definition nat_ty :: ty where "nat_ty = TyName ''nat''"

(* The name of an edge drawn in the enclosing diagram, and in the local diagram of runningReceipts. *)
abbreviation dn :: "string \<Rightarrow> string \<Rightarrow> string \<Rightarrow> edge_name" where "dn s l t \<equiv> Written [] s [l] t"
abbreviation ln :: "string \<Rightarrow> string \<Rightarrow> string \<Rightarrow> edge_name" where "ln s l t \<equiv> Written [''runningReceipts''] s [l] t"

(* The coin box (validation/hide/input.json). *)
definition cb_e0 :: edge where
  "cb_e0 = \<lparr>e_name = dn ''idle'' ''coin?x'' ''idle'', e_src = ''idle'', e_dst = ''idle'', e_pattern = Recv ''coin'' ''x'',
     e_guard = Opaque [T ''0 < '', prm ''x'', T '' & '', pre ''n'', T '' + '', prm ''x'', T '' <= 3''],
     e_post = Opaque [post ''n'', T '' = '', pre ''n'', T '' + '', prm ''x''], e_reads = [''n''], e_writes = [''n'']\<rparr>"
definition cb_e1 :: edge where
  "cb_e1 = \<lparr>e_name = dn ''idle'' ''vend'' ''done'', e_src = ''idle'', e_dst = ''done'', e_pattern = EvName ''vend'',
     e_guard = Opaque [T ''2 <= '', pre ''n''], e_post = Opaque [post ''n'', T '' = '', pre ''n'', T '' - 2''],
     e_reads = [''n''], e_writes = [''n'']\<rparr>"
definition cb :: ir where
  "cb = \<lparr>ir_states = [(''idle'', \<lparr>st_name = ''Idle'', st_parent = None, st_vars = [(''n'', nat_ty)]\<rparr>),
                    (''done'', \<lparr>st_name = ''Done'', st_parent = None, st_vars = [(''n'', nat_ty)]\<rparr>)],
     ir_channels = [(''coin'', nat_ty)],
     ir_start = \<lparr>s_name = dn ''[*]'' ''n = 0'' ''idle'', s_dst = ''idle'', s_post = Opaque [post ''n'', T '' = 0'']\<rparr>,
     ir_edges = [cb_e0, cb_e1], ir_ends = [\<lparr>t_name = Written [] ''done'' [] ''[*]'', t_src = ''done''\<rparr>], ir_promotes = [], ir_syncs = []\<rparr>"

(* hide: vend becomes tau with vend as its original; nothing else changes (validation/hide/output.json). *)
lemma "hide [''vend''] cb = Ok (cb\<lparr>ir_edges := [cb_e0, cb_e1\<lparr>e_pattern := Tau (Some (EvName ''vend''))\<rparr>]\<rparr>)"
  by eval

(* The customer (validation/parallel/input.json, right operand). *)
definition cu :: ir where
  "cu = \<lparr>ir_states = [(''c0'', \<lparr>st_name = ''C0'', st_parent = None, st_vars = []\<rparr>),
                    (''c1'', \<lparr>st_name = ''C1'', st_parent = None, st_vars = []\<rparr>)],
     ir_channels = [(''coin'', nat_ty)],
     ir_start = \<lparr>s_name = Written [] ''[*]'' [] ''c0'', s_dst = ''c0'', s_post = Opaque [T ''True'']\<rparr>,
     ir_edges = [\<lparr>e_name = dn ''c0'' ''coin!3'' ''c1'', e_src = ''c0'', e_dst = ''c1'', e_pattern = Send ''coin'' (Opaque [T ''3'']),
                  e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''], e_reads = [], e_writes = []\<rparr>,
                \<lparr>e_name = dn ''c1'' ''vend'' ''c1'', e_src = ''c1'', e_dst = ''c1'', e_pattern = EvName ''vend'',
                  e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''], e_reads = [], e_writes = []\<rparr>],
     ir_ends = [], ir_promotes = [], ir_syncs = []\<rparr>"

definition par_out :: "ir result" where "par_out = parallel [''coin'', ''vend''] cb cu"

(* parallel: the two edges of validation/parallel/output.json, with x replaced by the sent 3 and n renamed n_1. *)
lemma "(case par_out of Ok m \<Rightarrow> map (\<lambda>e. (e_src e, e_dst e, e_pattern e)) (ir_edges m) | Err e \<Rightarrow> []) =
  [(''idle__c0'', ''idle__c1'', Send ''coin'' (Opaque [T ''3''])), (''idle__c1'', ''done__c1'', EvName ''vend'')]"
  by eval

lemma "(case par_out of Ok m \<Rightarrow> e_guard (hd (ir_edges m)) | Err e \<Rightarrow> Conj []) =
  Conj [Opaque [T ''0 < '', Sub (Opaque [T ''3'']), T '' & '', pre ''n_1'', T '' + '', Sub (Opaque [T ''3'']), T '' <= 3''],
        Opaque [T ''True'']]"
  by eval

lemma "(case par_out of Ok m \<Rightarrow> (map fst (ir_states m), s_dst (ir_start m), ir_ends m) | Err e \<Rightarrow> ([], [], [])) =
  ([''idle__c0'', ''idle__c1'', ''done__c0'', ''done__c1''], ''idle__c0'', [])"
  by eval

(* The posts of parallel are conjoins: each side's post, renamed apart and its vars renamed (renamevars) into those of the
   product state. The coin box's post gives n, which is n_1 of the product state; the customer's post gives no variable. *)
lemma "(case par_out of Ok m \<Rightarrow> (s_post (ir_start m), e_post (hd (ir_edges m))) | Err e \<Rightarrow> (Conj [], Conj [])) =
  (Conjoin [RenameVars (Opaque [post ''n_1'', T '' = 0'']) [(''n'', ''n_1'')], RenameVars (Opaque [T ''True'']) []],
   Conjoin [RenameVars (Opaque [post ''n_1'', T '' = '', pre ''n_1'', T '' + '', Sub (Opaque [T ''3''])]) [(''n'', ''n_1'')],
            RenameVars (Opaque [T ''True'']) []])"
  by eval

(* Counterexample: an edge outside the sync set is not dropped; it moves on its own in every state of the other side,
   and the other side's state variables keep their values. *)
lemma "(case parallel [] cb cu of Ok m \<Rightarrow> length (ir_edges m) | Err e \<Rightarrow> 0) = 8"
  by eval

lemma "(case parallel [] cu cb of Ok m \<Rightarrow> e_post (hd (ir_edges m)) | Err e \<Rightarrow> Conj []) =
  Conjoin [RenameVars (Opaque [T ''True'']) [], keep_var ''n_2'']"
  by eval

(* Counterexample: a receive and an event pattern of the same name without a value do not unify, and parallel composition
   reports the name instead of dropping both edges. *)
definition ev_coin :: ir where
  "ev_coin = cu\<lparr>ir_channels := [], ir_edges := [(hd (ir_edges cu))\<lparr>e_pattern := EvName ''coin''\<rparr>]\<rparr>"
lemma "unify_patterns (Recv ''c'' ''x'') (EvName ''c'') = None"
      "parallel [''coin''] cb ev_coin = Err ''an event and a channel share a name''"
      "parallel [''coin''] cb cu \<noteq> Err ''an event and a channel share a name''"
  by eval+

(* Counterexample: an event in one operand and a channel of the same name in the other are an error unsynced too:
   the composition would have the name both as an event and as a channel. *)
lemma "parallel [] cb ev_coin = Err ''an event and a channel share a name''"
      "parallel [] ev_coin cb = Err ''an event and a channel share a name''"
      "parallel [] cb cu \<noteq> Err ''an event and a channel share a name''"
  by eval+

(* Counterexample: an event hidden in one operand and a channel of the same name in the other are an error too. Giving
   the hidden event another name before the composition lets the two compose. *)
definition hid_coin :: ir where
  "hid_coin = (case hide [''coin''] ev_coin of Ok m \<Rightarrow> m | Err _ \<Rightarrow> ev_coin)"
lemma "map e_pattern (ir_edges hid_coin) = [Tau (Some (EvName ''coin''))]"
      "parallel [] cb hid_coin = Err ''an event and a channel share a name''"
      "case rename [(''coin'', ''cu_coin'')] hid_coin of Ok m \<Rightarrow> (case parallel [] cb m of Ok _ \<Rightarrow> True | Err _ \<Rightarrow> False) | Err _ \<Rightarrow> False"
  by eval+

(* rename: coin becomes money in the channels and on the edges, and the names are renamed at once. *)
lemma "rename [(''coin'', ''money'')] cb = Ok (cb\<lparr>ir_channels := [(''money'', nat_ty)],
         ir_edges := [cb_e0\<lparr>e_pattern := Recv ''money'' ''x''\<rparr>, cb_e1]\<rparr>)"
      "rename [] cb = Ok cb"
      "rename_pattern [(''a'', ''b''), (''b'', ''a'')] (EvName ''a'') = EvName ''b''"
      "rename_pattern [(''a'', ''b''), (''b'', ''a'')] (EvName ''b'') = EvName ''a''"
  by eval+

(* Counterexamples: renaming one pair after the other does not swap the two names; a name that is renamed twice, that
   the diagram lacks, or whose new name is no name, and an event and a channel renamed to one name are errors. *)
lemma "rename_pattern [(''b'', ''a'')] (rename_pattern [(''a'', ''b'')] (EvName ''a'')) \<noteq> EvName ''b''"
      "rename [(''coin'', ''a''), (''coin'', ''b'')] cb = Err ''a name is renamed twice''"
      "rename [(''ping'', ''a'')] cb = Err ''a renamed name is neither an event nor a channel''"
      "rename [(''coin'', ''tau'')] cb = Err ''a new name is not a name''"
      "rename [(''coin'', ''tick'')] cb = Err ''a new name is not a name''"
      "rename [(''coin'', ''1st'')] cb = Err ''a new name is not a name''"
      "rename [(''vend'', ''coin'')] cb = Err ''an event and a channel share a name''"
      "rename [(''vend'', ''coin''), (''coin'', ''vend'')] cb \<noteq> Err ''an event and a channel share a name''"
      "rename [(''flag'', ''coin'')] (cb\<lparr>ir_channels := [(''coin'', nat_ty), (''flag'', TyName ''bool'')]\<rparr>) = Err ''channel type mismatch''"
      "rename [(''bill'', ''coin'')] (cb\<lparr>ir_channels := [(''coin'', nat_ty), (''bill'', nat_ty)]\<rparr>) = Ok cb"
  by eval+

(* A hidden or a synced name that no operand has as an event without a value or as a channel gives Err. The kinds
   that the composition tree writes do not reach the functions, which take names only. *)
lemma "hide [''ping''] cb = Err ''a hidden name is neither an event nor a channel''"
      "parallel_all [''ping''] cb [cu] = Err ''a synced name is neither an event nor a channel''"
      "parallel_all [''coin''] cb [] = Ok cb"
      "parallel_all [''coin'', ''vend''] cb [cu] = parallel [''coin'', ''vend''] cb cu"
  by eval+

(* Counterexample: a synced name that only the third operand has is no error, though the first two operands lack it;
   a check of the names in each composition of two diagrams would reject it. *)
definition pinger :: ir where
  "pinger = cu\<lparr>ir_edges := [(hd (ir_edges cu))\<lparr>e_pattern := EvName ''ping''\<rparr>]\<rparr>"
lemma "(case parallel_all [''ping''] cb [cu, pinger] of Ok m \<Rightarrow> True | Err e \<Rightarrow> False)"
      "\<not> list_ex (\<lambda>m. ''ping'' \<in> set (fieldless_and_channel_names m)) [cb, cu]"
  by eval+

(* Counterexample: joining two IDs by __ is not injective; (a__b, c) and (a, b__c) both gave a__b__c. parallel_state_id keeps them apart. *)
lemma "''a__b'' @ ''__'' @ ''c'' = ''a'' @ ''__'' @ ''b__c''"
  by simp
lemma "parallel_state_id ''a__b'' ''c'' \<noteq> parallel_state_id ''a'' ''b__c''"
  by eval

(* The operands whose IDs collided once joined by __ compose into four states with four distinct IDs. *)
lemma "(case parallel [] (cu\<lparr>ir_states := [(''a__b'', \<lparr>st_name = ''x'', st_parent = None, st_vars = []\<rparr>),
                                     (''a'', \<lparr>st_name = ''y'', st_parent = None, st_vars = []\<rparr>)], ir_edges := []\<rparr>)
                     (cu\<lparr>ir_states := [(''c'', \<lparr>st_name = ''z'', st_parent = None, st_vars = []\<rparr>),
                                     (''b__c'', \<lparr>st_name = ''w'', st_parent = None, st_vars = []\<rparr>)], ir_edges := []\<rparr>)
       of Ok m \<Rightarrow> map fst (ir_states m) | Err e \<Rightarrow> []) =
  [''a_u_ub__c'', ''a_u_ub__b_u_uc'', ''a__c'', ''a__b_u_uc'']"
  by eval

(* Counterexample: a channel whose type differs between the operands gives Err. *)
lemma "parallel [''coin''] cb (cu\<lparr>ir_channels := [(''coin'', TyName ''int'')]\<rparr>) = Err ''channel type mismatch''"
  by eval

(* The renaming keeps the two sides apart: a left name never equals a right name. *)
lemma add_suffix_apart: "v @ ''_1'' \<noteq> w @ ''_2''"
proof
  assume "v @ ''_1'' = w @ ''_2''"
  then have "last (v @ ''_1'') = last (w @ ''_2'')" by simp
  then show False by simp
qed

(* The receipts (validation/promotion-single/input.json). *)
definition rc_local :: local_ir where
  "rc_local = Local
     [(''pending'', \<lparr>st_name = ''Pending'', st_parent = None, st_vars = [(''amount'', nat_ty)]\<rparr>),
      (''accepted'', \<lparr>st_name = ''Accepted'', st_parent = None, st_vars = [(''amount'', nat_ty)]\<rparr>)]
     [(''arrive'', nat_ty)]
     [\<lparr>ls_name = ln ''[*]'' ''arrive?v'' ''pending'', ls_dst = ''pending'', ls_pattern = Recv ''arrive'' ''v'',
        ls_guard = Opaque [T ''0 < '', prm ''v''], ls_post = Opaque [post ''amount'', T '' = '', prm ''v'']\<rparr>]
     [\<lparr>e_name = ln ''pending'' ''accept'' ''accepted'', e_src = ''pending'', e_dst = ''accepted'', e_pattern = EvName ''accept'',
        e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''], e_reads = [''amount''], e_writes = [''amount'']\<rparr>,
      \<lparr>e_name = ln ''pending'' ''tau'' ''pending'', e_src = ''pending'', e_dst = ''pending'', e_pattern = Tau None,
        e_guard = Opaque [T ''100 < '', pre ''amount''], e_post = Opaque [post ''amount'', T '' = 100''],
        e_reads = [''amount''], e_writes = [''amount'']\<rparr>]
     [\<lparr>le_name = ln ''accepted'' ''remove'' ''[*]'', le_src = ''accepted'', le_pattern = EvName ''remove'', le_guard = Opaque [T ''True'']\<rparr>]
     [] []"

definition rc_promote :: promote where
  "rc_promote = Promote ''running'' ''receipts'' ''k'' (TyName ''ReceiptId'') (TyName ''Receipt'') (Some rc_local) []"

definition rc :: ir where
  "rc = \<lparr>ir_states = [(''running'', \<lparr>st_name = ''Running'', st_parent = None, st_vars = [(''receipts'', TyName ''dict'')]\<rparr>),
                    (''runningReceipts'', \<lparr>st_name = ''receipts'', st_parent = Some ''running'', st_vars = []\<rparr>)],
     ir_channels = [], ir_start = \<lparr>s_name = dn ''[*]'' ''receipts = empty'' ''running'', s_dst = ''running'', s_post = Opaque [post ''receipts'', T '' = empty'']\<rparr>,
     ir_edges = [], ir_ends = [], ir_promotes = [(''runningReceipts'', rc_promote)], ir_syncs = []\<rparr>"

definition rc_out :: "ir result" where "rc_out = promote_all rc"

(* A self-loop of the receipt that declares it changes nothing. *)
definition ping :: edge where
  "ping = \<lparr>e_name = ln ''pending'' ''ping'' ''pending'', e_src = ''pending'', e_dst = ''pending'', e_pattern = EvName ''ping'',
     e_guard = Opaque [T ''True''], e_post = Opaque [post ''amount'', T '' = '', pre ''amount''],
     e_reads = [], e_writes = []\<rparr>"

definition rc_with :: "edge list \<Rightarrow> (constrain_form \<times> ist) list \<Rightarrow> ir" where
  "rc_with es cs = rc\<lparr>ir_promotes := [(''runningReceipts'', Promote ''running'' ''receipts'' ''k'' (TyName ''ReceiptId'') (TyName ''Receipt'')
     (Some (Local (l_states rc_local) (l_channels rc_local @ [(''report'', nat_ty)]) (l_starts rc_local) (l_edges rc_local @ es) (l_ends rc_local) [] []))
     cs)]\<rparr>"


(* promotion-single: the promote state goes, and four self-loops on running appear. Each lifted edge receives the global value
   into k on the channel of its local event; the local tau becomes a tau whose original receives the key on the channel receipts. *)
abbreviation rk :: ist where "rk \<equiv> cp ''k''"

lemma "(case rc_out of Ok m \<Rightarrow> (map fst (ir_states m), map (\<lambda>e. (e_src e, e_dst e, e_pattern e)) (ir_edges m), ir_channels m)
                      | Err e \<Rightarrow> ([], [], [])) =
  ([''running''],
   [(''running'', ''running'', Recv ''arrive'' ''k''), (''running'', ''running'', Recv ''accept'' ''k''),
    (''running'', ''running'', Tau (Some (Recv ''receipts'' ''k''))), (''running'', ''running'', Recv ''remove'' ''k'')],
   [(''arrive'', TyTuple (TyName ''ReceiptId'') nat_ty), (''accept'', TyName ''ReceiptId''), (''receipts'', TyName ''ReceiptId''),
    (''remove'', TyName ''ReceiptId'')])"
  by eval

(* The creating edge requires the instance to be absent and puts it at its destination. The global value k is the pair of
   the key and the local value: the key is Fst k, and the local guard and post read the received value v as Snd k. *)
lemma "(case rc_out of Ok m \<Rightarrow> (e_guard (hd (ir_edges m)), e_post (hd (ir_edges m))) | Err e \<Rightarrow> (Conj [], Conj [])) =
  (Conj [Absent (PreVar ''receipts'') (Fst rk), Opaque [T ''0 < '', Sub (Snd rk)]],
   Conjoin [PutVars ''receipts'' (PostVar ''receipts'') (PreVar ''receipts'') (Fst rk) ''pending''
              (Opaque [Sub (Member (Snd (Subscript (PostVar ''receipts'') (Fst rk))) ''amount''), T '' = '', Sub (Snd rk)])])"
  by eval

(* The removing edge lifts an event without a value, so its global value k is the key. It removes the instance;
   the other instances and the other variables keep their values. *)
lemma "(case rc_out of Ok m \<Rightarrow> e_post (last (ir_edges m)) | Err e \<Rightarrow> Conj []) =
  Conjoin [RemoveVars ''receipts'' (PostVar ''receipts'') (PreVar ''receipts'') rk]"
  by eval

(* A local send becomes a receive of the pair of the key and a value, with the guard that the value is the instance's. *)
definition report :: edge where
  "report = \<lparr>e_name = ln ''accepted'' ''report!amount'' ''accepted'', e_src = ''accepted'', e_dst = ''accepted'',
     e_pattern = Send ''report'' (Opaque [pre ''amount'']), e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''],
     e_reads = [''amount''], e_writes = [''amount'']\<rparr>"
abbreviation amount_at :: "ist \<Rightarrow> ist" where
  "amount_at k \<equiv> Member (Snd (Subscript (PreVar ''receipts'') k)) ''amount''"
abbreviation amount_k :: ist where "amount_k \<equiv> amount_at (Fst rk)"

lemma "(case promote_all (rc_with [report] []) of Ok m \<Rightarrow> map (\<lambda>e. (e_pattern e, e_guard e)) (filter (\<lambda>e. e_name e = PromotionLifted ''runningReceipts'' (e_name report)) (ir_edges m))
        | Err e \<Rightarrow> []) =
  [(Recv ''report'' ''k'', Conj [AtLocal (PreVar ''receipts'') (Fst rk) ''accepted'', Opaque [T ''True''], Equal (Snd rk) (Opaque [Sub amount_k])])]"
  by eval

(* The lifted tau has no name, so no sync set synchronises it and hiding leaves it as it is. *)
lemma "pattern_name (lift_pattern ''receipts'' ''k'' (Tau None)) = None"
      "parallel_synced [''tau'', ''accept''] \<lparr>e_name = dn ''a'' ''tau'' ''a'', e_src = ''a'', e_dst = ''a'', e_pattern = lift_pattern ''receipts'' ''k'' (Tau None),
          e_guard = Conj [], e_post = Conj [], e_reads = [], e_writes = []\<rparr> = False"
  by eval+

(* A promoted send synced with an outer receive: the two receives unify, and the outer receive reads the global value k_1. *)
definition outer_rx :: ir where
  "outer_rx = cu\<lparr>ir_states := [(''o'', \<lparr>st_name = ''O'', st_parent = None, st_vars = []\<rparr>)],
     ir_channels := [(''report'', TyTuple (TyName ''ReceiptId'') nat_ty)],
     ir_start := \<lparr>s_name = Written [] ''[*]'' [] ''o'', s_dst = ''o'', s_post = Opaque [T ''True'']\<rparr>,
     ir_edges := [\<lparr>e_name = dn ''o'' ''report?y'' ''o'', e_src = ''o'', e_dst = ''o'', e_pattern = Recv ''report'' ''y'',
                   e_guard = Opaque [prm ''y'', T '' ok''], e_post = Opaque [T ''True''], e_reads = [], e_writes = []\<rparr>]\<rparr>"

lemma "(case promote_all (rc_with [report] []) of Err e \<Rightarrow> [] | Ok m \<Rightarrow>
         (case parallel [''report''] m outer_rx of Err e \<Rightarrow> [] | Ok m' \<Rightarrow>
           map (\<lambda>e. (e_pattern e, e_guard e)) (filter (\<lambda>e. pattern_name (e_pattern e) = Some ''report'') (ir_edges m')))) =
  [(Recv ''report'' ''k_1'',
    Conj [add_suffix ''_1'' (Conj [AtLocal (PreVar ''receipts'') (Fst rk) ''accepted'', Opaque [T ''True''], Equal (Snd rk) (Opaque [Sub amount_k])]),
          Opaque [prm ''k_1'', T '' ok'']])]"
  by eval

(* The channel of the lifted tau keeps the dictionary's name through parallel composition, which renames the state variable
   that holds the dictionary: the channel is receipts, the variable receipts_1. *)
lemma "(case promote_all (rc_with [report] []) of Err e \<Rightarrow> ([], None) | Ok m \<Rightarrow>
         (case parallel [''report''] m outer_rx of Err e \<Rightarrow> ([], None) | Ok m' \<Rightarrow>
           (map fst (st_vars (snd (hd (ir_states m')))), map_of (ir_channels m') ''receipts''))) =
  ([''receipts_1''], Some (TyName ''ReceiptId''))"
  by eval

(* Counterexample: a dictionary named as a channel of the enclosing diagram, or as an event or a channel of a local diagram,
   gives Err: the dictionary's name is the channel of its lifted taus. *)
lemma "promote_all (rc\<lparr>ir_channels := [(''receipts'', nat_ty)]\<rparr>) = Err ''a dictionary and a channel share a name''"
      "promote_all (rc\<lparr>ir_promotes := [(''runningReceipts'', Promote ''running'' ''arrive'' ''k'' (TyName ''ReceiptId'') (TyName ''Receipt'') (Some rc_local) [])]\<rparr>) = Err ''a dictionary and a channel share a name''"
      "promote_all (rc\<lparr>ir_promotes := [(''runningReceipts'', Promote ''running'' ''remove'' ''k'' (TyName ''ReceiptId'') (TyName ''Receipt'') (Some rc_local) [])]\<rparr>) = Err ''a dictionary and a channel share a name''"
  by eval+

(* A dictionary whose key identifier is named as a local receive, arrive?v: the received value is substituted before the
   local expressions become the instance's, so the key Fst v and the received value Snd v stay apart. *)
lemma "(case promote_all (rc\<lparr>ir_promotes := [(''runningReceipts'', Promote ''running'' ''receipts'' ''v'' (TyName ''ReceiptId'') (TyName ''Receipt'') (Some rc_local) [])]\<rparr>)
        of Ok m \<Rightarrow> [(e_pattern e, e_guard e). e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''arrive''] | Err e \<Rightarrow> []) =
  [(Recv ''arrive'' ''v'', Conj [Absent (PreVar ''receipts'') (Fst (cp ''v'')), Opaque [T ''0 < '', Sub (Snd (cp ''v''))]])]"
  by eval

(* Two promoted diagrams whose dictionaries have different key types compose in parallel: the lifted tau of each
   receives on the channel named by its dictionary, of its own key type. *)
definition tk_local :: "string \<Rightarrow> local_ir" where
  "tk_local x = Local [(''on'', \<lparr>st_name = ''On'', st_parent = None, st_vars = []\<rparr>)] []
     [\<lparr>ls_name = Written [x] ''[*]'' [''open''] ''on'', ls_dst = ''on'', ls_pattern = EvName (''open_'' @ x),
       ls_guard = Opaque [T ''True''], ls_post = Opaque [T ''True'']\<rparr>]
     [\<lparr>e_name = Written [x] ''on'' [''tau''] ''on'', e_src = ''on'', e_dst = ''on'', e_pattern = Tau None,
       e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''], e_reads = [], e_writes = []\<rparr>]
     [] [] []"
definition tk :: "string \<Rightarrow> ty \<Rightarrow> ir" where
  "tk x t = \<lparr>ir_states = [(''s'', \<lparr>st_name = ''S'', st_parent = None, st_vars = [(x, TyName ''dict'')]\<rparr>),
                         (''s'' @ x, \<lparr>st_name = x, st_parent = Some ''s'', st_vars = []\<rparr>)],
     ir_channels = [], ir_start = \<lparr>s_name = Written [] ''[*]'' [] ''s'', s_dst = ''s'', s_post = Opaque [T ''True'']\<rparr>,
     ir_edges = [], ir_ends = [], ir_promotes = [(''s'' @ x, Promote ''s'' x ''k'' t (TyName ''Item'') (Some (tk_local x)) [])], ir_syncs = []\<rparr>"

lemma "(case (promote_all (tk ''boxes'' (TyName ''BoxId'')), promote_all (tk ''bins'' (TyName ''BinId''))) of
          (Ok a, Ok b) \<Rightarrow> (case parallel [] a b of Ok m \<Rightarrow> Some (map_of (ir_channels m) ''boxes'', map_of (ir_channels m) ''bins'') | Err e \<Rightarrow> None)
        | _ \<Rightarrow> None) =
  Some (Some (TyName ''BoxId''), Some (TyName ''BinId''))"
  by eval

(* Counterexample: lifted taus that received on one channel tau would give it the two key types. *)
lemma "(case (promote_all (tk ''boxes'' (TyName ''BoxId'')), promote_all (tk ''bins'' (TyName ''BinId''))) of
          (Ok a, Ok b) \<Rightarrow> parallel [] (a\<lparr>ir_channels := [(''tau'', TyName ''BoxId'')]\<rparr>) (b\<lparr>ir_channels := [(''tau'', TyName ''BinId'')]\<rparr>)
        | (Err e, _) \<Rightarrow> Err e | (_, Err e) \<Rightarrow> Err e) = Err ''channel type mismatch''"
  by eval

(* Counterexample: two promotions whose local diagrams give one channel different types are an error unless synced. *)
definition rc2 :: ir where
  "rc2 = rc\<lparr>ir_states := ir_states rc @ [(''shelf'', \<lparr>st_name = ''s'', st_parent = Some ''running'', st_vars = []\<rparr>)],
           ir_promotes := ir_promotes rc @ [(''shelf'', Promote ''running'' ''shelves'' ''j'' (TyName ''ShelfId'') (TyName ''Shelf'') (Some rc_local) [])]\<rparr>"
lemma "promote_all rc2 = Err ''channel type clash between promotions''"
  by eval

(* GeneralisedParallelSync, the clash goes: one combined edge per pair, which receives into the ID argument name of the first
   dictionary of the sync the global value, the keys in the order of the sync and the local value innermost. *)
definition rc2s :: "sync list \<Rightarrow> ir" where "rc2s sy = rc2\<lparr>ir_syncs := sy\<rparr>"
definition both :: "string list \<Rightarrow> sync list" where "both cs = [(c, [''receipts'', ''shelves'']). c \<leftarrow> cs]"

(* rc2s whose receipts have the ID argument name x. *)
definition rc2k :: "string \<Rightarrow> sync list \<Rightarrow> ir" where
  "rc2k x sy = (rc2s sy)\<lparr>ir_promotes := (''runningReceipts'', Promote ''running'' ''receipts'' x (TyName ''ReceiptId'') (TyName ''Receipt'')
                                                  (Some rc_local) []) # tl (ir_promotes rc2)\<rparr>"

lemma "(case promote_all (rc2s (both [''arrive'', ''accept'', ''remove'']))
        of Ok m \<Rightarrow> (map_of (ir_channels m) ''arrive'', map_of (ir_channels m) ''accept'',
                    [e_pattern e. e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''arrive''])
         | Err e \<Rightarrow> (None, None, [])) =
  (Some (TyTuple (TyName ''ReceiptId'') (TyTuple (TyName ''ShelfId'') nat_ty)),
   Some (TyTuple (TyName ''ReceiptId'') (TyName ''ShelfId'')),
   [Recv ''arrive'' ''k''])"
  by eval

(* The receipts key is Fst k, the shelves key Fst (Snd k), and the local receives of both sides read the one value Snd (Snd k). *)
lemma "(case promote_all (rc2s (both [''arrive'', ''accept'', ''remove'']))
        of Ok m \<Rightarrow> [e_guard e. e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''arrive''] | Err e \<Rightarrow> []) =
  [Conj [Conj [Absent (PreVar ''receipts'') (Fst rk), Opaque [T ''0 < '', Sub (Snd (Snd rk))]],
         Conj [Absent (PreVar ''shelves'') (Fst (Snd rk)), Opaque [T ''0 < '', Sub (Snd (Snd rk))]]]]"
  by eval

(* Counterexample to capture: the first dictionary of a sync whose ID argument name is v, the identifier of the local receive arrive?v.
   The local receives are renamed apart before the keys are put in, so the global value v and the received value stay apart. *)
lemma "(case promote_all (rc2k ''v'' (both [''arrive'', ''accept'', ''remove'']))
        of Ok m \<Rightarrow> [(e_pattern e, e_guard e). e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''arrive''] | Err e \<Rightarrow> []) =
  [(Recv ''arrive'' ''v'',
    Conj [Conj [Absent (PreVar ''receipts'') (Fst (cp ''v'')), Opaque [T ''0 < '', Sub (Snd (Snd (cp ''v'')))]],
          Conj [Absent (PreVar ''shelves'') (Fst (Snd (cp ''v''))), Opaque [T ''0 < '', Sub (Snd (Snd (cp ''v'')))]]])]"
  by eval

(* Counterexample to capture: the ID argument name v_1, the name of the local receive v with the number of its edge.
   The names given to the local receives hold the ID argument name, so none of them is that name, and the keys read the global value. *)
lemma "(case promote_all (rc2k ''v_1'' (both [''arrive'', ''accept'', ''remove'']))
        of Ok m \<Rightarrow> [(e_pattern e, e_guard e). e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''arrive''] | Err e \<Rightarrow> []) =
  [(Recv ''arrive'' ''v_1'',
    Conj [Conj [Absent (PreVar ''receipts'') (Fst (cp ''v_1'')), Opaque [T ''0 < '', Sub (Snd (Snd (cp ''v_1'')))]],
          Conj [Absent (PreVar ''shelves'') (Fst (Snd (cp ''v_1''))), Opaque [T ''0 < '', Sub (Snd (Snd (cp ''v_1'')))]]])]"
  by eval

(* The ID argument name of the first dictionary of a sync, r for the receipts, binds the global value of the combined edge.
   accept has no local value, so the shelves key is Snd r. *)
lemma "(case promote_all (rc2k ''r'' (both [''arrive'', ''accept'', ''remove'']))
        of Ok m \<Rightarrow> [(e_pattern e, e_guard e). e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''accept''] | Err e \<Rightarrow> []) =
  [(Recv ''accept'' ''r'',
    Conj [Conj [AtLocal (PreVar ''receipts'') (Fst (cp ''r'')) ''pending'', Opaque [T ''True'']],
          Conj [AtLocal (PreVar ''shelves'') (Snd (cp ''r'')) ''pending'', Opaque [T ''True'']]])]"
  by eval

(* Counterexample: the ID argument name of a later dictionary binds nothing. With the shelves first, the combined edge
   receives into j, the shelves key is Fst j and the receipts key Snd j. *)
lemma "(case promote_all (rc2k ''r'' [(c, [''shelves'', ''receipts'']). c \<leftarrow> [''arrive'', ''accept'', ''remove'']])
        of Ok m \<Rightarrow> [(e_pattern e, e_guard e). e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''accept''] | Err e \<Rightarrow> []) =
  [(Recv ''accept'' ''j'',
    Conj [Conj [AtLocal (PreVar ''shelves'') (Fst (cp ''j'')) ''pending'', Opaque [T ''True'']],
          Conj [AtLocal (PreVar ''receipts'') (Snd (cp ''j'')) ''pending'', Opaque [T ''True'']]])]"
  by eval

(* A local diagram that promotes two dictionaries in its state shelf (nested Promotion), with its own syncs. *)
definition nest_local :: "sync list \<Rightarrow> local_ir" where
  "nest_local sy = Local
     [(''shelf'', \<lparr>st_name = ''Shelf'', st_parent = None, st_vars = [(''receipts'', TyName ''dict''), (''shelves'', TyName ''dict'')]\<rparr>),
      (''shelfR'', \<lparr>st_name = ''receipts'', st_parent = Some ''shelf'', st_vars = []\<rparr>),
      (''shelfS'', \<lparr>st_name = ''shelves'', st_parent = Some ''shelf'', st_vars = []\<rparr>)]
     [] [] [] []
     [(''shelfR'', Promote ''shelf'' ''receipts'' ''k'' (TyName ''ReceiptId'') (TyName ''Receipt'') (Some rc_local) []),
      (''shelfS'', Promote ''shelf'' ''shelves'' ''j'' (TyName ''ShelfId'') (TyName ''Shelf'') (Some rc_local) [])]
     sy"

(* Counterexample: a local diagram's syncs are not dropped; without them its two dictionaries clash,
   with them the synced channel is the nested pair, as in the enclosing diagram. *)
lemma "promote_all_local (nest_local []) = Err ''channel type clash between promotions''"
  by eval

lemma "(case promote_all_local (nest_local (both [''arrive'', ''accept'', ''remove''])) of
          Ok L \<Rightarrow> (map_of (l_channels L) ''arrive'', l_promotes L, l_syncs L) | Err e \<Rightarrow> (None, [], [])) =
  (Some (TyTuple (TyName ''ReceiptId'') (TyTuple (TyName ''ShelfId'') nat_ty)), [], [])"
  by eval

(* Nested: the outer lift receives into a the pair of the area key and the inner global value, and the channel's type
   nests the outer key outside. *)
definition outer :: ir where
  "outer = rc\<lparr>ir_states := [(''running'', \<lparr>st_name = ''Running'', st_parent = None, st_vars = [(''areas'', TyName ''dict'')]\<rparr>),
                          (''runningAreas'', \<lparr>st_name = ''areas'', st_parent = Some ''running'', st_vars = []\<rparr>)],
     ir_promotes := [(''runningAreas'', Promote ''running'' ''areas'' ''a'' (TyName ''AreaId'') (TyName ''Area'') (Some (nest_local (both [''arrive'', ''accept'', ''remove'']))) [])]\<rparr>"

lemma "(case promote_all outer of Ok m \<Rightarrow> (map_of (ir_channels m) ''arrive'', [e_pattern e. e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''arrive''])
         | Err e \<Rightarrow> (None, [])) =
  (Some (TyTuple (TyName ''AreaId'') (TyTuple (TyName ''ReceiptId'') (TyTuple (TyName ''ShelfId'') nat_ty))),
   [Recv ''arrive'' ''a''])"
  by eval

(* Nested: the outer put stores the shelf, whose post is the inner conjoin of the two puts. Localizing reads the inner
   dictionaries as members of the area instance; the area key is Fst a, the inner global value Snd a. *)
abbreviation ca :: ist where "ca \<equiv> cp ''a''"
abbreviation aPost :: "string \<Rightarrow> ist" where "aPost x \<equiv> Member (Snd (Subscript (PostVar ''areas'') (Fst ca))) x"
abbreviation aPre :: "string \<Rightarrow> ist" where "aPre x \<equiv> Member (Snd (Subscript (PreVar ''areas'') (Fst ca))) x"
lemma "(case promote_all outer of Ok m \<Rightarrow> [e_post e. e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''arrive''] | Err e \<Rightarrow> []) =
  [Conjoin [PutVars ''areas'' (PostVar ''areas'') (PreVar ''areas'') (Fst ca) ''shelf''
     (Conjoin [PutVars ''receipts'' (aPost ''receipts'') (aPre ''receipts'') (Fst (Snd ca)) ''pending''
                 (Opaque [Sub (Member (Snd (Subscript (aPost ''receipts'') (Fst (Snd ca)))) ''amount''), T '' = '', Sub (Snd (Snd (Snd ca)))]),
               PutVars ''shelves'' (aPost ''shelves'') (aPre ''shelves'') (Fst (Snd (Snd ca))) ''pending''
                 (Opaque [Sub (Member (Snd (Subscript (aPost ''shelves'') (Fst (Snd (Snd ca))))) ''amount''), T '' = '', Sub (Snd (Snd (Snd ca)))])])]]"
  by eval

(* Counterexample: an outer dictionary named as an inner one shares its name with the channel of the inner lifted taus. *)
lemma "promote_all (outer\<lparr>ir_states := [(''running'', \<lparr>st_name = ''Running'', st_parent = None, st_vars = [(''receipts'', TyName ''dict'')]\<rparr>),
                                  (''runningAreas'', \<lparr>st_name = ''areas'', st_parent = Some ''running'', st_vars = []\<rparr>)],
                    ir_promotes := [(''runningAreas'', Promote ''running'' ''receipts'' ''a'' (TyName ''AreaId'') (TyName ''Receipt'')
                       (Some (nest_local (both [''arrive'', ''accept'', ''remove'']))) [])]\<rparr>)
       = Err ''a dictionary and a channel share a name''"
  by eval

(* Counterexamples: the syncs that would merge nothing, or merge what can never happen, are errors. *)
lemma "promote_all (rc\<lparr>ir_syncs := [(''tau'', [''receipts''])]\<rparr>) = Err ''tau cannot be synced''"
  by eval
lemma "promote_all (rc\<lparr>ir_syncs := [(''accept'', [])]\<rparr>) = Err ''a sync needs a dictionary''"
  by eval
lemma "promote_all (rc2s (both [''arrive'', ''accept'', ''remove''] @ both [''accept''])) = Err ''two syncs of one event''"
  by eval
lemma "promote_all (rc\<lparr>ir_syncs := [(''accept'', [''receipts'', ''receipts''])]\<rparr>) = Err ''a sync names one dictionary twice''"
  by eval
lemma "promote_all (rc\<lparr>ir_syncs := [(''accept'', [''receipts'', ''shelves''])]\<rparr>) = Err ''a sync names an unknown dictionary''"
  by eval
lemma "promote_all (rc\<lparr>ir_syncs := [(''ping'', [''receipts''])]\<rparr>) = Err ''a sync names an event a local diagram lacks''"
  by eval

(* Counterexample: a sync of dictionaries promoted in different states can never fire. *)
definition rc_apart :: ir where
  "rc_apart = rc2\<lparr>ir_states := ir_states rc @ [(''idle'', \<lparr>st_name = ''Idle'', st_parent = None, st_vars = [(''shelves'', TyName ''dict'')]\<rparr>),
                                            (''shelf'', \<lparr>st_name = ''s'', st_parent = Some ''idle'', st_vars = []\<rparr>)],
     ir_promotes := ir_promotes rc @ [(''shelf'', Promote ''idle'' ''shelves'' ''j'' (TyName ''ShelfId'') (TyName ''Shelf'') (Some rc_local) [])],
     ir_syncs := both [''arrive'', ''accept'', ''remove'']\<rparr>"
lemma "promote_all rc_apart = Err ''the dictionaries of a sync never move in one state''"
  by eval

(* Counterexample: a local diagram has no tick. *)
lemma "promote_all (rc_with [report\<lparr>e_pattern := Tick\<rparr>] []) = Err ''a local diagram has no tick''"
  by eval

(* constrain e?q (CBind) matches the local edges on e that carry a value, and binds q to the value of the edge: here the received value Snd k. *)
lemma "(case promote_all (rc_with [] [(CBind ''arrive'' ''q'', Opaque [prm ''q'', T '' ok''])])
        of Ok m \<Rightarrow> map (\<lambda>e. e_guard e) (ir_edges m) | Err e \<Rightarrow> []) ! 0 =
  Conj [Absent (PreVar ''receipts'') (Fst rk), Opaque [T ''0 < '', Sub (Snd rk)], Opaque [Sub (Snd rk), T '' ok'']]"
  by eval

(* On an edge that sends, q is bound to the instance's sent value. *)
lemma "(case promote_all (rc_with [report] [(CBind ''report'' ''q'', Opaque [prm ''q'', T '' ok''])])
        of Ok m \<Rightarrow> [e_guard e. e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''report''] | Err e \<Rightarrow> []) =
  [Conj [AtLocal (PreVar ''receipts'') (Fst rk) ''accepted'', Opaque [T ''True''], Equal (Snd rk) (Opaque [Sub amount_k]),
         Opaque [Sub (Opaque [Sub amount_k]), T '' ok'']]]"
  by eval

(* On an edge with a literal, q is bound to the literal. *)
lemma "(case promote_all (rc_with [report\<lparr>e_pattern := Chan ''report'' (Opaque [T ''7''])\<rparr>] [(CBind ''report'' ''q'', Opaque [prm ''q'', T '' ok''])])
        of Ok m \<Rightarrow> [e_guard e. e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''report''] | Err e \<Rightarrow> []) =
  [Conj [AtLocal (PreVar ''receipts'') (Fst rk) ''accepted'', Opaque [T ''True''], Equal (Snd rk) (Opaque [T ''7'']),
         Opaque [Sub (Opaque [T ''7'']), T '' ok'']]]"
  by eval

(* constrain e.l matches by value: its condition holds on every edge on e whose value equals l, whatever its form. *)
lemma "(case promote_all (rc_with [report] [(CLit ''report'' (Opaque [T ''7'']), Opaque [T ''cond''])])
        of Ok m \<Rightarrow> [e_guard e. e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''report''] | Err e \<Rightarrow> []) =
  [Conj [AtLocal (PreVar ''receipts'') (Fst rk) ''accepted'', Opaque [T ''True''], Equal (Snd rk) (Opaque [Sub amount_k]),
         Implies (Equal (Opaque [Sub amount_k]) (Opaque [T ''7''])) (Opaque [T ''cond''])]]"
  by eval

(* Counterexamples: a constrain with a value on an event without one matches no edge and gives Err. *)
lemma "promote_all (rc_with [] [(CBind ''accept'' ''q'', Opaque [prm ''q''])]) = Err ''a constrain matches no edge''"
      "promote_all (rc_with [] [(CLit ''accept'' (Opaque [T ''7'']), Opaque [T ''cond''])]) = Err ''a constrain matches no edge''"
  by eval+

(* constrain e matches the local edges on the event e without a value, and constrain tau the local tau edges. *)
lemma "(case promote_all (rc_with [] [(CEvent ''accept'', Opaque [T ''cond''])])
        of Ok m \<Rightarrow> [e_guard e. e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''accept''] | Err e \<Rightarrow> []) =
  [Conj [AtLocal (PreVar ''receipts'') rk ''pending'', Opaque [T ''True''], Opaque [T ''cond'']]]"
  by eval
lemma "(case promote_all (rc_with [] [(CTau, Opaque [T ''cond''])])
        of Ok m \<Rightarrow> [e_guard e. e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = None] | Err e \<Rightarrow> []) =
  [Conj [AtLocal (PreVar ''receipts'') rk ''pending'', Opaque [T ''100 < '', Sub (amount_at rk)], Opaque [T ''cond'']]]"
  by eval

(* Counterexample: constrain e matches by the form of the event pattern, so it matches no receive on e and gives Err. *)
lemma "promote_all (rc_with [] [(CEvent ''arrive'', Opaque [T ''cond''])]) = Err ''a constrain matches no edge''"
  by eval

section \<open>Renaming\<close>

(* add_suffix suffixes the name of every identifier and add_suffix_to_recv_vars that of every receive variable, whatever the kind;
   render spells each identifier from its name and its kind, so that n_1 is a post-state variable spelled n_1'.
   keep_var generates the identifiers of one name, a post-state and a pre-state variable. *)
lemma "add_suffix ''_1'' (Opaque [post ''n'', T '' = '', pre ''n'', T '' + '', prm ''x'']) =
         Opaque [post ''n_1'', T '' = '', pre ''n_1'', T '' + '', prm ''x_1'']"
      "add_suffix_to_recv_vars ''_1'' (Opaque [post ''n'', T '' = '', pre ''n'', T '' + '', prm ''x'']) =
         Opaque [post ''n'', T '' = '', pre ''n'', T '' + '', prm ''x_1'']"
      "keep_var ''n'' = KeepVars ''n'' (PostVar ''n'') (PreVar ''n'')"
  by eval+

section \<open>Hints\<close>

definition hinted :: "edge \<Rightarrow> edge" where
  "hinted e = e\<lparr>e_reads := [''n''], e_writes := [''n'']\<rparr>"

definition cbh :: ir where "cbh = cb\<lparr>ir_edges := map hinted (ir_edges cb)\<rparr>"

definition hints :: "ir result \<Rightarrow> (var_name list \<times> var_name list) list" where
  "hints r = (case r of Ok m \<Rightarrow> map (\<lambda>e. (e_reads e, e_writes e)) (ir_edges m) | Err e \<Rightarrow> [])"

(* parallel: an edge moving alone keeps its own hints, renamed; the frame n_2' = n_2 of the other side
   neither reads nor writes n_2, so n_2 is in neither. *)
lemma "(case parallel [] cbh cbh of Ok m \<Rightarrow> (e_reads (hd (ir_edges m)), e_writes (hd (ir_edges m)), e_post (hd (ir_edges m)))
        | Err e \<Rightarrow> ([], [], Conj [])) =
  ([''n_1''], [''n_1''], Conjoin [RenameVars (add_suffix ''_1'' (e_post cb_e0)) [(''n'', ''n_1'')], keep_var ''n_2''])"
  by eval

(* parallel: a synced edge has the union of the two edges' hints. *)
lemma "hints (parallel [''coin'', ''vend''] cbh (cbh\<lparr>ir_ends := []\<rparr>)) =
  [([''n_1'', ''n_2''], [''n_1'', ''n_2'']), ([''n_1'', ''n_2''], [''n_1'', ''n_2''])]"
  by eval

(* The customer has no state variables, so an edge synced with one of its edges has the hints of the other edge. *)
lemma "hints (parallel [''coin'', ''vend''] cbh cu) = [([''n_1''], [''n_1'']), ([''n_1''], [''n_1''])]"
  by eval

(* The tally's coin?x reads and writes n and keeps t; its reset sets n and t, reading nothing. The meter's coin!3 sets
   m, reading nothing. *)
definition tl_reset :: edge where
  "tl_reset = \<lparr>e_name = dn ''t'' ''reset'' ''t'', e_src = ''t'', e_dst = ''t'', e_pattern = EvName ''reset'',
     e_guard = Opaque [T ''True''], e_post = Opaque [post ''n'', T '' = 0 & '', post ''t'', T '' = 0''],
     e_reads = [], e_writes = [''n'', ''t'']\<rparr>"
definition tally :: ir where
  "tally = cu\<lparr>ir_states := [(''t'', \<lparr>st_name = ''T'', st_parent = None, st_vars = [(''n'', nat_ty), (''t'', nat_ty)]\<rparr>)],
     ir_start := \<lparr>s_name = Written [] ''[*]'' [] ''t'', s_dst = ''t'', s_post = Opaque [post ''n'', T '' = 0 & '', post ''t'', T '' = 0'']\<rparr>,
     ir_edges := [\<lparr>e_name = dn ''t'' ''coin?x'' ''t'', e_src = ''t'', e_dst = ''t'', e_pattern = Recv ''coin'' ''x'',
                    e_guard = Opaque [T ''True''],
                    e_post = Opaque [post ''n'', T '' = '', pre ''n'', T '' + '', prm ''x'', T '' & '', post ''t'', T '' = '', pre ''t''],
                    e_reads = [''n''], e_writes = [''n'']\<rparr>, tl_reset]\<rparr>"
definition meter :: ir where
  "meter = cu\<lparr>ir_states := [(''m'', \<lparr>st_name = ''M'', st_parent = None, st_vars = [(''m'', nat_ty)]\<rparr>)],
     ir_start := \<lparr>s_name = Written [] ''[*]'' [] ''m'', s_dst = ''m'', s_post = Opaque [post ''m'', T '' = 0'']\<rparr>,
     ir_edges := [\<lparr>e_name = dn ''m'' ''coin!3'' ''m'', e_src = ''m'', e_dst = ''m'', e_pattern = Chan ''coin'' (Opaque [T ''3'']),
                    e_guard = Opaque [T ''True''], e_post = Opaque [post ''m'', T '' = 3''], e_reads = [], e_writes = [''m'']\<rparr>]\<rparr>"

(* The product state lists the tally's variables, in their order, before the meter's (the vars of IR_ja.md#型). *)
lemma "(case parallel [''coin''] tally meter of Ok m \<Rightarrow> [(i, map fst (st_vars s)). (i, s) \<leftarrow> ir_states m] | Err e \<Rightarrow> []) =
  [(''t__m'', [''n_1'', ''t_1'', ''m_2''])]"
  by eval

(* The synced coin writes n_1 of the tally and m_2 of the meter; the reset moving alone writes n_1 and t_1. *)
lemma "hints (parallel [''coin''] tally meter) = [([''n_1''], [''n_1'', ''m_2'']), ([], [''n_1'', ''t_1''])]"
  by eval

(* The frame keeps m_2 at its value before, so the writes of the reset leave m_2 out. Were m_2 among them, the reads,
   which do not have m_2, would have to decide its value. *)
lemma "(case parallel [''coin''] tally meter of Ok m \<Rightarrow> (e_post (last (ir_edges m)), e_writes (last (ir_edges m)))
        | Err e \<Rightarrow> (Conj [], [])) =
  (Conjoin [RenameVars (add_suffix ''_1'' (e_post tl_reset)) [(''n'', ''n_1''), (''t'', ''t_1'')], keep_var ''m_2''], [''n_1'', ''t_1''])"
  by eval

(* hide keeps the hints. *)
lemma "hints (hide [''vend''] cbh) = hints (Ok cbh)"
  by eval

(* promote: a lifted edge reads the dictionary, and writes it unless the instance stays in its local state with
   none of its local state variables written; ping writes nothing. The tau self-loop on pending writes amount, so it
   writes the dictionary. *)
lemma "hints (promote_all (rc_with [ping] [])) =
  [([''receipts''], [''receipts'']), ([''receipts''], [''receipts'']),
   ([''receipts''], [''receipts'']), ([''receipts''], []), ([''receipts''], [''receipts''])]"
  by eval

(* The guard of a constrain reads the state variables it names, so an edge it applies to reads them too. *)
lemma "hints (promote_all (rc_with [] [(CBind ''arrive'' ''q'', Opaque [prm ''q'', T '' < '', pre ''limit''])])) =
  [([''receipts'', ''limit''], [''receipts'']), ([''receipts''], [''receipts'']),
   ([''receipts''], [''receipts'']), ([''receipts''], [''receipts''])]"
  by eval

(* promote: an edge combined by a sync has the union of its edges' hints. *)
lemma "(case promote_all (rc2s (both [''arrive'', ''accept'', ''remove''])) of
          Ok m \<Rightarrow> [(e_reads e, e_writes e). e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''accept'']
        | Err e \<Rightarrow> []) =
  [([''receipts'', ''shelves''], [''receipts'', ''shelves''])]"
  by eval

section \<open>Edge names_in_ist\<close>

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

lemma parallel_sync_edge_name: "parallel_sync_edge sl sr a b = Some e \<Longrightarrow> e_name e = GeneralisedParallelSync (e_name a) (e_name b)"
  by (auto simp: parallel_sync_edge_def split: option.splits prod.splits)

lemma synced_names:
  "map e_name [e. a \<leftarrow> xs, b \<leftarrow> ys, parallel_synced S a, parallel_synced S b, e \<leftarrow> (case parallel_sync_edge sl sr a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
   = [GeneralisedParallelSync (e_name a) (e_name b). a \<leftarrow> xs, b \<leftarrow> ys, parallel_synced S a \<and> parallel_synced S b \<and> parallel_sync_edge sl sr a b \<noteq> None]"
proof (induct xs)
  case Nil then show ?case by simp
next
  case (Cons a xs)
  have "map e_name [e. b \<leftarrow> ys, parallel_synced S a, parallel_synced S b, e \<leftarrow> (case parallel_sync_edge sl sr a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
        = [GeneralisedParallelSync (e_name a) (e_name b). b \<leftarrow> ys, parallel_synced S a \<and> parallel_synced S b \<and> parallel_sync_edge sl sr a b \<noteq> None]"
    by (induct ys) (auto simp: parallel_sync_edge_name split: option.splits cong: if_cong)
  with Cons show ?case by (simp cong: if_cong)
qed

lemma left_names:
  "map e_name [parallel_left_edge sl a r. a \<leftarrow> xs, \<not> parallel_synced S a, r \<leftarrow> ys] = [GeneralisedParallelLeft (e_name a) (fst r). a \<leftarrow> xs, r \<leftarrow> ys, \<not> parallel_synced S a]"
  by (induct xs) (auto simp: parallel_left_edge_def comp1_eq)

lemma right_names:
  "map e_name [parallel_right_edge sr l b. l \<leftarrow> xs, b \<leftarrow> ys, \<not> parallel_synced S b] = [GeneralisedParallelRight (fst l) (e_name b). l \<leftarrow> xs, b \<leftarrow> ys, \<not> parallel_synced S b]"
  by (induct xs) (auto simp: parallel_right_edge_def comp1_eq)

lemma distinct_names: "distinct (map e_name es) \<Longrightarrow> distinct es \<and> inj_on e_name (set es)"
  by (simp add: distinct_map)

(* parallel_state_id is injective: in parallel_escape_state_id a @ __ @ parallel_escape_state_id b, __ is only the separator, since parallel_escape_state_id puts u after every _. *)
lemma esc_inj: "parallel_escape_state_id a = parallel_escape_state_id c \<Longrightarrow> a = c"
proof (induct a arbitrary: c)
  case Nil then show ?case by (cases c) (auto split: if_splits)
next
  case (Cons h t) then show ?case by (cases c) (auto split: if_splits)
qed

lemma esc_sep: "parallel_escape_state_id a @ ''__'' @ x = parallel_escape_state_id c @ ''__'' @ y \<Longrightarrow> a = c \<and> x = y"
proof (induct a arbitrary: c)
  case Nil then show ?case by (cases c) (auto split: if_splits)
next
  case (Cons h t) then show ?case by (cases c) (auto split: if_splits)
qed

theorem pair_id_inj: "parallel_state_id a b = parallel_state_id c d \<Longrightarrow> a = c \<and> b = d"
proof -
  assume "parallel_state_id a b = parallel_state_id c d"
  then have "parallel_escape_state_id a @ ''__'' @ parallel_escape_state_id b = parallel_escape_state_id c @ ''__'' @ parallel_escape_state_id d" by (simp only: parallel_state_id_def)
  then have "a = c \<and> parallel_escape_state_id b = parallel_escape_state_id d" by (rule esc_sep)
  then show ?thesis by (auto dest: esc_inj)
qed

lemma parallel_ok: "parallel S L R = Ok M \<Longrightarrow> M = parallel_unsafe S L R\<lparr>ir_edges := map (avoid_recv_var_capture (ir_states (parallel_unsafe S L R))) (ir_edges (parallel_unsafe S L R))\<rparr>"
  unfolding parallel_def Let_def by (simp only: result.inject result.distinct split: if_split_asm)

lemma avoid_name: "e_name (avoid_recv_var_capture sts e) = e_name e"
  unfolding avoid_recv_var_capture_def by (simp add: Let_def split: list.splits)

(* parallel gives its states distinct IDs if each operand does. *)
theorem parallel_states_distinct:
  assumes ok: "parallel S L R = Ok M"
    and sl: "distinct (map fst (ir_states L))" and sr: "distinct (map fst (ir_states R))"
  shows "distinct (map fst (ir_states M))"
proof -
  have "ir_states M = [(parallel_state_id (fst a) (fst b), parallel_state (snd a) (snd b)). a \<leftarrow> ir_states L, b \<leftarrow> ir_states R]"
    unfolding parallel_ok[OF ok] by (simp add: parallel_unsafe_def)
  then have "map fst (ir_states M) = [parallel_state_id (fst a) (fst b). a \<leftarrow> ir_states L, b \<leftarrow> ir_states R, True]"
    by (simp add: map_concat comp_def)
  moreover have "distinct [parallel_state_id (fst a) (fst b). a \<leftarrow> ir_states L, b \<leftarrow> ir_states R, True]"
    using sl sr by (intro distinct_comp2) (auto simp: distinct_map inj_on_def dest!: pair_id_inj)
  ultimately show ?thesis by simp
qed

(* parallel names its edges apart: if the edge names and the state IDs of each operand are distinct,
   so are the edge names of the composition. *)
theorem parallel_names_distinct:
  assumes ok: "parallel S L R = Ok M"
    and dl: "distinct (map e_name (ir_edges L))" and dr: "distinct (map e_name (ir_edges R))"
    and sl: "distinct (map fst (ir_states L))" and sr: "distinct (map fst (ir_states R))"
  shows "distinct (map e_name (ir_edges M))"
proof -
  let ?A = "[GeneralisedParallelSync (e_name a) (e_name b). a \<leftarrow> ir_edges L, b \<leftarrow> ir_edges R, parallel_synced S a \<and> parallel_synced S b \<and> parallel_sync_edge (ir_states L) (ir_states R) a b \<noteq> None]"
  let ?B = "[GeneralisedParallelLeft (e_name a) (fst r). a \<leftarrow> ir_edges L, r \<leftarrow> ir_states R, \<not> parallel_synced S a]"
  let ?C = "[GeneralisedParallelRight (fst l) (e_name b). l \<leftarrow> ir_states L, b \<leftarrow> ir_edges R, \<not> parallel_synced S b]"
  have "map e_name (ir_edges M) = map e_name (ir_edges (parallel_unsafe S L R))"
    unfolding parallel_ok[OF ok] by (simp add: avoid_name)
  also have "\<dots> = ?A @ ?B @ ?C"
    unfolding parallel_unsafe_def by (simp only: ir_t.simps map_append synced_names left_names right_names)
  finally have "map e_name (ir_edges M) = ?A @ ?B @ ?C" .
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
definition one_loop :: "state_id \<Rightarrow> ir" where
  "one_loop s = cu\<lparr>ir_states := [(s, \<lparr>st_name = s, st_parent = None, st_vars = []\<rparr>)],
     ir_start := \<lparr>s_name = Written [] ''[*]'' [] s, s_dst = s, s_post = Opaque [T ''True'']\<rparr>,
     ir_edges := [\<lparr>e_name = dn s ''vend'' s, e_src = s, e_dst = s, e_pattern = EvName ''vend'',
                   e_guard = Opaque [T ''True''], e_post = Opaque [T ''True''], e_reads = [], e_writes = []\<rparr>]\<rparr>"

(* Counterexample: the IDs that joined two IDs by __ collided. With the edge IDs s and u, the left edge moving in
   the right state u and the right edge moving in the left state s both got s__u. Their names differ. *)
lemma "(case parallel [] (one_loop ''s'') (one_loop ''u'') of Ok m \<Rightarrow> map e_name (ir_edges m) | Err e \<Rightarrow> []) =
  [GeneralisedParallelLeft (dn ''s'' ''vend'' ''s'') ''u'', GeneralisedParallelRight ''s'' (dn ''u'' ''vend'' ''u'')]"
  by eval

(* One dictionary moved in two states; pausedReceipts has no body. *)
definition rc3 :: ir where
  "rc3 = rc\<lparr>ir_states := ir_states rc @
       [(''paused'', \<lparr>st_name = ''Paused'', st_parent = None, st_vars = [(''receipts'', TyName ''dict'')]\<rparr>),
        (''pausedReceipts'', \<lparr>st_name = ''receipts'', st_parent = Some ''paused'', st_vars = []\<rparr>)],
     ir_promotes := ir_promotes rc @ [(''pausedReceipts'', Promote ''paused'' ''receipts'' ''k'' (TyName ''ReceiptId'') (TyName ''Receipt'') None [])]\<rparr>"

(* Counterexample: the blocks of one dictionary that disagree on the key type are an error; the first block's type is not taken. *)
lemma "promote_all (rc3\<lparr>ir_promotes := ir_promotes rc @ [(''pausedReceipts'', Promote ''paused'' ''receipts'' ''k'' (TyName ''OtherId'') (TyName ''Receipt'') None [])]\<rparr>)
       = Err ''the blocks of a dictionary disagree on the key type''"
  by eval

(* Counterexample: the blocks of one dictionary that disagree on the item type are an error, as for the key type. *)
lemma "promote_all (rc3\<lparr>ir_promotes := ir_promotes rc @ [(''pausedReceipts'', Promote ''paused'' ''receipts'' ''k'' (TyName ''ReceiptId'') (TyName ''OtherItem'') None [])]\<rparr>)
       = Err ''the blocks of a dictionary disagree on the item type''"
  by eval

(* A constrain belongs to the dictionary: written on the block in paused, which has no body, it holds on the
   dictionary's edges in every state, those in running included. *)
lemma "(case promote_all (rc3\<lparr>ir_promotes := ir_promotes rc @ [(''pausedReceipts'', Promote ''paused'' ''receipts'' ''k''
             (TyName ''ReceiptId'') (TyName ''Receipt'') None [(CBind ''arrive'' ''q'', Opaque [prm ''q'', T '' ok''])])]\<rparr>)
        of Ok m \<Rightarrow> [(e_src e, e_guard e). e \<leftarrow> ir_edges m, pattern_name (e_pattern e) = Some ''arrive''] | Err e \<Rightarrow> []) =
  [(''running'', Conj [Absent (PreVar ''receipts'') (Fst rk), Opaque [T ''0 < '', Sub (Snd rk)], Opaque [Sub (Snd rk), T '' ok'']]),
   (''paused'', Conj [Absent (PreVar ''receipts'') (Fst rk), Opaque [T ''0 < '', Sub (Snd rk)], Opaque [Sub (Snd rk), T '' ok'']])]"
  by eval

(* Counterexample: the IDs that joined the dictionary and the local edge's ID gave the two lifted copies of a local
   edge one ID. Their names differ by the promote state. *)
lemma "(case promote_all rc3 of Ok m \<Rightarrow> map e_name (ir_edges m) | Err e \<Rightarrow> []) =
  [PromotionLifted j n. j \<leftarrow> [''runningReceipts'', ''pausedReceipts''],
     n \<leftarrow> [ln ''[*]'' ''arrive?v'' ''pending'', ln ''pending'' ''accept'' ''accepted'', ln ''pending'' ''tau'' ''pending'',
          ln ''accepted'' ''remove'' ''[*]'']]"
  by eval

section \<open>Names unavoidable_capture\<close>

(* A diagram of one state with the state variable n, and one edge of the pattern p and the guard g. *)
definition one :: "event_pattern \<Rightarrow> ist \<Rightarrow> ir" where
  "one p g = \<lparr>ir_states = [(''s'', \<lparr>st_name = ''S'', st_parent = None, st_vars = [(''n'', nat_ty)]\<rparr>)], ir_channels = [(''c'', nat_ty)],
     ir_start = \<lparr>s_name = Written [] ''[*]'' [] ''s'', s_dst = ''s'', s_post = Conj []\<rparr>,
     ir_edges = [\<lparr>e_name = dn ''s'' ''l'' ''s'', e_src = ''s'', e_dst = ''s'', e_pattern = p, e_guard = g, e_post = Conj [], e_reads = [''n''], e_writes = [''n'']\<rparr>],
     ir_ends = [], ir_promotes = [], ir_syncs = []\<rparr>"

definition composed :: "ir \<Rightarrow> ir \<Rightarrow> (event_pattern \<times> ist) option" where
  "composed l r = (case parallel [''c''] l r of Ok m \<Rightarrow> Some (e_pattern (hd (ir_edges m)), e_guard (hd (ir_edges m))) | Err e \<Rightarrow> None)"

(* n < n_1 names the constant n_1, which the state variable n_1 of the composition would capture. *)
lemma "composed (one (EvName ''e'') (Opaque [pre ''n'', T '' < '', ConstText ''n_1'' ''n_1''])) (one (EvName ''f'') (Conj [])) = None" by eval

(* The constant K that is sent would be captured by the bound variable K of the receiver; the constant L would not. *)
lemma "composed (one (Send ''c'' (Opaque [ConstText ''K'' ''K''])) (Conj []))
                (one (Recv ''c'' ''x'') (Opaque [T ''some '', BoundText ''K'' ''K'', T '': '', prm ''x'', T '' < '', BoundText ''K'' ''K''])) = None"
  and "composed (one (Send ''c'' (Opaque [ConstText ''L'' ''L''])) (Conj []))
                (one (Recv ''c'' ''x'') (Opaque [T ''some '', BoundText ''K'' ''K'', T '': '', prm ''x'', T '' < '', BoundText ''K'' ''K''])) \<noteq> None"
  by eval+

(* The receive variable x_1 would capture the constant x_1, so it becomes x_1_1; when the guard names x_1_1 too, it becomes x_1_2. *)
lemma "map_option fst (composed (one (Recv ''c'' ''x'') (Opaque [prm ''x'', T '' < '', ConstText ''x_1'' ''x_1''])) (one (Recv ''c'' ''y'') (Conj []))) =
    Some (Recv ''c'' ''x_1_1'')"
  "map_option fst (composed (one (Recv ''c'' ''x'') (Opaque [prm ''x'', T '' < '', ConstText ''x_1'' ''x_1'', T '' + '', ConstText ''x_1_1'' ''x_1_1'']))
      (one (Recv ''c'' ''y'') (Conj []))) = Some (Recv ''c'' ''x_1_2'')"
  by eval+

(* An operation command types the value 1 - 2 that is sent: the guard of the receiver keeps the type nat of the channel c, so its value does not
   depend on the variable it is compared with, and the event pattern keeps the string that the diagram has. Without the types, the guard loses it. *)
definition sent_value :: ist where "sent_value = Opaque [T ''1 - 2'']"

definition compared :: ist where "compared = Opaque [prm ''x'', T '' < 1'']"

lemma "(case with_field_types (\<lambda>ms. parallel [''c''] (ms ! 0) (ms ! 1)) [one (Send ''c'' sent_value) (Conj []), one (Recv ''c'' ''x'') compared] of
      Ok m \<Rightarrow> Some (e_pattern (hd (ir_edges m)), e_guard (hd (ir_edges m))) | Err e \<Rightarrow> None) =
    Some (Send ''c'' sent_value, Conj [Conj [], Opaque [Sub (Typed sent_value nat_ty), T '' < 1'']])"
  "composed (one (Send ''c'' sent_value) (Conj [])) (one (Recv ''c'' ''x'') compared) = Some (Send ''c'' sent_value, Conj [Conj [], Opaque [Sub sent_value, T '' < 1'']])"
  by eval+

end
