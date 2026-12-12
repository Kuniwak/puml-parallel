(* The Isabelle glue's main loop: it answers the requests read from the
   connection to 127.0.0.1:$CSDF_GLUE_PORT, one JSON line each, on the same
   connection (docs/GLUE_PROTOCOL.md, Proof definitions). The launcher
   (isabelle.Run) listens there and copies its standard streams to and
   from it, as isabelle ML_process does not give the ML process its
   standard input. $CSDF_GLUE_HOME is the directory of the construct
   table and, under library, of the base library of the model emit
   answers with; $CSDF_GLUE_DEFS, when set, is the path of DEFS, a theory
   of its own the glue answers defs with under its file name. *)

structure Isabelle_Glue =
struct


fun stop status = (TextIO.flushOut TextIO.stdErr; Posix.Process.exit (Word8.fromInt status));

fun fail status msg = (TextIO.output (TextIO.stdErr, "csdfglue-isabelle: " ^ msg ^ "\n"); stop status);

(* A variable the launcher sets: one missing is the launcher's fault, and
   the glue stops with exit 2 naming it. *)
fun required name =
  (case OS.Process.getEnv name of
    SOME v => v
  | NONE => fail 2 ("$" ^ name ^ " is not set: run the glue by isabelle.Run"));

fun required_port name =
  let val v = required name in
    (case Int.fromString v of
      SOME n => if n > 0 andalso n < 65536 andalso Int.toString n = v then n
                else fail 2 ("$" ^ name ^ " is no port: " ^ v)
    | NONE => fail 2 ("$" ^ name ^ " is no port: " ^ v))
  end;

fun read_file path =
  let val f = TextIO.openIn path in
    TextIO.inputAll f before TextIO.closeIn f
  end;

fun strerror (OS.SysErr (msg, _)) = msg
  | strerror (IO.Io {cause, ...}) = strerror cause
  | strerror e = General.exnMessage e;

(* The theory a DEFS at path is a file of, by its base name: NAME.thy, NAME
   a name of a theory and not the base theory's, as csdfglue-isabelle-noprover
   reads it; any other is refused with exit 2. *)
fun theory_file path =
  let
    val file = OS.Path.file path;
    val theory = if String.isSuffix ".thy" file then String.substring (file, 0, size file - 4) else "";
    fun name_char c = Char.isAlphaNum c orelse c = #"_" orelse c = #"'";
    val named = size theory > 0 andalso Char.isAlpha (String.sub (theory, 0))
      andalso CharVector.all (fn c => Char.ord c < 128 andalso name_char c) theory;
  in
    if not named then
      fail 2 ("the DEFS " ^ path ^ " is not named after a theory of isabelle: a DEFS is a file NAME.thy, NAME the name of its theory")
    else if theory = "Csdf_Value" then
      fail 2 ("the DEFS " ^ path ^ " is named after the base theory Csdf_Value; rename it")
    else file
  end;

(* A connection: its socket and what has been received of it past the
   last line taken. *)
type connection = {sock: Socket.active INetSock.stream_sock, pending: string Unsynchronized.ref};

fun connect port : connection =
  let
    val sock = INetSock.TCP.socket ();
    val _ = Socket.connect (sock, INetSock.toAddr (the (NetHostDB.fromString "127.0.0.1"), port));
  in {sock = sock, pending = Unsynchronized.ref ""} end;

fun send ({sock, ...}: connection) text =
  let
    val bytes = Byte.stringToBytes text;
    fun from i =
      if i < Word8Vector.length bytes
      then from (i + Socket.sendVec (sock, Word8VectorSlice.slice (bytes, i, NONE)))
      else ();
  in from 0 end;

(* The next line received, its newline included; the rest of the stream
   when it ends without one, NONE when nothing is left. *)
fun receive_line ({sock, pending}: connection) =
  (case CharVector.findi (fn (_, c) => c = #"\n") (! pending) of
    SOME (i, _) =>
      let val line = String.substring (! pending, 0, i + 1) in
        pending := String.extract (! pending, i + 1, NONE); SOME line
      end
  | NONE =>
      let val got = Byte.bytesToString (Socket.recvVec (sock, 65536)) in
        if got = "" then
          if ! pending = "" then NONE else SOME (! pending) before pending := ""
        else (pending := ! pending ^ got; receive_line {sock = sock, pending = pending})
      end);

fun main () =
  let
    (* The connection is made first, so that the launcher is never left
       waiting for it, whatever happens after. *)
    val connection = connect (required_port "CSDF_GLUE_PORT");
    val home = required "CSDF_GLUE_HOME";
    val files =
      (case OS.Process.getEnv "CSDF_GLUE_DEFS" of
        NONE => []
      | SOME defs =>
          [(theory_file defs,
            read_file defs handle e as IO.Io _ => fail 2 ("cannot read the DEFS " ^ defs ^ ": " ^ strerror e))]);
    fun loop s =
      (case receive_line connection of
        NONE => ()
      | SOME line =>
          if CharVector.all Char.isSpace line then loop s
          else
            let val (s', out) = Csdf_Protocol.answer s line in
              send connection (out ^ "\n");
              loop s'
            end);
    val constructs =
      Csdf_Markers.read_constructs (Csdf_Json.loads (read_file (OS.Path.concat (home, "constructs.json"))));
    val library_dir = OS.Path.concat (home, "library");
    val library =
      let
        val dir = OS.FileSys.openDir library_dir;
        fun names () = (case OS.FileSys.readDir dir of NONE => [] | SOME n => n :: names ());
      in map (fn n => (n, read_file (OS.Path.concat (library_dir, n)))) (names ()) before OS.FileSys.closeDir dir end;
  in
    loop (Csdf_Protocol.session constructs files library);
    Socket.close (#sock connection);
    stop 0
  end;

end;
