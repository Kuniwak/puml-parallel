(* isabelleglue [DEFS]: answers the requests read from $CSDF_GLUE_IN, one
   JSON line each, on $CSDF_GLUE_OUT (docs/GLUE_COMMANDS.md, Proof
   definitions); bin/isabelleglue gives it its standard streams through
   them, and its arguments by $CSDF_GLUE_ARGS_COUNT and $CSDF_GLUE_DEFS. *)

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

fun main () =
  let
    (* Both pipes are opened first, so that the script copying to and from
       them is never left waiting, whatever happens after. *)
    val input = TextIO.openIn (env "CSDF_GLUE_IN");
    val output = TextIO.openOut (env "CSDF_GLUE_OUT");
    val count = the_default 0 (Int.fromString (env "CSDF_GLUE_ARGS_COUNT"));
    val _ = if count > 1 then (TextIO.output (TextIO.stdErr, "usage: isabelleglue [DEFS]\n"); stop 1) else ();
    val defs = env "CSDF_GLUE_DEFS";
    val prelude =
      if count = 0 then ""
      else read_file defs handle e as IO.Io _ =>
        (TextIO.output (TextIO.stdErr, "csdfglue-isabelle: cannot read the DEFS " ^ defs ^ ": " ^ strerror e ^ "\n");
         stop 2);
    fun loop s =
      (case TextIO.inputLine input of
        NONE => ()
      | SOME line =>
          if CharVector.all Char.isSpace line then loop s
          else
            let val (s', out) = Csdf_Protocol.answer s line in
              TextIO.output (output, out ^ "\n");
              TextIO.flushOut output;
              loop s'
            end);
  in
    loop (Csdf_Protocol.session prelude);
    TextIO.closeOut output;
    stop 0
  end;

end;
