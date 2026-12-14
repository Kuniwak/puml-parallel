(* The example of ../finite/model.py, with every positive coin allowed (no sampling). *)
theory Coin_Box imports Model begin

datatype loc = Idle | Done
datatype edge = ECoin | EVend | ERefund | EEnd
datatype unbound = UCoin | UVend | UTau | UTick
datatype ch = Coin nat | Vend

type_synonym state = "loc \<times> nat"

definition cb_init :: "state \<Rightarrow> bool" where
  "cb_init s \<longleftrightarrow> s = (Idle, 0)"

fun cb_events :: "state \<Rightarrow> edge \<Rightarrow> unbound \<Rightarrow> bool" where
  "cb_events (Idle, _) ECoin UCoin = True"
| "cb_events (Idle, _) EVend UVend = True"
| "cb_events (Idle, _) ERefund UTau = True"
| "cb_events (Done, _) EEnd UTick = True"
| "cb_events _ _ _ = False"

fun cb_bind :: "state \<Rightarrow> unbound \<Rightarrow> ch ev \<Rightarrow> bool" where
  "cb_bind _ UCoin b \<longleftrightarrow> (\<exists>x. b = Vis (Coin x))"
| "cb_bind _ UVend b \<longleftrightarrow> b = Vis Vend"
| "cb_bind _ UTau b \<longleftrightarrow> b = Tau"
| "cb_bind _ UTick b \<longleftrightarrow> b = Tick"

fun cb_guard :: "edge \<Rightarrow> state \<Rightarrow> ch ev \<Rightarrow> bool" where
  "cb_guard ECoin (_, n) (Vis (Coin x)) \<longleftrightarrow> 0 < x \<and> n + x \<le> 3"
| "cb_guard EVend (_, n) _ \<longleftrightarrow> 2 \<le> n"
| "cb_guard ERefund (_, n) _ \<longleftrightarrow> n = 3"
| "cb_guard EEnd _ _ \<longleftrightarrow> True"
| "cb_guard _ _ _ \<longleftrightarrow> False"

fun cb_trans :: "edge \<Rightarrow> state \<Rightarrow> ch ev \<Rightarrow> state \<Rightarrow> bool" where
  "cb_trans ECoin (_, n) (Vis (Coin x)) s' \<longleftrightarrow> s' = (Idle, n + x)"
| "cb_trans EVend (_, n) _ s' \<longleftrightarrow> s' = (Done, n - 2)"
| "cb_trans ERefund _ _ s' \<longleftrightarrow> s' = (Idle, 0)"
| "cb_trans _ _ _ _ \<longleftrightarrow> False"

end
