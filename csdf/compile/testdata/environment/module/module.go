// Package module is the checks module of printer_retry_go.puml with the
// guard of 補充 given by ENVIRONMENT, which diagram.json writes as no Go.
package module

import (
	. "csdfgo/defs"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Module gives the tables of the checks module.
func Module() checks.Module {
	return checks.Module{
		Types: map[string]checks.Domain{
			"JobSize":    checks.Listed(Int(1), Int(2), Int(3)),
			"RefillSize": checks.Listed(Int(1), Int(2)),
		},
		Environment: map[string]checks.Given{
			"Lt($_0, REFILLS))": checks.Decide(func(args ...*value.Value) bool { return Lt(args[0], REFILLS) }),
		},
		Ghosts: []checks.Ghost{
			{Name: "総補充", Initial: Int(0), Updates: map[string]checks.Update{
				"補充": {Reads: []string{"総補充", "補充数"}, Fn: func(b protocol.Binding) *value.Value { return Add(b["総補充"], b["補充数"]) }},
			}},
			{Name: "総印刷", Initial: Int(0), Updates: map[string]checks.Update{
				"完了": {Reads: []string{"総印刷", "印刷枚数"}, Fn: func(b protocol.Binding) *value.Value { return Add(b["総印刷"], b["印刷枚数"]) }},
			}},
			{Name: "総損紙", Initial: Int(0), Updates: map[string]checks.Update{
				"完了": {Reads: []string{"総損紙", "再試行回数"}, Fn: func(b protocol.Binding) *value.Value { return Add(b["総損紙"], Waste(b["再試行回数"])) }},
			}},
			{Name: "回収済み損紙", Initial: Int(0), Updates: map[string]checks.Update{
				"損紙回収": {Reads: []string{"回収済み損紙", "未回収損紙"}, Fn: func(b protocol.Binding) *value.Value { return Add(b["回収済み損紙"], b["未回収損紙"]) }},
			}},
		},
		Invariants: []checks.Invariant{
			{
				// A job takes its sheets plus the jammed ones, a refill adds its sheets as is.
				Name:  "用紙 = 初期用紙 + 総補充 − 総印刷 − 総損紙 + 回収済み損紙",
				Reads: []string{"用紙", "総補充", "総印刷", "総損紙", "回収済み損紙"},
				Holds: func(b protocol.Binding) bool {
					return Eq(b["用紙"], Add(Sub(Sub(Add(INITIAL, b["総補充"]), b["総印刷"]), b["総損紙"]), b["回収済み損紙"]))
				},
			},
			{
				// Once every jam is cleared and re-fed, the tray is refills minus printed sheets.
				Name:  "損紙を回収し終えたら 用紙 = 初期用紙 + 総補充 − 総印刷",
				Reads: []string{"用紙", "未回収損紙", "総補充", "総印刷"},
				Holds: func(b protocol.Binding) bool {
					return Ne(b["未回収損紙"], Int(0)) || Eq(b["用紙"], Sub(Add(INITIAL, b["総補充"]), b["総印刷"]))
				},
			},
			{
				// The job in progress is within the limit.
				Name:  "印刷中の印刷枚数 ≤ 印刷上限",
				Reads: []string{"印刷枚数"},
				Holds: func(b protocol.Binding) bool { return Le(b["印刷枚数"], LIMIT) },
			},
		},
	}
}
