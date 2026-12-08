package compexpr

import "slices"

// EveryEvent is the REFERs of expr that take part in every event on the
// channel c that expr does, and whether it does any, uses saying whether
// the diagram a REFER names has c: every side of a parallel synchronised
// on c, even one that never offers it, which then blocks it; the side of
// a parallel not synchronised on c that alone uses it, and none when more
// than one do, each then taking part in some events only; and none under a
// hiding of c, whose events on it are its own.
func EveryEvent(expr Expr, c string, uses func(*ReferExpr) bool) ([]*ReferExpr, bool) {
	switch e := expr.(type) {
	case *ReferExpr:
		return []*ReferExpr{e}, uses(e)
	case *HideExpr:
		if slices.Contains(e.Channels, c) {
			return nil, false
		}
		return EveryEvent(e.Proc, c, uses)
	case *InterfaceParallelExpr:
		var every []*ReferExpr
		users := 0
		synced := slices.Contains(e.Sync, c)
		for _, p := range e.Procs {
			sub, used := EveryEvent(p, c, uses)
			if synced || used {
				every = append(every, sub...)
			}
			if used {
				users++
			}
		}
		if !synced && users > 1 {
			return nil, true
		}
		return every, users > 0
	}
	return nil, false
}
