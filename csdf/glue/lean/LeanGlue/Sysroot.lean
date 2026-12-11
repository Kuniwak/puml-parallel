import Lean

/-! The toolchain the glue is built with, whose Init it parses atoms under. -/

namespace LeanGlue

open Lean Elab Term in
/-- The directory of the toolchain compiling this file. -/
elab "build_sysroot%" : term => do
  let bin ← IO.appDir
  return mkStrLit ((bin.parent.getD bin).toString)

/-- The toolchain whose Init atoms are parsed under: $LEAN_SYSROOT, else the
one the glue was built with, since the .olean files it reads must be of
the Lean the glue is. -/
def sysroot : IO System.FilePath := do
  if let some root ← IO.getEnv "LEAN_SYSROOT" then return root
  return build_sysroot%

end LeanGlue
