import LeanGlue.Py

/-! The tagged encoding of values (csdfbmc.protocol.from_wire and to_wire). -/

namespace LeanGlue.Wire

open PyVal

/-- A key telling values apart by kind and content (csdfbmc.values.kind_key). -/
partial def kindKey : PyVal → String
  | .tuple xs => "tuple(" ++ ",".intercalate (xs.toList.map kindKey) ++ ")"
  | .fset xs => "set(" ++ ",".intercalate ((xs.toList.map kindKey).toArray.qsort (· < ·)).toList ++ ")"
  | .fmap kvs => mapKey kvs
  | .inst kvs _ => mapKey kvs
  | .float b => "float:" ++ Double.repr (Double.unsignedZero b)
  | v => v.typeName ++ ":" ++ v.repr
where
  mapKey (kvs : Array (PyVal × PyVal)) : String :=
    "map(" ++ ",".intercalate ((kvs.toList.map fun (k, v) => kindKey k ++ "=" ++ kindKey v).toArray.qsort (· < ·)).toList ++ ")"

/-- The entries of a FrozenMap of pairs: a key written again, by kind,
keeps its place and takes the key and the value written last. -/
def mapOf (pairs : Array (PyVal × PyVal)) : Array (PyVal × PyVal) := Id.run do
  let mut out : Array (PyVal × PyVal) := #[]
  let mut keys : Array String := #[]
  for (k, v) in pairs do
    let key := kindKey k
    match keys.idxOf? key with
    | some i => out := out.set! i (k, v)
    | none => out := out.push (k, v); keys := keys.push key
  return out

private def pairs? (xs : Array PyVal) : Option (Array (PyVal × PyVal)) :=
  xs.mapM fun | .list #[k, v] => some (k, v) | _ => none

private def strings? : PyVal → Option (Array String)
  | .list xs => xs.mapM fun | .str s => some s | _ => none
  | _ => none

/-- The value wire encodes. -/
partial def fromWire (wire : PyVal) : Py PyVal := do
  let refuse : Py PyVal := throw (valueError s!"{wire.repr} is not a value in the tagged encoding: a scalar, or one of ['tuple', 'set', 'map', 'instance'] as the only key")
  match wire with
  | .null | .bool _ | .int _ | .str _ => return wire
  | .float b => if Double.isFinite b then return .float (Double.unsignedZero b) else refuse
  | .dict #[("instance", r)] =>
    match r with
    | .dict rkvs =>
      if rkvs.size == 3 && r.has "fields" && r.has "at" && r.has "views" then
        match r.get? "fields", strings? ((r.get? "at").getD .null), strings? ((r.get? "views").getD .null) with
        | some (.list fs), some views, some _ =>
          match pairs? fs with
          | some ps =>
            let ps ← ps.mapM fun (k, v) => return (← fromWire k, ← fromWire v)
            let names := (views.foldl (fun acc a => if acc.contains a then acc else acc.push a) #[]).qsort (· < ·)
            return .inst (mapOf ps) names
          | none => refuse
        | _, _, _ => refuse
      else refuse
    | _ => refuse
  | .dict #[(tag, .list xs)] =>
    if tag == "tuple" then return .tuple (← xs.mapM fromWire)
    else if tag == "set" then
      let vs ← xs.mapM fromWire
      let mut out : Array PyVal := #[]
      let mut keys : Array String := #[]
      for v in vs do
        let key := kindKey v
        match keys.idxOf? key with
        | some i => out := out.set! i v
        | none => out := out.push v; keys := keys.push key
      return .fset out
    else if tag == "map" then
      match pairs? xs with
      | some ps =>
        let ps ← ps.mapM fun (k, v) => return (← fromWire k, ← fromWire v)
        return .fmap (mapOf ps)
      | none => refuse
    else refuse
  | _ => refuse

/-- The tagged encoding of v, a value a lifted form holds. -/
partial def toWire (v : PyVal) : Py PyVal := do
  match v with
  | .null | .bool _ | .int _ | .str _ => return v
  | .float b =>
    if Double.isFinite b then return .float (Double.unsignedZero b)
    else throw (typeError s!"{v.repr} is not a value the protocol carries: a float is finite")
  | .inst kvs views =>
    let fs ← kvs.mapM fun (k, x) => return PyVal.list #[← toWire k, ← toWire x]
    return obj [("instance", obj [("fields", .list fs), ("at", .list (views.map .str)), ("views", .list #[])])]
  | .fmap kvs =>
    let ps ← kvs.mapM fun (k, x) => return PyVal.list #[← toWire k, ← toWire x]
    return obj [("map", .list ps)]
  | .dict kvs =>
    let ps ← kvs.mapM fun (k, x) => return PyVal.list #[.str k, ← toWire x]
    return obj [("map", .list ps)]
  | .tuple xs => return obj [("tuple", .list (← xs.mapM toWire))]
  | _ => throw (typeError s!"{v.repr} is not a value the protocol carries: integers, finite floats, strings, booleans, null, tuples, sets and maps")

/-- form with each literal, an object of the one key value, mapped by value
(csdfbmc.protocol.form_values). -/
partial def formValues (value : PyVal → Py PyVal) (form : PyVal) : Py PyVal := do
  match form with
  | .dict #[("value", v)] => return obj [("value", ← value v)]
  | .dict kvs => return .dict (← kvs.mapM fun (k, v) => return (k, ← formValues value v))
  | .list xs => return .list (← xs.mapM (formValues value))
  | v => return v

end LeanGlue.Wire
