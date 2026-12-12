(* The requests of the evaluator protocol the Isabelle proof glue answers,
   as csdfglue-isabelle-noprover answers them (csdf/glue/noprover,
   csdf/internal/pyprotocol). *)

signature CSDF_PROTOCOL =
sig
  type session
  val session: Csdf_Markers.construct list -> (string * string) list -> (string * string) list -> session
  val answer: session -> string -> session * string
end;

structure Csdf_Protocol: CSDF_PROTOCOL =
struct

open Csdf_Json;

val protocol = 3;
val language = "isabelle";

(* A session: the construct table, the files of DEFS and those of the base
   library of the model (csdf/proofmodel) by their names, and whether
   hello has been answered. *)
type session = {constructs: Csdf_Markers.construct list, files: (string * string) list,
  library: (string * string) list, greeted: bool};

fun session constructs files library = {constructs = constructs, files = files, library = library, greeted = false};

(* A request the glue refuses: its message, said after "malformed request: ". *)
exception Malformed of string;

(* Python's repr of a value as JSON reads it. *)
fun repr Null = "None"
  | repr (Bool true) = "True"
  | repr (Bool false) = "False"
  | repr (Int i) = Csdf_Json.dumps (Int i)
  | repr (Float r) = Csdf_Json.dumps (Float r)
  | repr (Str s) =
      let
        val q = if CharVector.exists (fn c => c = #"'") s andalso not (CharVector.exists (fn c => c = #"\"") s)
          then #"\"" else #"'";
        fun esc c =
          if c = q orelse c = #"\\" then "\\" ^ String.str c
          else if c = #"\n" then "\\n" else if c = #"\r" then "\\r" else if c = #"\t" then "\\t"
          else if Char.ord c < 0x20 orelse Char.ord c = 0x7F
          then "\\x" ^ StringCvt.padLeft #"0" 2 (String.map Char.toLower (Int.fmt StringCvt.HEX (Char.ord c)))
          else String.str c;
      in String.str q ^ String.translate esc s ^ String.str q end
  | repr (List vs) = "[" ^ space_implode ", " (map repr vs) ^ "]"
  | repr (Dict kvs) = "{" ^ space_implode ", " (map (fn (k, v) => repr (Str k) ^ ": " ^ repr v) kvs) ^ "}";

(* Python's str of a value. *)
fun py_str (Str s) = s
  | py_str v = repr v;

fun field r name =
  (case get r name of
    SOME v => v
  | NONE => raise Malformed ("a request " ^ repr (the_default Null (get r "op")) ^ " carries " ^ repr (Str name)));

(* The top-level conjuncts of a FORM, those of a nested and in their place;
   a FORM that is no and is its one conjunct (pyprotocol.ConjunctsOf). *)
fun conjuncts_of form =
  (case get form "and" of
    SOME (List fs) => maps conjuncts_of fs
  | _ => [form]);

(* A conjunct render refuses: its message, said after "ValueError: ", as
   render says it. *)
exception Unrendered of string;

(* The answer to lift of a FORM lifted, Null for an atom kept opaque: with
   its conjuncts, each an ATOM as the glue writes it, an inner atom as it is
   and any other by render (pyprotocol.LiftAnswer). *)
fun lift_answer Null _ = Dict [("lifted", Null)]
  | lift_answer lifted render =
      Dict [("lifted", lifted), ("conjuncts", List (map (fn f =>
        (case get f "atom" of
          SOME atom => atom
        | NONE => render f handle Csdf_Markers.Refused msg => raise Unrendered msg)) (conjuncts_of lifted)))];

(* The context atoms are read in: Main's, built at the first atom read. *)
val context =
  let val ctxt = Unsynchronized.ref NONE in
    fn () =>
      (case ! ctxt of
        SOME c => c
      | NONE =>
          let val c = Proof_Context.init_global (Theory.begin_theory ("Csdf_Glue", Position.none) [Thy_Info.get_theory "Main"])
          in ctxt := SOME c; c end)
  end;

fun error msg = Dict [("error", Str msg)];

fun strings (List vs) = map (fn Str s => s | v => raise Malformed ("not a text: " ^ repr v)) vs
  | strings v = raise Malformed ("not a list: " ^ repr v);

fun define r =
  (case get r "target" of
    SOME t =>
      if not (equal (t, Null)) andalso not (equal (t, Str language))
      then SOME (error ("this glue reads " ^ language ^ ", not " ^ py_str t)) else NONE
  | NONE => NONE)
  |> (fn SOME refused => refused | NONE =>
    let val params = field r "params" in
      (case (get r "atom", get r "function") of
        (SOME atom, _) =>
          let
            val text = strings (field atom "text");
            val holes = (case field atom "holes" of List hs => hs | v => raise Malformed (repr v));
            val ps = strings params;
            fun piece (Int h, p) = nth ps h ^ p
              | piece (v, _) = raise Malformed (repr v);
          in
            Dict [("definition", Str (hd text ^ String.concat (map piece (holes ~~ take (length holes) (tl text)))))]
          end
      | (NONE, SOME (Str f)) => Dict [("definition", Str (space_implode " " (f :: strings params)))]
      | _ => (field r "type"; Dict [("definition", Null)]))
    end);

fun hello () =
  Dict [("language", Str language), ("protocol", Int protocol), ("provides", List [Str "proof", Str "rendering", Str "emit"]),
    ("markers", Str "2"), ("reads", List [Str "1", Str "2"]), ("supports", List [Str "lift"])];

fun handle_request (s: session) r =
  let val op_ = the_default Null (get r "op") in
    if equal (op_, Str "hello") then
      if equal (the_default Null (get r "protocol"), Int protocol) then ({constructs = #constructs s, files = #files s, library = #library s, greeted = true}, hello ())
      else (s, error ("this glue speaks protocol " ^ string_of_int protocol ^ ", not " ^
        (case get r "protocol" of SOME v => repr v | NONE => "1")))
    else if not (#greeted s) then (s, error "say hello first: the protocol is agreed on by hello")
    else
      (s,
        (case op_ of
          Str "define" => define r
        | Str "defs" => Dict [("files", Dict (map (fn (name, text) => (name, Str text)) (#files s)))]
        | Str "emit" =>
            (Dict [("files", Dict (map (fn (name, text) => (name, Str text))
              (Csdf_Emit.emit (#library s) (map fst (#files s)) (field r "diagram") (field r "checks"))))]
              handle Csdf_Emit.Refused msg => error msg)
        | Str "obligation" =>
            (Dict [("files", Dict (map (fn (name, text) => (name, Str text))
              (Csdf_Emit.obligation (field r "kind") (field r "diagrams") (field r "checks"))))]
              handle Csdf_Emit.Refused msg => error msg)
        | Str "lift" =>
            let val atom = field r "atom" in
              (lift_answer (Csdf_Markers.lift (context ()) (#constructs s) atom)
                (fn f => Csdf_Markers.render (#constructs s) f (field atom "primed"))
                handle Csdf_Markers.Refused msg => error msg
                  | Unrendered msg => error ("ValueError: " ^ msg))
            end
        | Str "render" =>
            (Dict [("atom", Csdf_Markers.render (#constructs s) (field r "form") (field r "primed"))]
              handle Csdf_Markers.Refused msg => error ("ValueError: " ^ msg))
        | _ => error ("this proof glue has no request " ^ repr op_))
        handle Malformed msg => error ("malformed request: " ^ msg))
  end;

fun answer s line =
  let
    val (s', a) =
      (case Csdf_Json.loads line of
        r as Dict _ => handle_request s r
      | v => (s, error ("ValueError: a request is a JSON object, not " ^ repr v)))
      handle Decode msg => (s, error ("JSONDecodeError: " ^ msg));
  in (s', Csdf_Json.dumps a) end;

end;
