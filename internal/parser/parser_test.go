package parser

import (
	"strings"
	"testing"

	"github.com/amantham20/c-shanties/internal/lexer"
)

func parse(t *testing.T, src string) string {
	t.Helper()
	l := lexer.New(src)
	toks := l.Tokenize()
	if errs := l.Errors(); len(errs) > 0 {
		t.Fatalf("lex errors: %v", errs)
	}
	p := New(toks)
	prog := p.Parse()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse errors: %v", errs)
	}
	return strings.TrimSpace(prog.String())
}

func TestParseVarDecl(t *testing.T) {
	got := parse(t, `chest doubloon x = 10d;`)
	want := "(decl doubloon x = 10d)"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestParseAhoy(t *testing.T) {
	got := parse(t, `ahoy("hi", x);`)
	if !strings.Contains(got, "ahoy") {
		t.Errorf("expected ahoy in: %q", got)
	}
}

func TestParseIfElse(t *testing.T) {
	got := parse(t, `avast (x == 1d) { ahoy("yes"); } belay { ahoy("no"); }`)
	if !strings.Contains(got, "avast") || !strings.Contains(got, "ahoy") {
		t.Errorf("if/else not parsed: %q", got)
	}
}

func TestParseFor(t *testing.T) {
	got := parse(t, `sail (chest doubloon i = 0d; i < 5d; i = i + 1d) { ahoy(i); }`)
	if !strings.Contains(got, "sail") {
		t.Errorf("for not parsed: %q", got)
	}
}

func TestParseFuncDecl(t *testing.T) {
	got := parse(t, `parley doubloon add(doubloon a, doubloon b) { return a + b; }`)
	if !strings.Contains(got, "parley") {
		t.Errorf("func not parsed: %q", got)
	}
}

func TestParseClassDecl(t *testing.T) {
	got := parse(t, `
ship Pirate {
    chest doubloon treasures;
    beginsail() { ahoy("ahoy"); }
    parley doubloon countTreasures() { return treasures; }
}`)
	if !strings.Contains(got, "ship Pirate") {
		t.Errorf("ship not parsed: %q", got)
	}
}

func TestParseClassInstance(t *testing.T) {
	got := parse(t, `Pirate jack;`)
	if !strings.Contains(got, "decl Pirate jack") {
		t.Errorf("class instance not parsed: %q", got)
	}
}

func TestParseArrayLit(t *testing.T) {
	got := parse(t, `chest doubloon[] xs = [1d, 2d, 3d];`)
	if !strings.Contains(got, "doubloon[]") || !strings.Contains(got, "1d") {
		t.Errorf("array not parsed: %q", got)
	}
}

func TestParseMemberAndIndex(t *testing.T) {
	got := parse(t, `jack.treasures = 5d; xs[0] = 1d;`)
	if !strings.Contains(got, "(. jack treasures)") || !strings.Contains(got, "(idx xs 0d)") {
		t.Errorf("member/index not parsed: %q", got)
	}
}

func TestPrecedence(t *testing.T) {
	got := parse(t, `chest doubloon x = 1d + 2d * 3d;`)
	if !strings.Contains(got, "(+ 1d (* 2d 3d))") {
		t.Errorf("precedence wrong: %q", got)
	}
}
