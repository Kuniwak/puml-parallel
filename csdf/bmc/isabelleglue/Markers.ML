(* The markers of the proof glues, version 2, as Isabelle spells them
   (docs/NO_BUILTIN_SYNTAX.md, Proof glues; csdfbmc.prover_markers): each
   construct an application of the skeleton's constant the construct table
   names (csdfbmc/constructs/constructs.json, "spellings"), its arguments
   in the order of the construct. *)

signature CSDF_MARKERS =
sig
  exception Refused of string
  type construct
  val read_constructs: Csdf_Json.value -> construct list
  val render: construct list -> Csdf_Json.value -> Csdf_Json.value -> Csdf_Json.value
end;

structure Csdf_Markers: CSDF_MARKERS =
struct

open Csdf_Json;

(* What the markers cannot spell or read: the message of the answer's error. *)
exception Refused of string;

fun refuse msg = raise Refused msg;

type construct =
  {name: string, term: bool, shapes: string list, rest: string option, least: int,
   fields: string list option, spelling: string};

fun read_constructs (List rows) =
      let
        fun strs v = (case v of SOME (List xs) => map (fn Str s => s | _ => refuse "constructs.json") xs | _ => []);
        fun row r : construct =
          {name = (case get r "name" of SOME (Str s) => s | _ => refuse "constructs.json"),
           term = (case get r "term" of SOME (Bool b) => b | _ => false),
           shapes = strs (get r "shapes"),
           rest = (case get r "rest" of SOME (Str s) => SOME s | _ => NONE),
           least = (case get r "least" of SOME (Int n) => n | _ => 0),
           fields = (case get r "fields" of SOME (List _) => SOME (strs (get r "fields")) | _ => NONE),
           spelling =
             (case Option.mapPartial (fn s => get s "isabelle") (get r "spellings") of
               SOME (Str s) => s
             | _ => refuse "constructs.json")};
      in map row rows end
  | read_constructs _ = refuse "constructs.json";

fun find (cs: construct list) name = List.find (fn (c: construct) => #name c = name) cs;


(* A piece of an atom: a character of its text, or a hole reading the
   argument of that index. *)
datatype piece = Chr of string | Hole of int;

fun chars s = map Chr (map String.str (String.explode s));

fun index (Int i) = if i >= 0 then Hole i else refuse "not the index of an argument"
  | index _ = refuse "not the index of an argument";

fun flatten atom =
  (case (get atom "text", get atom "holes") of
    (SOME (List (Str t :: ts)), SOME (List hs)) =>
      if length ts <> length hs then refuse "an atom has one piece of text more than it has holes"
      else
        chars t @ maps (fn (h, Str p) => index h :: chars p | _ => refuse "the text of an atom")
          (hs ~~ ts)
  | _ => refuse "not an atom");

fun unflatten pieces =
  let
    fun go [] piece texts holes = (rev (String.concat (rev piece) :: texts), rev holes)
      | go (Chr c :: rest) piece texts holes = go rest (c :: piece) texts holes
      | go (Hole h :: rest) piece texts holes = go rest [] (String.concat (rev piece) :: texts) (h :: holes);
  in go pieces [] [] [] end;


(* literals *)

(* A value of the wire (csdfbmc.protocol.from_wire), as far as a literal
   spells it: a map is its entries, keyed by any value. *)
datatype lit =
  LNone | LBool of bool | LInt of int | LFloat of real | LStr of string
| LArray of lit list | LMap of (lit * lit) list | LOther;

fun from_wire Null = LNone
  | from_wire (Bool b) = LBool b
  | from_wire (Int i) = LInt i
  | from_wire (Float r) =
      if Real.isFinite r then LFloat (if Real.== (r, 0.0) then 0.0 else r)
      else refuse "not a value in the tagged encoding"
  | from_wire (Str s) = LStr s
  | from_wire (Dict [("tuple", List vs)]) = LArray (map from_wire vs)
  | from_wire (Dict [("set", List vs)]) = (map from_wire vs; LOther)
  | from_wire (Dict [("map", List kvs)]) =
      LMap (map (fn List [k, v] => (from_wire k, from_wire v) | _ => refuse "not a value in the tagged encoding") kvs)
  | from_wire (Dict [("instance", _)]) = LOther
  | from_wire _ = refuse "not a value in the tagged encoding";

fun signed n = if n < 0 then "(-" ^ IntInf.toString (~ n) ^ ")" else IntInf.toString n;

(* r as (-1)^neg * sig * 2^exp, sig odd unless r is 0 (clause.FloatParts). *)
fun float_parts r =
  if Real.== (r, 0.0) then (false, 0, 0)
  else
    let
      val {man, exp} = Real.toManExp (Real.abs r);
      val sig0 = Real.toLargeInt IEEEReal.TO_NEAREST (Real.fromManExp {man = man, exp = 60});
      fun reduce (s, e) = if s mod 2 = 0 then reduce (s div 2, e + 1) else (s, e);
      val (s, e) = reduce (sig0, exp - 60);
    in (r < 0.0, s, e) end;

fun quotable s = CharVector.all (fn c => c >= #" " andalso c <= #"~" andalso c <> #"'" andalso c <> #"\\") s;

fun hex2 n = StringCvt.padLeft #"0" 2 (Int.fmt StringCvt.HEX n);

fun string s =
  if quotable s then "''" ^ s ^ "''"
  else "[" ^ space_implode ", " (map (fn c => "CHR 0x" ^ hex2 (Char.ord c)) (String.explode s)) ^ "]";

(* Isabelle's conjunction, the symbol \<and>; Isabelle's ML lexer reads
   the symbol in a string literal as one, so it is written by its pieces. *)
val and_symbol = String.str #"\\" ^ "<and>";

fun bool b = if b then "True" else "False";

fun literal (LBool b) = "ValBool " ^ bool b
  | literal (LInt i) = "ValInt " ^ signed i
  | literal (LFloat r) = let val (n, s, e) = float_parts r in "ValFloat " ^ bool n ^ " " ^ signed s ^ " " ^ signed e end
  | literal (LStr s) = "ValString " ^ string s
  | literal (LArray vs) = "ValArray [" ^ space_implode ", " (map literal vs) ^ "]"
  | literal (LMap kvs) =
      let
        val keyed = map (fn (LStr k, v) => (k, v) | _ => refuse "has no literal in the markers") kvs;
        (* a map keeps one entry of a key, the last *)
        val keys = sort_distinct string_ord (map fst keyed);
        fun entry k = "(" ^ string k ^ ", " ^ literal (snd (List.last (filter (fn (k', _) => k' = k) keyed))) ^ ")";
      in "ValDict [" ^ space_implode ", " (map entry keys) ^ "]" end
  | literal _ = refuse "has no literal in the markers";


(* render *)

fun only_key (Dict [(k, v)]) = (k, v)
  | only_key _ = refuse "a form or a term is an object of one key";

fun list (List xs) = xs
  | list _ = refuse "the arguments of a construct are a list";

fun seq_list items = [Chr "["] @ flat (separate [Chr ",", Chr " "] items) @ [Chr "]"];

fun top cs form =
  (case only_key form of
    ("and", fs) => conjunction cs fs
  | ("atom", a) => flatten a
  | (name, args) =>
      (case find cs name of
        SOME c => if #term c then refuse ("the construct " ^ name ^ " is a TERM, which does not stand as a conjunct")
                  else construct cs c args
      | NONE => refuse ("no construct " ^ name)))
and conjunction cs fs =
  flat (separate (chars (" " ^ and_symbol ^ " "))
    (map (fn f =>
      (case only_key f of
        ("and", _) => [Chr "("] @ top cs f @ [Chr ")"]
      | ("atom", _) => [Chr "("] @ top cs f @ [Chr ")"]
      | _ => top cs f)) (list fs)))
and construct cs (c: construct) args =
  let
    val args =
      (case #fields c of
        NONE => list args
      | SOME fs => map (fn f => (case get args f of SOME v => v | NONE => refuse ("no field " ^ f))) fs);
    val n = length (#shapes c);
    val (fixed, rest) = (take n args, drop n args);
    val _ =
      if length fixed < n orelse (is_none (#rest c) andalso not (null rest))
        orelse (is_some (#rest c) andalso length rest < #least c)
      then refuse ("the construct " ^ #name c ^ " takes no " ^ string_of_int (length args) ^ " arguments")
      else ();
    val out = chars (#spelling c) @ maps (fn (s, a) => Chr " " :: arg cs s a) (#shapes c ~~ fixed);
  in
    (case #rest c of
      SOME s => out @ [Chr " "] @ seq_list (map (arg cs s) rest)
    | NONE => out)
  end
and arg cs "term" a =
      (case only_key a of
        ("arg", i) => [index i]
      | ("value", v) => chars ("(" ^ literal (from_wire v) ^ ")")
      | ("term", t) => [Chr "("] @ flatten t @ [Chr ")"]
      | (kind, args) =>
          (case (kind, find cs kind) of
            ("index", SOME c) => [Chr "("] @ construct cs c args @ [Chr ")"]
          | ("field", SOME c) => [Chr "("] @ construct cs c args @ [Chr ")"]
          | _ => refuse "a term is an arg, a value, an index, a field or a term"))
  | arg _ "string" (Str s) = chars (string s)
  | arg _ "string" _ = refuse "not a name, which a marker writes as a string"
  | arg _ "hole" h = [index h]
  | arg _ "holes" hs = seq_list (map (fn h => [index h]) (list hs))
  | arg _ "pairs" ps =
      seq_list (map (fn List [a, b] => [Chr "(", index a, Chr ",", Chr " ", index b, Chr ")"]
                      | _ => refuse "a pair is two holes") (list ps))
  | arg cs "bindings" bs =
      seq_list (map (fn b =>
        (case (get b "hole", get b "term") of
          (SOME h, SOME t) => [Chr "(", index h, Chr ",", Chr " "] @ arg cs "term" t @ [Chr ")"]
        | _ => refuse "a binding is a hole and a term")) (list bs))
  | arg cs "form" f = [Chr "("] @ top cs f @ [Chr ")"]
  | arg _ shape _ = refuse ("no shape " ^ shape);

fun render cs form primed =
  let
    val (text, holes) = unflatten (top cs form);
    val primed = (case primed of List ps => ps | _ => refuse "primed is a list");
  in
    Dict [("text", List (map Str text)), ("holes", List (map Int holes)), ("primed", List primed)]
  end;

end;
