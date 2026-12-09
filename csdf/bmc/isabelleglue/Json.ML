(* JSON as Python's json module reads and writes it (json.loads and
   json.dumps(..., ensure_ascii=False)), for the glue to answer byte for
   byte as csdfglue-isabelle-noprover does (csdf/bmc/proverglue). A string is its UTF-8 bytes. *)

signature CSDF_JSON =
sig
  datatype value =
    Null | Bool of bool | Int of int | Float of real | Str of string
  | List of value list | Dict of (string * value) list
  exception Decode of string
  val loads: string -> value
  val dumps: value -> string
  val get: value -> string -> value option
  val equal: value * value -> bool
end;

structure Csdf_Json: CSDF_JSON =
struct

datatype value =
  Null | Bool of bool | Int of int | Float of real | Str of string
| List of value list | Dict of (string * value) list;

exception Decode of string;

fun get (Dict kvs) key =
      (case filter (fn (k, _) => k = key) kvs of
        [] => NONE
      | xs => SOME (snd (List.last xs)))
  | get _ _ = NONE;

(* Python's ==: a truth value is the integer 0 or 1, and an integer equals
   the float of its value. *)
fun number (Bool b) = SOME (Real.fromInt (if b then 1 else 0))
  | number (Int i) = SOME (Real.fromLargeInt i)
  | number (Float r) = SOME r
  | number _ = NONE;

fun equal (Null, Null) = true
  | equal (Str a, Str b) = a = b
  | equal (List a, List b) = length a = length b andalso ListPair.all equal (a, b)
  | equal (Dict a, Dict b) =
      length a = length b andalso
      List.all (fn (k, v) => (case get (Dict b) k of SOME w => equal (v, w) | NONE => false)) a
  | equal (Int a, Int b) = a = b
  | equal (Int a, Bool b) = a = (if b then 1 else 0)
  | equal (Bool a, Int b) = equal (Int b, Bool a)
  | equal (Bool a, Bool b) = a = b
  | equal (x, y) =
      (case (number x, number y) of
        (SOME a, SOME b) => Real.== (a, b)
      | _ => false);


(* decoding *)

fun utf8 cp =
  let
    fun byte n = String.str (Char.chr n);
  in
    if cp < 0x80 then byte cp
    else if cp < 0x800 then byte (0xC0 + cp div 0x40) ^ byte (0x80 + cp mod 0x40)
    else if cp < 0x10000 then
      byte (0xE0 + cp div 0x1000) ^ byte (0x80 + cp div 0x40 mod 0x40) ^ byte (0x80 + cp mod 0x40)
    else
      byte (0xF0 + cp div 0x40000) ^ byte (0x80 + cp div 0x1000 mod 0x40) ^
        byte (0x80 + cp div 0x40 mod 0x40) ^ byte (0x80 + cp mod 0x40)
  end;

fun loads text =
  let
    val n = size text;
    fun at i = if i < n then SOME (String.sub (text, i)) else NONE;
    fun fail i what = raise Decode (what ^ ": char " ^ string_of_int i);
    fun ws i = (case at i of SOME c => if Char.isSpace c then ws (i + 1) else i | NONE => i);
    fun expect i s =
      if String.isPrefix s (String.extract (text, i, NONE)) then i + size s
      else fail i "Expecting value";
    fun hex i =
      if i + 4 > n then fail i "Invalid \\uXXXX escape"
      else
        (case StringCvt.scanString (Int.scan StringCvt.HEX) (String.substring (text, i, 4)) of
          SOME v => if CharVector.all Char.isHexDigit (String.substring (text, i, 4)) then v
                    else fail i "Invalid \\uXXXX escape"
        | NONE => fail i "Invalid \\uXXXX escape");
    fun str i acc =
      (case at i of
        NONE => fail i "Unterminated string starting at"
      | SOME #"\"" => (String.concat (rev acc), i + 1)
      | SOME #"\\" =>
          (case at (i + 1) of
            SOME #"\"" => str (i + 2) ("\"" :: acc)
          | SOME #"\\" => str (i + 2) ("\\" :: acc)
          | SOME #"/" => str (i + 2) ("/" :: acc)
          | SOME #"b" => str (i + 2) ("\b" :: acc)
          | SOME #"f" => str (i + 2) ("\f" :: acc)
          | SOME #"n" => str (i + 2) ("\n" :: acc)
          | SOME #"r" => str (i + 2) ("\r" :: acc)
          | SOME #"t" => str (i + 2) ("\t" :: acc)
          | SOME #"u" =>
              let val u = hex (i + 2) in
                if u >= 0xD800 andalso u < 0xDC00 andalso at (i + 6) = SOME #"\\" andalso at (i + 7) = SOME #"u"
                then
                  let val l = hex (i + 8) in
                    if l >= 0xDC00 andalso l < 0xE000 then
                      str (i + 12) (utf8 (0x10000 + (u - 0xD800) * 0x400 + (l - 0xDC00)) :: acc)
                    else str (i + 6) (utf8 u :: acc)
                  end
                else str (i + 6) (utf8 u :: acc)
              end
          | _ => fail i "Invalid \\escape")
      | SOME c =>
          if Char.ord c < 0x20 then fail i "Invalid control character at"
          else str (i + 1) (String.str c :: acc));
    fun number i =
      let
        fun digits j = (case at j of SOME c => if Char.isDigit c then digits (j + 1) else j | NONE => j);
        val j0 = if at i = SOME #"-" then i + 1 else i;
        val j1 =
          (case at j0 of
            SOME #"0" => j0 + 1
          | SOME c => if Char.isDigit c then digits j0 else fail i "Expecting value"
          | NONE => fail i "Expecting value");
        val (frac, j2) =
          if at j1 = SOME #"." andalso (case at (j1 + 1) of SOME c => Char.isDigit c | NONE => false)
          then (true, digits (j1 + 1)) else (false, j1);
        val (exp, j3) =
          (case at j2 of
            SOME c =>
              if c = #"e" orelse c = #"E" then
                let val k = if at (j2 + 1) = SOME #"+" orelse at (j2 + 1) = SOME #"-" then j2 + 2 else j2 + 1 in
                  if (case at k of SOME d => Char.isDigit d | NONE => false) then (true, digits k)
                  else (false, j2)
                end
              else (false, j2)
          | NONE => (false, j2));
        val s = String.substring (text, i, j3 - i);
      in
        if frac orelse exp then
          (case Real.fromString s of
            SOME r => (Float r, j3)
          | NONE => fail i "Expecting value")
        else
          (case IntInf.fromString (String.map (fn #"-" => #"~" | c => c) s) of
            SOME v => (Int v, j3)
          | NONE => fail i "Expecting value")
      end;
    fun value i =
      let val i = ws i in
        (case at i of
          SOME #"{" => obj (ws (i + 1)) []
        | SOME #"[" => arr (ws (i + 1)) []
        | SOME #"\"" => let val (s, j) = str (i + 1) [] in (Str s, j) end
        | SOME #"t" => (Bool true, expect i "true")
        | SOME #"f" => (Bool false, expect i "false")
        | SOME #"n" => (Null, expect i "null")
        | SOME #"N" => (Float (0.0 / 0.0), expect i "NaN")
        | SOME #"I" => (Float Real.posInf, expect i "Infinity")
        | SOME #"-" =>
            if String.isPrefix "-Infinity" (String.extract (text, i, NONE))
            then (Float Real.negInf, i + 9) else number i
        | SOME c => if Char.isDigit c then number i else fail i "Expecting value"
        | NONE => fail i "Expecting value")
      end
    and arr i acc =
      if at i = SOME #"]" andalso null acc then (List [], i + 1)
      else
        let
          val (v, j) = value i;
          val j = ws j;
        in
          (case at j of
            SOME #"," => arr (ws (j + 1)) (v :: acc)
          | SOME #"]" => (List (rev (v :: acc)), j + 1)
          | _ => fail j "Expecting ',' delimiter")
        end
    and obj i acc =
      if at i = SOME #"}" andalso null acc then (Dict [], i + 1)
      else if at i <> SOME #"\"" then
        fail i "Expecting property name enclosed in double quotes"
      else
        let
          val (k, j) = str (i + 1) [];
          val j = ws j;
          val j = if at j = SOME #":" then j + 1 else fail j "Expecting ':' delimiter";
          val (v, j) = value j;
          val j = ws j;
          (* a key given twice keeps its place and takes the later value *)
          val acc' =
            if exists (fn (k', _) => k' = k) acc
            then map (fn (k', v') => if k' = k then (k', v) else (k', v')) acc
            else (k, v) :: acc;
        in
          (case at j of
            SOME #"," => obj (ws (j + 1)) acc'
          | SOME #"}" => (Dict (rev acc'), j + 1)
          | _ => fail j "Expecting ',' delimiter")
        end;
    val (v, i) = value 0;
    val i = ws i;
  in
    if i < n then fail i "Extra data" else v
  end;


(* encoding *)

fun hex4 n = StringCvt.padLeft #"0" 4 (String.map Char.toLower (Int.fmt StringCvt.HEX n));

fun quote s =
  let
    fun esc #"\"" = "\\\""
      | esc #"\\" = "\\\\"
      | esc #"\n" = "\\n"
      | esc #"\r" = "\\r"
      | esc #"\t" = "\\t"
      | esc #"\b" = "\\b"
      | esc #"\f" = "\\f"
      | esc c = if Char.ord c < 0x20 then "\\u" ^ hex4 (Char.ord c) else String.str c;
  in "\"" ^ String.translate esc s ^ "\"" end;

(* Python's repr of a finite float: the fewest significant digits that read
   back as it, written positionally when its exponent is from -4 to 15,
   else as d.ddde+XX. *)
fun float_repr r =
  if Real.== (r, 0.0) then (if Real.signBit r then "-0.0" else "0.0")
  else
    let
      fun sci p = Real.fmt (StringCvt.SCI (SOME p)) (Real.abs r);
      fun shortest p = if p >= 16 orelse (case Real.fromString (sci p) of SOME x => Real.== (x, Real.abs r) | NONE => false) then sci p else shortest (p + 1);
      val s = shortest 0;
      val (mant, e) = (case String.fields (fn c => c = #"E") s of [m, e] => (m, e) | _ => (s, "0"));
      val e = the (Int.fromString e);
      val digits = String.translate (fn #"." => "" | c => String.str c) mant;
      val digits = (case String.explode digits of
          [] => "0"
        | ds => String.implode (rev (case rev ds of xs => let fun trim (#"0" :: (ys as _ :: _)) = trim ys | trim ys = ys in trim xs end)));
      val n = size digits;
      val sign = if r < 0.0 then "-" else "";
      val body =
        if e >= ~4 andalso e < 16 then
          if e >= n - 1 then digits ^ StringCvt.padLeft #"0" (e - n + 1) "" ^ ".0"
          else if e >= 0 then String.substring (digits, 0, e + 1) ^ "." ^ String.extract (digits, e + 1, NONE)
          else "0." ^ StringCvt.padLeft #"0" (~ e - 1) "" ^ digits
        else
          (if n = 1 then digits else String.substring (digits, 0, 1) ^ "." ^ String.extract (digits, 1, NONE)) ^
          "e" ^ (if e < 0 then "-" else "+") ^ StringCvt.padLeft #"0" 2 (Int.toString (abs e));
    in sign ^ body end;

fun int_string i = if i < 0 then "-" ^ IntInf.toString (~ i) else IntInf.toString i;

fun dumps Null = "null"
  | dumps (Bool true) = "true"
  | dumps (Bool false) = "false"
  | dumps (Int i) = int_string i
  | dumps (Float r) =
      if Real.isNan r then "NaN"
      else if Real.isFinite r then float_repr r
      else if r > 0.0 then "Infinity" else "-Infinity"
  | dumps (Str s) = quote s
  | dumps (List vs) = "[" ^ space_implode ", " (map dumps vs) ^ "]"
  | dumps (Dict kvs) = "{" ^ space_implode ", " (map (fn (k, v) => quote k ^ ": " ^ dumps v) kvs) ^ "}";

end;
