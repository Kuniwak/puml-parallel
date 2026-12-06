package scriptload

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// repoTsc is the tsc of the work tree, which npm ci installs.
func repoTsc(t *testing.T) []string {
	t.Helper()
	tsc, err := filepath.Abs("../../../../node_modules/.bin/tsc")
	if err != nil {
		t.Fatal(err)
	}
	return []string{tsc}
}

const tsconfig = `{"compilerOptions": {"strict": true, "target": "es2024", "lib": ["es2024"], "module": "preserve", "moduleDetection": "legacy", "noEmitOnError": true}, "include": ["*.ts"]}`

func TestTscCompilesTheSourcesToScripts(t *testing.T) {
	sources := fstest.MapFS{
		"tsconfig.json": {Data: []byte(tsconfig)},
		"a.ts":          {Data: []byte("const x: number = 1;\n")},
	}

	scripts, err := Tsc{Cmd: repoTsc(t), Sources: sources}.Source()()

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
	sources := fstest.MapFS{
		"tsconfig.json": {Data: []byte(tsconfig)},
		"a.ts":          {Data: []byte("const x: number = \"one\";\n")},
	}

	_, err := Tsc{Cmd: repoTsc(t), Sources: sources}.Source()()

	if err == nil || !strings.Contains(err.Error(), "-tsc-cmd") || !strings.Contains(err.Error(), "a.ts") {
		t.Errorf("want the failure of tsc, naming -tsc-cmd and a.ts, got %v", err)
	}
}

func TestTscKeepsWhatItCompiledUnderItsCacheDir(t *testing.T) {
	sources := fstest.MapFS{
		"tsconfig.json": {Data: []byte(tsconfig)},
		"a.ts":          {Data: []byte("const x: number = 1;\n")},
	}
	cache := t.TempDir()
	if _, err := (Tsc{Cmd: repoTsc(t), Sources: sources, CacheDir: cache}).Source()(); err != nil {
		t.Fatal(err)
	}

	scripts, err := Tsc{Cmd: []string{"false"}, Sources: sources, CacheDir: cache}.Source()()

	if err != nil {
		t.Fatalf("want the scripts compiled before, got %v", err)
	}
	if got, err := fs.ReadFile(scripts, "a.js"); err != nil || !strings.Contains(string(got), "const x = 1;") {
		t.Errorf("want the script of a.ts, got %q, %v", got, err)
	}
}

func TestTscCompilesSourcesItHasNotCompiledBefore(t *testing.T) {
	cache := t.TempDir()
	first := fstest.MapFS{"tsconfig.json": {Data: []byte(tsconfig)}, "a.ts": {Data: []byte("const x: number = 1;\n")}}
	if _, err := (Tsc{Cmd: repoTsc(t), Sources: first, CacheDir: cache}).Source()(); err != nil {
		t.Fatal(err)
	}
	second := fstest.MapFS{"tsconfig.json": {Data: []byte(tsconfig)}, "a.ts": {Data: []byte("const x: number = 2;\n")}}

	scripts, err := Tsc{Cmd: repoTsc(t), Sources: second, CacheDir: cache}.Source()()

	if err != nil {
		t.Fatal(err)
	}
	if got, _ := fs.ReadFile(scripts, "a.js"); !strings.Contains(string(got), "const x = 2;") {
		t.Errorf("want the script of the sources given, got %q", got)
	}
}
