(* The Isabelle glue's main loop: it answers the requests read from the
   connection to 127.0.0.1:$CSDF_GLUE_PORT, one JSON line each, on the same
   connection (docs/GLUE_COMMANDS.md, Proof definitions). The launcher
   (isabelleglue.Run) listens there and copies its standard streams to and
   from it, as isabelle ML_process does not give the ML process its
   standard input; $CSDF_GLUE_ARGS_COUNT is the number of its arguments and
   $CSDF_GLUE_DEFS the first. *)

structure Isabelle_Glue =
struct

fun env name = the_default "" (OS.Process.getEnv name);


fun stop status = (TextIO.flushOut TextIO.stdErr; Posix.Process.exit (Word8.fromInt status));

fun read_file path =
  let val f = TextIO.openIn path in
    TextIO.inputAll f before TextIO.closeIn f
  end;

fun strerror (OS.SysErr (msg, _)) = msg
  | strerror (IO.Io {cause, ...}) = strerror cause
  | strerror e = General.exnMessage e;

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
    val connection = connect (the_default 0 (Int.fromString (env "CSDF_GLUE_PORT")));
    val count = the_default 0 (Int.fromString (env "CSDF_GLUE_ARGS_COUNT"));
    val _ = if count > 1 then (TextIO.output (TextIO.stdErr, "usage: isabelleglue [DEFS]\n"); stop 1) else ();
    val defs = env "CSDF_GLUE_DEFS";
    val prelude =
      if count = 0 then ""
      else read_file defs handle e as IO.Io _ =>
        (TextIO.output (TextIO.stdErr, "csdfglue-isabelle: cannot read the DEFS " ^ defs ^ ": " ^ strerror e ^ "\n");
         stop 2);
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
      Csdf_Markers.read_constructs (Csdf_Json.loads (read_file (OS.Path.concat (env "CSDF_GLUE_HOME", "constructs.json"))));
  in
    loop (Csdf_Protocol.session constructs prelude);
    Socket.close (#sock connection);
    stop 0
  end;

end;
