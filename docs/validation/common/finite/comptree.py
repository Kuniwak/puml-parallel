"""The composition tree (COMPOSITION_TREE_ja.md) evaluated on the internal representation: REFER gives a diagram's
model, HIDE applies hide, RENAME applies rename and GENERALISED_PARALLEL applies parallel_all to the names the tree lists,
each as its command does (with_field_types)."""
import ir


def evaluate(tree, refer):
    """The value of the tree; refer gives the model of a path."""
    if tree["op"] == "REFER":
        return ir.ok(refer(tree["path"])) if tree["path"] else ir.err("an empty path")
    if tree["op"] == "HIDE":
        p = evaluate(tree["proc"], refer)
        return ir.with_field_types(lambda ms: ir.hide(tree["events"], *ms), [p[1]]) if p.tag == "Ok" else p
    if tree["op"] == "RENAME":
        p = evaluate(tree["proc"], refer)
        return ir.with_field_types(lambda ms: ir.rename([(r["from"], r["to"]) for r in tree["map"]], *ms), [p[1]]) if p.tag == "Ok" else p
    ps = [evaluate(p, refer) for p in tree["procs"]]
    bad = [p for p in ps if p.tag != "Ok"]
    return bad[0] if bad else ir.with_field_types(lambda ms: ir.parallel_all(tree["sync"], ms[0], ms[1:]), [p[1] for p in ps])
