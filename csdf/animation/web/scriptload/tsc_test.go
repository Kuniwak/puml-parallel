package scriptload

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Kuniwak/puml-parallel/v14/internal/tsctest"
)

const tsconfig = `{"compilerOptions": {"strict": true, "target": "es2024", "lib": ["es2024"], "module": "preserve", "moduleDetection": "legacy", "noEmitOnError": true}, "include": ["*.ts"]}`

func TestTscCompilesTheSourcesToScripts(t *testing.T) {
	// Setup
	sources := fstest.MapFS{
		"tsconfig.json": {Data: []byte(tsconfig)},
		"a.ts":          {Data: []byte("const x: number = 1;\n")},
	}

	// Execute
	scripts, err := Tsc{Cmd: tsctest.Cmd(t), Sources: []fs.FS{sources}}.Source()()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	got, err := fs.ReadFile(scripts, "a.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "const x = 1;") {
		t.Errorf("want the script of a.ts, got %q", got)
	}
}

func TestTscRefusesSourcesThatDoNotTypeCheck(t *testing.T) {
	// Setup
	sources := fstest.MapFS{
		"tsconfig.json": {Data: []byte(tsconfig)},
		"a.ts":          {Data: []byte("const x: number = \"one\";\n")},
	}

	// Execute
	_, err := Tsc{Cmd: tsctest.Cmd(t), Sources: []fs.FS{sources}}.Source()()

	// Assert
	if err == nil || !strings.Contains(err.Error(), "a.ts") {
		t.Errorf("want the failure of tsc, naming a.ts, got %v", err)
	}
}

func TestTscRefusesSourcesThatShareAPath(t *testing.T) {
	// Setup
	first := fstest.MapFS{"tsconfig.json": {Data: []byte(tsconfig)}, "a.ts": {Data: []byte("const x = 1;\n")}}
	second := fstest.MapFS{"a.ts": {Data: []byte("const y = 2;\n")}}

	// Execute
	_, err := Tsc{Cmd: tsctest.Cmd(t), Sources: []fs.FS{first, second}}.Source()()

	// Assert
	if err == nil || !strings.Contains(err.Error(), "two of the sources hold a.ts") {
		t.Errorf("want a refusal of the sources, naming a.ts, got %v", err)
	}
}

func TestTscKeyTellsApartTheTscsCompilingTheSameSources(t *testing.T) {
	// Setup: two tscs saying different versions, as echo says its words.
	sources := []fs.FS{fstest.MapFS{"a.ts": {Data: []byte("const x = 1;\n")}}}
	tests := map[string][2][]string{
		"another version": {{"echo", "Version 7.0.2"}, {"echo", "Version 7.0.3"}},
		"another command": {{"echo", "Version 7.0.2"}, {"echo", "Version 7.0.2", "--pretty"}},
	}
	for name, cmds := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			a, errA := Tsc{Cmd: cmds[0], Sources: sources}.Key()
			b, errB := Tsc{Cmd: cmds[1], Sources: sources}.Key()

			// Assert
			if errA != nil || errB != nil {
				t.Fatal(errA, errB)
			}
			if a == b {
				t.Errorf("the keys of %q and %q are both %s", cmds[0], cmds[1], a)
			}
		})
	}
}

func TestTscWithNoSuchCommandIsErrNoTsc(t *testing.T) {
	// Setup
	tsc := Tsc{Cmd: []string{filepath.Join(t.TempDir(), "tsc")}, Sources: []fs.FS{fstest.MapFS{}}}

	// Execute
	_, keyErr := tsc.Key()
	_, compileErr := tsc.Source()()

	// Assert
	for name, err := range map[string]error{"Key": keyErr, "Source": compileErr} {
		if !errors.Is(err, ErrNoTsc) {
			t.Errorf("%s: want ErrNoTsc, got %v", name, err)
		}
	}
}

func TestTscThatFailsIsATscErrorNamingItsCommand(t *testing.T) {
	// Setup
	cmd := tsctest.Cmd(t)
	sources := fstest.MapFS{
		"tsconfig.json": {Data: []byte(tsconfig)},
		"a.ts":          {Data: []byte("const x: number = \"one\";\n")},
	}

	// Execute
	_, err := Tsc{Cmd: cmd, Sources: []fs.FS{sources}}.Source()()

	// Assert
	var tscErr *TscError
	if !errors.As(err, &tscErr) || tscErr.Cmd[0] != cmd[0] {
		t.Errorf("want a TscError of %s, got %v", cmd[0], err)
	}
}
