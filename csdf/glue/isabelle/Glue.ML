(* The Isabelle glue, loaded by isabelle.Run into isabelle ML_process
   on the heap of HOL: its parts, in order. *)
List.app (fn file => use (OS.Path.concat (the (OS.Process.getEnv "CSDF_GLUE_HOME"), file)))
  ["Json.ML", "Markers.ML", "Emit.ML", "Protocol.ML", "Main.ML"];
Isabelle_Glue.main ();
