package csdftutorialcmd

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/Kuniwak/puml-parallel/v9/cli"
	"github.com/Kuniwak/puml-parallel/v9/tools/csdfreplweb/csdfreplwebcmd"
	"github.com/Kuniwak/puml-parallel/v9/tools/replweb"
	"github.com/Kuniwak/puml-parallel/v9/tools/replweb/engineload"
	"github.com/Kuniwak/puml-parallel/v9/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return newMainFunc(csdfreplwebcmd.RunPlantUML, func(opts *Options) engineload.Source { return csdfreplwebcmd.EngineOf(opts.Engine) })
}

func newMainFunc(render csdfreplwebcmd.RenderSVG, chooseEngine func(*Options) engineload.Source) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		s, err := ReadScenario(opts.Scenario)
		if err != nil {
			return fmt.Errorf("csdftutorialcmd: %w", err)
		}
		pages := map[string]replweb.Page{}
		for _, name := range slices.Sorted(maps.Keys(s.Diagrams)) {
			file := s.Diagrams[name]
			page, d, err := replweb.ReadPage(file)
			if err != nil {
				return fmt.Errorf("csdftutorialcmd: diagram %s: %w", name, err)
			}
			svg, err := render(opts.PumlExec, filepath.Dir(file), page.Diagram)
			if err != nil {
				return fmt.Errorf("csdftutorialcmd: diagram %s: %w", name, err)
			}
			if pages[name], err = page.Drawn(svg, d); err != nil {
				return fmt.Errorf("csdftutorialcmd: diagram %s: %w", name, err)
			}
		}
		engine, err := csdfreplwebcmd.LoadEngine(chooseEngine(opts))
		if err != nil {
			return err
		}
		kit, err := replweb.KitOf(engine)
		if err != nil {
			return fmt.Errorf("csdftutorialcmd: %w", err)
		}
		return WriteTutorial(inout.Stdout, s, pages, kit)
	}
}
