(* The markers of the proof glues, version 2, as Isabelle spells them
   (docs/NO_BUILTIN_SYNTAX.md, Proof glues; csdf/glue/provermarkers): each
   construct an application of the skeleton's constant the construct table
   names (csdfbmc/constructs/constructs.json, "spellings"), its arguments
   in the order of the construct. *)

signature CSDF_MARKERS =
sig
  exception Refused of string
  type construct
  val read_constructs: Csdf_Json.value -> construct list
  val render: construct list -> Csdf_Json.value -> Csdf_Json.value -> Csdf_Json.value
  val lift: Proof.context -> construct list -> Csdf_Json.value -> Csdf_Json.value
end;

structure Csdf_Markers: CSDF_MARKERS =
struct

open Csdf_Json;

(* What the markers cannot spell or read: the message of the answer's error. *)
exception Refused of string;

fun refuse msg = raise Refused msg;

type construct =
  {name: string, term: bool, shapes: string list, rest: string option, least: int, optional: int,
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
           optional = (case get r "optional" of SOME (Int n) => n | _ => 0),
           fields = (case get r "fields" of SOME (List _) => SOME (strs (get r "fields")) | _ => NONE),
           spelling =
             (case Option.mapPartial (fn s => get s "isabelle") (get r "spellings") of
               SOME (Str s) => s
             | _ => refuse "constructs.json")};
        (* A row that may leave out shapes has a phrase for that in every
           language it has a template in (constructs.Row.Check). *)
        fun keys v = (case v of SOME (Dict kvs) => map fst kvs | _ => []);
        fun check r =
          let val c = row r in
            (case List.find (fn l => not (member (op =) (keys (get r "omitted_templates")) l))
                (if #optional c > 0 then keys (get r "templates") else []) of
              SOME l => refuse ("the construct " ^ #name c ^ " may leave out arguments but has no omitted template in " ^ l)
            | NONE => c)
          end;
      in map check rows end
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
      | SOME fs =>
          let
            val given = take_prefix (fn f => is_some (get args f)) fs;
            val left = drop (length given) fs;
          in
            if exists (fn f => is_some (get args f)) left orelse length given < length fs - #optional c then
              refuse ("the construct " ^ #name c ^ " is given no '" ^ hd left ^ "', a field it may not leave out")
            else map (fn f => the (get args f)) given
          end);
    val n = length (#shapes c);
    val (fixed, rest) = (take n args, drop n args);
    val _ =
      if length fixed < n - #optional c orelse (is_none (#rest c) andalso not (null rest))
        orelse (is_some (#rest c) andalso length rest < #least c)
      then refuse ("the construct " ^ #name c ^ " takes no " ^ string_of_int (length args) ^ " arguments")
      else ();
    val out = chars (#spelling c) @ maps (fn (s, a) => Chr " " :: arg cs s a) (take (length fixed) (#shapes c) ~~ fixed);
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

(* lift *)

(* An atom is read by Isabelle's own inner syntax: Syntax.tokenize cuts it
   into tokens, each hole read as the identifier csdfholeN, and
   Syntax.parse_term reads the literals. Which tokens make a conjunct or
   an argument is decided on the tokens, as csdf/glue/provermarkers does. *)

val prefix = "csdf_";
val hole_name = "csdfhole";

(* KNil is [], which Isabelle's lexer reads as one token. *)
datatype kind = KHole | KStr | KId | KNum | KNil | KPunct | KOp;

(* A token: its kind, its text, the hole it is, and the symbols it spans,
   [a, b), of the atom's text. *)
type token = {kind: kind, text: string, hole: int, a: int, b: int};

exception Not_Marker;

val looser =
  map (fn s => if String.isPrefix "<" s then String.str #"\\" ^ s else s)
    ["<or>", "<longrightarrow>", "<longleftrightarrow>", "<Longrightarrow>", "<forall>", "<exists>",
     "<lambda>", "<equiv>", "|", "-->", "<->", "&", "if", "let", "case", "ALL", "EX", "%"];

fun hole_of text =
  if String.isPrefix hole_name text
  then Int.fromString (String.extract (text, size hole_name, NONE)) else NONE;

(* The atom's text with each hole an identifier set apart by spaces, and,
   for each of its symbols, the piece of the atom it is: none for the
   symbols that only spell a hole but its first. *)
fun source pieces =
  let
    fun runs [] = []
      | runs (Hole h :: rest) = Hole h :: runs rest
      | runs (Chr c :: rest) =
          (case runs rest of
            Chr d :: rest' => Chr (c ^ d) :: rest'
          | rest' => Chr c :: rest');
    fun segment (Chr text) = (text, map (SOME o Chr) (Symbol.explode text))
      | segment (Hole h) =
          let val name = hole_name ^ string_of_int h in
            (" " ^ name ^ " ", NONE :: SOME (Hole h) :: replicate (size name) NONE)
          end;
    val segments = map segment (runs pieces);
  in (String.concat (map fst segments), maps snd segments) end;

fun tokenize ctxt text =
  let
    val syms = Symbol_Pos.explode (text, Position.start);
    val toks = Syntax.tokenize (Proof_Context.syntax_of ctxt) {raw = false} syms
      handle ERROR msg => refuse ("does not read as Isabelle: " ^ msg);
    fun kind t =
      let val s = Lexicon.str_of_token t in
        (case Lexicon.kind_of_token t of
          Lexicon.Ident => (case hole_of s of SOME _ => KHole | NONE => KId)
        | Lexicon.Long_Ident => KId
        | Lexicon.Var => KId
        | Lexicon.Num => KNum
        | Lexicon.Float => KNum
        | Lexicon.Str => KStr
        | Lexicon.String => KStr
        | _ =>
            if member (op =) ["(", ")", "[", "]", ","] s then KPunct
            else if s = "[]" then KNil
            else if s <> "" andalso CharVector.all Char.isDigit s then KNum
            else KOp)
      end;
    (* Every token of text exploded from Position.start has an offset; one
       without is a fault of this code, not of the atom. *)
    fun offset p =
      (case Position.offset_of p of
        SOME i => i - 1
      | NONE => error "Csdf_Markers: a token of Syntax.tokenize has no offset");
    fun token t =
      let val (p, q) = Lexicon.range_of_token t; val s = Lexicon.str_of_token t in
        {kind = kind t, text = s, hole = the_default ~1 (hole_of s), a = offset p, b = offset q}
      end;
  in map token (filter Lexicon.is_proper toks) end;

fun is_punct (t: token) v = #kind t = KPunct andalso #text t = v;
fun opens t = is_punct t "(" orelse is_punct t "[";
fun closes t = is_punct t ")" orelse is_punct t "]";

fun top_level (toks: token list) =
  let
    fun go [] _ acc = rev acc
      | go (t :: ts) d acc =
          if opens t then go ts (d + 1) acc
          else if closes t then go ts (d - 1) acc
          else go ts d (if d = 0 then t :: acc else acc);
  in go toks 0 [] end;

fun check_balanced (toks: token list) =
  let
    fun go [] [] = ()
      | go [] _ = refuse "holds an unclosed bracket"
      | go (t :: ts) stack =
          if opens t then go ts (#text t :: stack)
          else if closes t then
            (case stack of
              o_ :: rest =>
                if (o_ = "(" andalso #text t = ")") orelse (o_ = "[" andalso #text t = "]") then go ts rest
                else refuse "holds an unbalanced bracket"
            | [] => refuse "holds an unbalanced bracket")
          else go ts stack;
  in go toks [] end;

(* Isabelle's pre-terms, as parse_term gives them, read as literals; the
   constants are named in full, as the ML of the glue is loaded with no
   context to expand antiquotations in. *)
fun strip (Const ("_type_constraint_", _) $ t) = strip t
  | strip (t $ u) = strip t $ strip u
  | strip (Abs (x, T, t)) = Abs (x, T, strip t)
  | strip t = t;

fun dest_num (Const ("Groups.zero_class.zero", _)) = SOME 0
  | dest_num (Const ("Groups.one_class.one", _)) = SOME 1
  | dest_num (Const ("Num.numeral_class.numeral", _) $ bits) =
      let
        fun num (Const ("Num.num.One", _)) = SOME 1
          | num (Const ("Num.num.Bit0", _) $ b) = Option.map (fn n => 2 * n) (num b)
          | num (Const ("Num.num.Bit1", _) $ b) = Option.map (fn n => 2 * n + 1) (num b)
          | num _ = NONE;
      in num bits end
  | dest_num (Const ("Groups.uminus_class.uminus", _) $ t) =
      (case dest_num t of SOME n => if n > 0 then SOME (~ n) else NONE | NONE => NONE)
  | dest_num _ = NONE;

fun dest_bool (Const ("HOL.True", _)) = SOME true
  | dest_bool (Const ("HOL.False", _)) = SOME false
  | dest_bool _ = NONE;

fun dest_list (Const ("List.list.Nil", _)) = SOME []
  | dest_list (Const ("List.list.Cons", _) $ x $ xs) = Option.map (cons x) (dest_list xs)
  | dest_list _ = NONE;

fun dest_char t =
  (case strip_comb t of
    (Const ("String.char.Char", _), bits) =>
      if length bits = 8 then
        Option.map (fn bs => fold_rev (fn b => fn n => 2 * n + (if b then 1 else 0)) bs 0)
          (fold_rev (fn b => fn acc => Option.mapPartial (fn xs => Option.map (fn x => x :: xs) (dest_bool b)) acc) bits (SOME []))
      else NONE
  | _ => NONE);

fun dest_string t =
  Option.mapPartial (fn cs =>
    fold_rev (fn c => fn acc => Option.mapPartial (fn s => Option.map (fn n => String.str (Char.chr n) ^ s) (dest_char c)) acc)
      cs (SOME "")) (dest_list t);

fun all_some xs = fold_rev (fn x => fn acc => Option.mapPartial (fn ys => Option.map (fn y => y :: ys) x) acc) xs (SOME []);

fun dest_value t =
  (case strip_comb t of
    (Free ("ValInt", _), [n]) => Option.map Int (dest_num n)
  | (Free ("ValBool", _), [b]) => Option.map Bool (dest_bool b)
  | (Free ("ValString", _), [s]) => Option.map Str (dest_string s)
  | (Free ("ValFloat", _), [neg, sg, ex]) =>
      (case (dest_bool neg, dest_num sg, dest_num ex) of
        (SOME n, SOME s, SOME e) =>
          if s < 0 orelse not (s mod 2 = 1 orelse (s = 0 andalso e = 0 andalso not n)) then NONE
          else
            let val r = Real.fromLargeInt s * Math.pow (2.0, Real.fromInt e) in
              if Real.isFinite r andalso (s = 0 orelse Real.!= (r, 0.0))
              then SOME (Float (if n then ~ r else r)) else NONE
            end
      | _ => NONE)
  | (Free ("ValArray", _), [xs]) =>
      Option.map (fn vs => Dict [("tuple", List vs)]) (Option.mapPartial (all_some o map dest_value) (dest_list xs))
  | (Free ("ValDict", _), [xs]) =>
      let
        fun entry (Const ("Product_Type.Pair", _) $ k $ v) =
              (case (dest_string k, dest_value v) of (SOME k, SOME v) => SOME (k, v) | _ => NONE)
          | entry _ = NONE;
      in
        (case Option.mapPartial (all_some o map entry) (dest_list xs) of
          SOME kvs =>
            if map fst kvs = sort_distinct string_ord (map fst kvs)
            then SOME (Dict [("map", List (map (fn (k, v) => List [Str k, v]) kvs))]) else NONE
        | NONE => NONE)
      end
  | _ => NONE);

fun lift ctxt cs atom =
  let
    val pieces = flatten atom;
    val primed = (case get atom "primed" of SOME (List ps) => List ps | _ => refuse "an atom carries primed");
    val shown = String.concat (map (fn Chr c => c | Hole h => "$" ^ string_of_int h) pieces);
    fun parse s = strip (Syntax.parse_term ctxt s);
    fun spelling (c: construct) = #spelling c;
    fun by_spelling s = List.find (fn c => spelling c = s) cs;
    fun signature_of (c: construct) =
      space_implode " " (spelling c ::
        map_index (fn (i, s) => String.map Char.toUpper s ^
          (if i >= length (#shapes c) - #optional c then "?" else "")) (#shapes c) @
        (case #rest c of SOME r => ["[" ^ String.map Char.toUpper r ^ ", ...]"] | NONE => []));

    val (text, origin) = source pieces;
    fun read toks =
      let
        val t = Vector.fromList toks;
        val n = Vector.length t;
        fun tok k = Vector.sub (t, k);
        (* the pieces of tokens a to b - 1 *)
        fun slice a b = map_filter I (List.take (List.drop (origin, #a (tok a)), #b (tok (b - 1)) - #a (tok a)));
        fun atom_of a b =
          let val (txt, hs) = unflatten (slice a b) in
            Dict [("text", List (map Str txt)), ("holes", List (map Int hs)), ("primed", primed)]
          end;
        fun text_of a b = fst (source (slice a b));
        fun closing a =
          let
            fun go k d =
              if k >= n then refuse "holds an unclosed bracket"
              else if opens (tok k) then go (k + 1) (d + 1)
              else if closes (tok k) then (if d = 1 then k else go (k + 1) (d - 1))
              else go (k + 1) d;
          in go a 0 end;
        fun enclosed a b = b - a >= 2 andalso is_punct (tok a) "(" andalso closing a = b - 1;
        fun starts_marker a = a < n andalso #kind (tok a) = KId andalso String.isPrefix prefix (#text (tok a));
        fun application_end k =
          let
            fun go j =
              if j >= n then j
              else if opens (tok j) then go (closing j + 1)
              else if #kind (tok j) = KPunct orelse #kind (tok j) = KOp then j
              else go (j + 1);
          in go (k + 1) end;
        fun split_at pred a b =
          let
            fun go k d start acc =
              if k >= b then rev ((start, b) :: acc)
              else if opens (tok k) then go (k + 1) (d + 1) start acc
              else if closes (tok k) then go (k + 1) (d - 1) start acc
              else if d = 0 andalso pred (tok k) then go (k + 1) d (k + 1) ((start, k) :: acc)
              else go (k + 1) d start acc;
          in go a 0 a [] end;
        fun conjuncts a b =
          let val out = split_at (fn tk => #kind tk = KOp andalso #text tk = and_symbol) a b in
            if exists (fn (x, y) => x = y) out then refuse "holds a conjunction of an empty operand" else out
          end;
        fun items a b =
          if b - a = 1 andalso #kind (tok a) = KNil then []
          else if not (is_punct (tok a) "[" andalso closing a = b - 1) then raise Not_Marker
          else
            let val out = split_at (fn tk => is_punct tk ",") (a + 1) (b - 1) in
              if b - a = 2 then []
              else if exists (fn (x, y) => x = y) out then raise Not_Marker else out
            end;
        fun tuple_items a b =
          if not (enclosed a b) then raise Not_Marker
          else split_at (fn tk => is_punct tk ",") (a + 1) (b - 1);
        fun groups a b =
          let
            fun go k acc =
              if k >= b then rev acc
              else if opens (tok k) then go (closing k + 1) ((k, closing k + 1) :: acc)
              else if #kind (tok k) = KPunct then refuse ("holds '" ^ #text (tok k) ^ "' where an argument is wanted")
              else go (k + 1) ((k, k + 1) :: acc);
          in go a [] end;
        fun hole (a, b) = if b - a = 1 andalso #kind (tok a) = KHole then #hole (tok a) else raise Not_Marker;
        fun string_arg (a, b) =
          (case (dest_string (parse (text_of a b)) handle ERROR _ => NONE) of
            SOME s => s
          | NONE => raise Not_Marker);

        fun expr a b =
          (case conjuncts a b of
            [_] => operand a b
          | parts => Dict [("and", List (map (fn (x, y) => operand x y) parts))])
        and operand a b =
          if starts_marker a then
            let val c = the (by_spelling (#text (tok a))) in
              if #term c then
                refuse ("applies " ^ spelling c ^ " where a conjunct stands: want " ^ signature_of c ^
                  ", a TERM, where a TERM stands")
              else construct a b
            end
          else if enclosed a b then
            if exists (fn (x, _) => starts_marker x) (conjuncts (a + 1) (b - 1)) then expr (a + 1) (b - 1)
            else Dict [("atom", atom_of (a + 1) (b - 1))]
          else Dict [("atom", atom_of a b)]
        and construct a b =
          let
            val c = the (by_spelling (#text (tok a)));
            val args = groups (a + 1) b;
            val want = length (#shapes c) + (if is_some (#rest c) then 1 else 0);
            val _ =
              if length args > want orelse length args < want - #optional c then
                refuse ("applies " ^ spelling c ^ " to " ^ string_of_int (length args) ^ " arguments, but it takes " ^
                  string_of_int want ^ ": want " ^ signature_of c)
              else ();
            val values =
              (map (fn (s, r) => arg s r) (take (length args) (#shapes c) ~~ take (length (#shapes c)) args) @
                (case #rest c of
                  SOME s =>
                    let val rest = map (arg s) (items (fst (List.last args)) (snd (List.last args))) in
                      if length rest < #least c then raise Not_Marker else rest
                    end
                | NONE => []))
              handle Not_Marker =>
                refuse ("applies " ^ spelling c ^ " to arguments of another shape: want " ^ signature_of c);
            val bound_twice =
              exists (fn ("bindings", List bs) =>
                  let val hs = map (fn b => the_default Null (get b "hole")) bs in
                    length (distinct Csdf_Json.equal hs) <> length hs
                  end
                | _ => false) (take (length values) (#shapes c) ~~ take (length (#shapes c)) values);
            val _ =
              if bound_twice then
                refuse ("applies " ^ spelling c ^ " binding a hole twice: want " ^ signature_of c ^ ", each hole bound once")
              else ();
          in
            Dict [(#name c,
              (case #fields c of
                NONE => List values
              | SOME fs => Dict (take (length values) fs ~~ values)))]
          end
        and arg "term" (a, b) =
              if b - a = 1 andalso #kind (tok a) = KHole then Dict [("arg", Int (#hole (tok a)))]
              else if not (enclosed a b) then raise Not_Marker
              else if starts_marker (a + 1) andalso #term (the (by_spelling (#text (tok (a + 1))))) then
                construct (a + 1) (b - 1)
              else
                (case (dest_value (parse (text_of (a + 1) (b - 1))) handle ERROR _ => NONE) of
                  SOME v => Dict [("value", v)]
                | NONE => Dict [("term", atom_of (a + 1) (b - 1))])
          | arg "string" r = Str (string_arg r)
          | arg "hole" r = Int (hole r)
          | arg "holes" (a, b) = List (map (Int o hole) (items a b))
          | arg "pairs" (a, b) =
              List (map (fn (x, y) =>
                (case tuple_items x y of
                  [p, q] => List [Int (hole p), Int (hole q)]
                | _ => raise Not_Marker)) (items a b))
          | arg "bindings" (a, b) =
              (case items a b of
                [] => raise Not_Marker
              | xs =>
                  List (map (fn (x, y) =>
                    (case tuple_items x y of
                      [p, q] =>
                        let
                          val h = hole p;
                          val is_primed = (case primed of List ps => h < length ps andalso Csdf_Json.equal (nth ps h, Bool true) | _ => false);
                        in Dict [("hole", Int h), ("primed", Bool is_primed), ("term", arg "term" q)] end
                    | _ => raise Not_Marker)) xs))
          | arg "form" (a, b) =
              if not (enclosed a b) orelse b - a = 2 then raise Not_Marker else expr (a + 1) (b - 1)
          | arg _ _ = raise Not_Marker;

        val top = top_level toks;
        val has_looser = exists (fn tk => (#kind tk = KId orelse #kind tk = KOp) andalso member (op =) looser (#text tk)) top;
        val conjoins = exists (fn tk => #kind tk = KOp andalso #text tk = and_symbol) top;
        val reserved = filter (fn tk => #kind tk = KId andalso String.isPrefix prefix (#text tk)) toks;
      in
        if null reserved then
          if not conjoins orelse has_looser orelse n = 0 then Null
          else (expr 0 n handle Refused _ => Null | Not_Marker => Null)
        else
          let
            val _ =
              (case List.find (fn tk => is_none (by_spelling (#text tk))) reserved of
                SOME tk =>
                  refuse ("applies " ^ #text tk ^ ", which is no constant of the isabelle markers: the constants are " ^
                    space_implode ", " (sort_strings (map spelling cs)))
              | NONE => ());
            val _ = check_balanced toks;
            val _ =
              Vector.appi (fn (k, tk) =>
                if #kind tk = KId andalso String.isPrefix prefix (#text tk) then ignore (construct k (application_end k)) else ()) t;
            (* a marker is a term of Isabelle *)
            val _ = parse text handle ERROR msg => refuse ("does not parse as a term of Isabelle: " ^ msg);
          in
            if has_looser then Null
            else if conjoins then expr 0 n
            else if not (starts_marker 0) orelse application_end 0 <> n then Null
            else operand 0 n
          end
      end;
  in
    if not (String.isSubstring prefix text) then
      (read (tokenize ctxt text) handle Refused _ => Null)
    else
      read (tokenize ctxt text)
      handle Refused msg => refuse ("the atom '" ^ shown ^ "' " ^ msg)
  end;

end;
