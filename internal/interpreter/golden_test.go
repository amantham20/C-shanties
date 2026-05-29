package interpreter

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amantham20/c-shanties/internal/lexer"
	"github.com/amantham20/c-shanties/internal/parser"
)

// TestExamplesGolden runs every examples/*.shanty file end-to-end and asserts
// it parses, runs without error, and produces non-empty output. Acts as a
// safety net so future changes can't silently break the documented programs.
func TestExamplesGolden(t *testing.T) {
	// Locate the examples dir relative to the repo root.
	dir, err := findExamplesDir()
	if err != nil {
		t.Skipf("examples dir not found: %v", err)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*.shanty"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatalf("no examples found in %s", dir)
	}
	for _, path := range matches {
		path := path
		t.Run(filepath.Base(path), func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			l := lexer.New(string(src))
			toks := l.Tokenize()
			if errs := l.Errors(); len(errs) > 0 {
				t.Fatalf("lex: %v", errs)
			}
			p := parser.New(toks)
			prog := p.Parse()
			if errs := p.Errors(); len(errs) > 0 {
				t.Fatalf("parse: %v", errs)
			}
			var out bytes.Buffer
			i := New(&out, strings.NewReader(""))
			if err := i.Run(prog); err != nil {
				t.Fatalf("run: %v\nout=%q", err, out.String())
			}
			if out.Len() == 0 {
				t.Fatalf("%s produced no output", path)
			}
		})
	}
}

// findExamplesDir walks upward from the package dir looking for "examples".
// This avoids hard-coding a path that depends on `go test` cwd.
func findExamplesDir() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	d := wd
	for i := 0; i < 6; i++ {
		candidate := filepath.Join(d, "examples")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	return "", os.ErrNotExist
}
