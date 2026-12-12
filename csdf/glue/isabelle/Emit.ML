(* The model of a diagram the Isabelle proof glue answers emit with
   (docs/PROOF_MODEL.md, The model), the theory Csdf_Diagram, or a side's
   of a refinement, written as
   csdfglue-isabelle-noprover writes it (csdf/proofmodel, Emit), a shape
   it does not translate refused by the same name. *)

signature CSDF_EMIT =
sig
  (* An emit the glue answers with an error: its message. *)
  exception Refused of string
  (* The files of the model of the diagram of the emit request with its
     checks data, by name: the base library's, library, and the model
     theory the request names, Csdf_Diagram when it names none, importing
     it and the theories of the files of DEFS, defs. *)
  val emit: (string * string) list -> string list -> Csdf_Json.value -> (string * string) list
  (* The files of the theorems of the kind of the obligation request, in
     its mode for a refinement, over the models of its diagrams with its
     checks data, by name (docs/PROOF_MODEL.md, Obligations), as
     csdfglue-isabelle-noprover writes them (csdf/proofmodel, Obligation). *)
  val obligation: Csdf_Json.value -> (string * string) list
end;

structure Csdf_Emit: CSDF_EMIT =
struct

open Csdf_Json;

(* An Isabelle symbol in a string literal is written \092<NAME>: Isabelle's
   ML lexer reads the symbol written plainly as one (Markers.ML). *)

exception Refused of string;

val model_theory = "Csdf_Diagram";
val spec_theory = "Csdf_Spec";
val impl_theory = "Csdf_Impl";

(* A shape emit does not translate yet, named. *)
fun untranslated shape =
  Refused ("emit does not translate " ^ shape ^ " yet (docs/PROOF_MODEL.md, Implementation order)");

fun item v k =
  (case get v k of
    SOME x => x
  | NONE => raise Refused ("malformed request: " ^ dumps v ^ " carries no " ^ dumps (Str k)));

fun items (List vs) = vs
  | items Null = []
  | items v = raise Refused ("malformed request: not a list: " ^ dumps v);

fun entries (Dict kvs) = kvs
  | entries Null = []
  | entries v = raise Refused ("malformed request: not an object: " ^ dumps v);

fun text (Str s) = s
  | text v = raise Refused ("malformed request: not a text: " ^ dumps v);

fun int (Int i) = i
  | int v = raise Refused ("malformed request: not an integer: " ^ dumps v);

fun flag NONE = false
  | flag (SOME (Bool b)) = b
  | flag (SOME v) = raise Refused ("malformed request: not a truth value: " ^ dumps v);

(* s quoted as Go's %q quotes it, for a name refused. *)
fun go_quote s =
  let
    fun esc #"\"" = "\\\""
      | esc #"\\" = "\\\\"
      | esc #"\a" = "\\a"
      | esc #"\b" = "\\b"
      | esc #"\f" = "\\f"
      | esc #"\n" = "\\n"
      | esc #"\r" = "\\r"
      | esc #"\t" = "\\t"
      | esc #"\v" = "\\v"
      | esc c =
          if Char.ord c < 0x20 orelse Char.ord c = 0x7F
          then "\\x" ^ StringCvt.padLeft #"0" 2 (String.map Char.toLower (Int.fmt StringCvt.HEX (Char.ord c)))
          else String.str c;
  in "\"" ^ String.translate esc s ^ "\"" end;

(* The number of the occurrences of sub in s, none overlapping. *)
fun count sub s =
  let
    fun from i = if i + size sub > size s then 0
      else if String.substring (s, i, size sub) = sub then 1 + from (i + size sub)
      else from (i + 1);
  in from 0 end;

fun conj parts = space_implode " \092<and> " parts;

fun disj [] = "False"
  | disj parts = space_implode " \092<or> " (map (fn p => "(" ^ p ^ ")") parts);

fun nth_var s i = "csdf_vars " ^ s ^ " ! " ^ string_of_int i;

(* The string literal of a name of the diagram, refused when a literal
   could not hold it alike in every prover. *)
fun name n =
  if CharVector.exists (fn c => Char.ord c < 0x20 orelse Char.ord c > 0x7E orelse c = #"'" orelse c = #"\"" orelse c = #"\\") n
  then raise untranslated ("the name " ^ go_quote n)
  else "''" ^ n ^ "''";

(* What emit reads: the diagram, the checks data's types, and the names of
   the functions of the environment in their order. *)
type model = {diagram: value, types: value, env: string list};

(* The set of values of the type t: the DEFS name the checks data gives it. *)
fun type_set ({types, ...}: model) t =
  if String.isSubstring "\226\135\184" t then raise untranslated ("the map type " ^ t)
  else
    (case get types t of
      SOME (Str set) => set
    | _ => raise Refused ("the checks data gives no type " ^ t));

(* The variables of the control state c, each its name and type. *)
fun vars ({diagram, ...}: model) c =
  map (fn v => (text (item v "name"), text (item v "type")))
    (items (the_default Null (get (item diagram "vars") c)));

(* What a state named s holds at the control state c: c, its variables of
   their types, and no ghost. *)
fun at m s c =
  let
    val lit = name c;
    val vs = vars m c;
  in
    ["csdf_control " ^ s ^ " = " ^ lit, "length (csdf_vars " ^ s ^ ") = " ^ string_of_int (length vs),
      "csdf_ghosts " ^ s ^ " = []"] @
    map_index (fn (i, (_, t)) => nth_var s i ^ " \092<in> " ^ type_set m t) vs
  end;

(* What the free variables of a clause read: the variables before the step
   at the control state pre, read of the state before, those after it at
   post, read of after, and the fields bound, the last bound first. *)
type scope = {pre: string, post: string, fields: (string * string) list, before: string, after: string};

fun read m ({pre, post, fields, before, after}: scope) (v, primed) =
  let
    val (state, s) = if primed then (post, after) else (pre, before);
    val field = if primed then NONE else AList.lookup (op =) fields v;
    val index = if state = "" then ~1 else find_index (fn (n, _) => n = v) (vars m state);
  in
    (case field of
      SOME b => b
    | NONE =>
        if index >= 0 then nth_var s index
        else if primed then raise Refused ("the variable " ^ v ^ "' is not held after the step")
        else raise Refused ("the variable " ^ v ^ " is not held before the step"))
  end;

(* The formula of an atom: its text with each hole the value of the term it
   reads, the call of a function of the environment. *)
fun atom (m: model) sc a =
  let
    fun arg t =
      (case text (item t "kind") of
        "free" => "(" ^ read m sc (text (item t "name"), flag (get t "primed")) ^ ")"
      | kind => raise untranslated ("the term " ^ kind));
    val args = map arg (items (item a "args"));
    val function = text (item a "function");
  in
    (case find_index (fn f => f = function) (#env m) of
      ~1 =>
        let
          val pieces = map text (items (item a "text"));
          val holes = map int (items (item a "holes"));
        in
          "(" ^ hd pieces ^ String.concat (map2 (fn h => fn p => nth args h ^ p) holes (tl pieces)) ^ ")"
        end
    | k => "(" ^ space_implode " " (("csdf_env_" ^ string_of_int k) :: args) ^ ")")
  end;

(* The formulas of the conjuncts of a clause. *)
fun clauses m sc conjuncts =
  map (fn c =>
    (case text (item c "kind") of
      "atom" => atom m sc c
    | "builtin" => raise untranslated ("the builtin " ^ text (item c "op"))
    | "exists" => raise untranslated "an \226\136\131"
    | kind => raise untranslated ("the construct " ^ kind))) (items conjuncts);

fun init (m: model) =
  let
    val c = text (item (#diagram m) "init");
    val parts = at m "s" c;
    val post = clauses m {pre = "", post = c, fields = [], before = "", after = "s"} (item (#diagram m) "init_post");
  in conj (parts @ post) end;

fun edge (m: model) e =
  let
    val src = text (item e "src");
    val dst = text (item e "dst");
    val pre = at m "s" src;
    val post = at m "s'" dst;
    val channel = text (item e "channel");
    (* The event, the fields received bound by name and by their sets. *)
    val (event, fields, binders) =
      if channel = "tau" then ("Csdf_Tau", [], [])
      else
        let
          val _ = name channel;
          val ts = map text (items (the_default Null (get (item (#diagram m) "channels") channel)));
          fun field ((i, f), (values, fields, binders)) =
            let val v = text (item f "name") in
              if text (item f "dir") = "!" then
                (values @ [read m {pre = src, post = "", fields = [], before = "s", after = ""} (v, false)], fields, binders)
              else if i >= length ts then
                raise Refused ("the channel " ^ channel ^ " declares no type of its field " ^ string_of_int (i + 1))
              else
                let
                  val set = type_set m (nth ts i);
                  val b = "csdf_f_" ^ string_of_int i;
                in (values @ [b], (v, b) :: fields, binders @ [(b, set)]) end
            end;
          val (values, fields, binders) =
            fold (fn f => fn acc => field (f, acc)) (map_index I (items (item e "fields"))) ([], [], []);
        in ("Csdf_Event ''" ^ channel ^ "'' [" ^ commas values ^ "]", fields, binders) end;
    val sc = {pre = src, post = dst, fields = fields, before = "s", after = "s'"};
    val guard = clauses m sc (the_default Null (get e "guard"));
    val effect = clauses m sc (the_default Null (get e "post"));
    val body = fold_rev (fn (b, set) => fn body => "(\092<exists>" ^ b ^ "\092<in>" ^ set ^ ". " ^ body ^ ")")
      binders (conj (("e = " ^ event) :: guard @ effect));
  in conj (pre @ post @ [body]) end;

fun ends (m: model) =
  disj (map (fn e => "csdf_control s = " ^ name (text (item e "src"))) (items (the_default Null (get (#diagram m) "ends"))));

(* The text of the model theory, importing imports, the functions of the
   environment of their arities. *)
fun theory name imports arities init trans ends =
  "theory " ^ name ^ "\n  imports " ^ space_implode " " imports ^ "\nbegin\n\n" ^
  "locale csdf_diagram" ^
  String.concat (map_index (fn (k, n) =>
    (if k = 0 then " =\n  fixes " else "\n    and ") ^ "csdf_env_" ^ string_of_int k ^ " :: \"" ^
    String.concat (replicate n "val \092<Rightarrow> ") ^ "bool\"") arities) ^
  "\nbegin\n\n" ^
  "definition csdf_init :: \"csdf_state set\" where\n  \"csdf_init = {s. " ^ init ^ "}\"\n\n" ^
  "definition csdf_trans :: \"(csdf_state \092<times> csdf_event \092<times> csdf_state) set\" where\n  \"csdf_trans = {(s, e, s'). " ^ trans ^ "}\"\n\n" ^
  "definition csdf_ends :: \"csdf_state set\" where\n  \"csdf_ends = {s. " ^ ends ^ "}\"\n\n" ^
  "end\n\nend\n";

fun nonempty d k = not (null (items (the_default Null (get d k))));

(* The definitions of the model of the diagram with the checks data: its
   initial states, transitions and the states an end edge leaves, and the
   arities of the functions of its environment. *)
fun model_parts diagram checks =
  let
    val language = (case get diagram "language" of SOME l => the_default Null (get l "name") | NONE => Null);
    val _ = if equal (language, Str "isabelle") then () else raise Refused "the diagram is not written in isabelle";
    val post_mode = text (item diagram "post_mode");
    val _ =
      if post_mode <> "predicate" then raise untranslated ("the post mode " ^ post_mode)
      else if nonempty diagram "families" then raise untranslated "a promoted diagram"
      else if nonempty diagram "assumes" then raise untranslated "an assume note"
      else if nonempty checks "ghosts" then raise untranslated "a ghost"
      else ();
    val env = sort_strings (map fst (entries (the_default Null (get checks "environment"))));
    val m = {diagram = diagram, types = the_default (Dict []) (get checks "types"), env = env};
    val i = init m;
    val trans = disj (map (edge m) (items (the_default Null (get diagram "edges"))));
    val e = ends m;
  in (i, trans, e, map (count "$_") env) end;

(* The string field k of the request r, default when r has none. *)
fun optional r k default =
  (case get r k of
    SOME (Str x) => x
  | SOME _ => raise Refused ("malformed request: " ^ dumps r)
  | NONE => default);

fun emit library defs request =
  let
    val name = optional request "theory" model_theory;
    val _ = if member (op =) [model_theory, spec_theory, impl_theory] name then ()
      else raise Refused ("no model theory " ^ go_quote name ^ ": give " ^ model_theory ^ ", " ^ spec_theory ^ " or " ^ impl_theory);
    val (i, trans, e, arities) = model_parts (item request "diagram") (item request "checks");
    val imports = "Csdf_Model" :: map (unsuffix ".thy") (sort_strings defs);
    val model = (name ^ ".thy", theory name imports arities i trans e);
  in sort (string_ord o apply2 fst) (model :: library) end;

val obligation_theory = "Csdf_Obligation";

(* The model theories an obligation of the kind is stated over, one for
   each diagram it takes. *)
fun theories "refinement" = [spec_theory, impl_theory]
  | theories _ = [model_theory];

(* The definition name of the model theory m, as an obligation reads it:
   by the qualifier of its locale in a refinement. *)
fun qualified m name = if m = model_theory then name else unprefix "Csdf_" m ^ "." ^ name;

fun sides m = map (qualified m) ["csdf_init", "csdf_trans", "csdf_ends"];

fun livelock_free name m = (name, space_implode " " ("csdf_livelock_free" :: take 2 (sides m)));

(* The theorems of the kind, in the mode for a refinement, over the
   models: each its name and statement. *)
fun theorems kind mode checks =
  (case kind of
    "invariant" =>
      (case items (the_default Null (get checks "invariants")) of
        [] => raise Refused "the checks data gives no invariant"
      | invs => map_index (fn (i, inv) =>
          ("invariant_" ^ string_of_int i, "csdf_invariant csdf_init csdf_trans " ^ text (item inv "holds"))) invs)
  | "deadlock-free" => [("deadlock_free", "csdf_deadlock_free csdf_init csdf_trans csdf_ends")]
  | "livelock-free" => [livelock_free "livelock_free" model_theory]
  | "refinement" =>
      let val both = space_implode " " (sides spec_theory @ sides impl_theory) in
        (case mode of
          "trace" => [("refines_t", "csdf_traces_refine " ^ both)]
        | "stable-failure" => [("refines_f", "csdf_failures_refine " ^ both)]
        | "failures-divergence" =>
            [("refines_f", "csdf_failures_refine " ^ both),
             livelock_free "spec_livelock_free" spec_theory, livelock_free "impl_livelock_free" impl_theory]
        | _ => raise Refused ("no mode of refinement " ^ go_quote mode ^ ": give trace, stable-failure or failures-divergence"))
      end
  | _ => raise Refused ("no kind of obligation " ^ go_quote kind));

(* The context the theorems over the model theories ms are stated in: the
   locale of the one model, or a locale of those of a refinement's, each
   by its qualifier, of the environment of the arities. *)
fun context [_] _ = "context csdf_diagram\n"
  | context ms arities =
      "locale csdf_refinement =" ^
      space_implode " +" (map (fn m => " " ^ unprefix "Csdf_" m ^ ": " ^ m ^ ".csdf_diagram" ^
        String.concat (map_index (fn (k, _) => " csdf_env_" ^ string_of_int k) arities)) ms) ^ "\n";

fun obligation request =
  let
    val kind = text (item request "kind");
    val diagrams = items (item request "diagrams");
    val checks = item request "checks";
    val ms = theories kind;
    val _ = if length diagrams = length ms then ()
      else raise Refused ("an obligation of " ^ kind ^ " takes " ^ string_of_int (length ms) ^ " diagram(s), not " ^ string_of_int (length diagrams));
    val parts = map (fn d => model_parts d checks) diagrams;
    val thms = theorems kind (optional request "mode" "") checks;
    val text =
      "theory " ^ obligation_theory ^ "\n  imports " ^ space_implode " " ms ^ "\nbegin\n\n" ^
      context ms (#4 (hd parts)) ^ "begin\n\n" ^
      String.concat (map (fn (n, st) => "theorem " ^ n ^ ": \"" ^ st ^ "\"\n  oops\n\n") thms) ^
      "end\n\nend\n";
    val root = "session " ^ obligation_theory ^ " = HOL +\n  sessions\n    \"HOL-Library\"\n  theories\n    " ^ obligation_theory ^ "\n";
  in [(obligation_theory ^ ".thy", text), ("ROOT", root)] end;
end;
