(* The examples of ../finite/examples.py, with every coin allowed (no sampling). *)
(* Interpret them as models where a driver is in scope: see ../../2 and ../../4. *)
theory Coin_Box imports Model begin

datatype chan = Coin | Vend

(* The coin box. *)
datatype loc = Idle | Done
datatype edge = ECoin | EVend | ERefund | EEnd
type_synonym state = "loc \<times> nat"

definition cb_init :: "state \<Rightarrow> bool" where
  "cb_init s \<longleftrightarrow> s = (Idle, 0)"

definition cb_edges :: "(loc \<times> edge \<times> loc option) list" where
  "cb_edges = [(Idle, ECoin, Some Idle), (Idle, EVend, Some Done),
               (Idle, ERefund, Some Idle), (Done, EEnd, None)]"

fun cb_label :: "edge \<Rightarrow> string list \<times> (chan, nat) pat" where
  "cb_label ECoin = ([''Idle --> Idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x''], PRecv Coin)"
| "cb_label EVend = ([''Idle --> Done : vend ; n >= 2 ; n' = n - 2''], PSig Vend)"
| "cb_label ERefund = ([''Idle --> Idle : tau ; n == 3 ; n' = 0''], PTau)"
| "cb_label EEnd = ([''Done --> [*]''], PTick)"

fun cb_guard :: "edge \<Rightarrow> state \<Rightarrow> (chan \<times> nat option) ev \<Rightarrow> bool" where
  "cb_guard ECoin (_, n) (Vis (Coin, Some x)) \<longleftrightarrow> 0 < x \<and> n + x \<le> 3"
| "cb_guard EVend (_, n) _ \<longleftrightarrow> 2 \<le> n"
| "cb_guard ERefund (_, n) _ \<longleftrightarrow> n = 3"
| "cb_guard EEnd _ _ \<longleftrightarrow> True"
| "cb_guard _ _ _ \<longleftrightarrow> False"

fun cb_trans :: "edge \<Rightarrow> state \<Rightarrow> (chan \<times> nat option) ev \<Rightarrow> state \<Rightarrow> bool" where
  "cb_trans ECoin (_, n) (Vis (Coin, Some x)) s' \<longleftrightarrow> s' = (Idle, n + x)"
| "cb_trans EVend (_, n) _ s' \<longleftrightarrow> s' = (Done, n - 2)"
| "cb_trans ERefund _ _ s' \<longleftrightarrow> s' = (Idle, 0)"
| "cb_trans _ _ _ _ \<longleftrightarrow> False"


(* The customer: C0 --coin!3--> C1 --vend--> C2 --> [*] *)
datatype cloc = C0 | C1 | C2
datatype cedge = KCoin | KVend | KEnd

definition cu_edges :: "(cloc \<times> cedge \<times> cloc option) list" where
  "cu_edges = [(C0, KCoin, Some C1), (C1, KVend, Some C2), (C2, KEnd, None)]"

fun cu_label :: "cedge \<Rightarrow> string list \<times> (chan, nat) pat" where
  "cu_label KCoin = ([''C0 --> C1 : coin!3''], PSend Coin 3)"
| "cu_label KVend = ([''C1 --> C2 : vend''], PSig Vend)"
| "cu_label KEnd = ([''C2 --> [*]''], PTick)"

fun cu_trans :: "cedge \<Rightarrow> cloc \<Rightarrow> (chan \<times> nat option) ev \<Rightarrow> cloc \<Rightarrow> bool" where
  "cu_trans KCoin _ _ s' \<longleftrightarrow> s' = C1"
| "cu_trans KVend _ _ s' \<longleftrightarrow> s' = C2"
| "cu_trans KEnd _ _ _ \<longleftrightarrow> False"


end
