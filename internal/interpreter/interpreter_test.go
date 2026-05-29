package interpreter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/amantham20/c-shanties/internal/lexer"
	"github.com/amantham20/c-shanties/internal/parser"
)

func runSrc(t *testing.T, src string) (string, error) {
	t.Helper()
	l := lexer.New(src)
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
	in := strings.NewReader("")
	i := New(&out, in)
	if err := i.Run(prog); err != nil {
		return out.String(), err
	}
	return out.String(), nil
}

func mustRun(t *testing.T, src string) string {
	t.Helper()
	out, err := runSrc(t, src)
	if err != nil {
		t.Fatalf("run: %v\nout=%q", err, out)
	}
	return out
}

func TestHelloWorld(t *testing.T) {
	got := mustRun(t, `ahoy("Ahoy, world!");`)
	if got != "Ahoy, world!\n" {
		t.Errorf("got %q", got)
	}
}

func TestArithmetic(t *testing.T) {
	got := mustRun(t, `
		chest doubloon a = 3d;
		chest doubloon b = 4d;
		ahoy(a + b * 2d);
	`)
	if got != "11\n" {
		t.Errorf("got %q", got)
	}
}

func TestIfElse(t *testing.T) {
	got := mustRun(t, `
		chest rum found = aye;
		avast (found == aye) { ahoy("yes"); } belay { ahoy("no"); }
	`)
	if got != "yes\n" {
		t.Errorf("got %q", got)
	}
}

func TestForLoop(t *testing.T) {
	got := mustRun(t, `
		sail (chest doubloon i = 1d; i <= 3d; i = i + 1d) { ahoy(i); }
	`)
	if got != "1\n2\n3\n" {
		t.Errorf("got %q", got)
	}
}

func TestWhileLoop(t *testing.T) {
	got := mustRun(t, `
		chest doubloon n = 0d;
		while (n < 3d) { ahoy(n); n = n + 1d; }
	`)
	if got != "0\n1\n2\n" {
		t.Errorf("got %q", got)
	}
}

func TestFunctionRecursion(t *testing.T) {
	got := mustRun(t, `
		parley doubloon factorial(doubloon n) {
			avast (n <= 1d) { return 1d; }
			return n * factorial(n - 1d);
		}
		ahoy(factorial(5d));
	`)
	if got != "120\n" {
		t.Errorf("got %q", got)
	}
}

func TestStringConcat(t *testing.T) {
	got := mustRun(t, `
		chest doubloon n = 5d;
		ahoy("n is ", n);
	`)
	if got != "n is 5\n" {
		t.Errorf("got %q", got)
	}
}

func TestArrays(t *testing.T) {
	got := mustRun(t, `
		chest doubloon[] xs = [10d, 20d, 30d];
		ahoy(xs[0]);
		ahoy(xs[1]);
		ahoy(xs[2]);
		xs[1] = 99d;
		ahoy(xs[1]);
		ahoy(len(xs));
	`)
	want := "10\n20\n30\n99\n3\n"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestClasses(t *testing.T) {
	got := mustRun(t, `
		ship Pirate {
			chest doubloon treasures;
			beginsail() { ahoy("a new pirate"); }
			parley doubloon countTreasures() { return treasures; }
		}
		Pirate jack;
		jack.treasures = 5d;
		ahoy(jack.countTreasures());
	`)
	if got != "a new pirate\n5\n" {
		t.Errorf("got %q", got)
	}
}

func TestClassConstructorArgs(t *testing.T) {
	got := mustRun(t, `
		ship Pirate {
			chest doubloon treasures;
			beginsail(doubloon t) { treasures = t; }
		}
		Pirate jack(7d);
		ahoy(jack.treasures);
	`)
	if got != "7\n" {
		t.Errorf("got %q", got)
	}
}

func TestTypeMismatchError(t *testing.T) {
	_, err := runSrc(t, `chest doubloon x = "nope";`)
	if err == nil {
		t.Fatal("expected type mismatch error")
	}
	if !strings.Contains(err.Error(), "expected") {
		t.Errorf("unexpected msg: %v", err)
	}
}

func TestArrayBoundsError(t *testing.T) {
	_, err := runSrc(t, `
		chest doubloon[] xs = [1d];
		ahoy(xs[5d]);
	`)
	if err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Errorf("expected oob error, got %v", err)
	}
}

func TestUndefinedFunctionError(t *testing.T) {
	_, err := runSrc(t, `nope();`)
	if err == nil || !strings.Contains(err.Error(), "undefined") {
		t.Errorf("expected undefined error, got %v", err)
	}
}

func TestClassInitializerHonored(t *testing.T) {
	// Regression: `chest Pirate p = Pirate(7d);` used to be silently routed
	// to the no-arg ctor path, dropping the initializer.
	got := mustRun(t, `
		ship Pirate {
			chest doubloon treasures;
			beginsail(doubloon t) { treasures = t; }
		}
		chest Pirate p = Pirate(7d);
		ahoy(p.treasures);
	`)
	if got != "7\n" {
		t.Errorf("got %q", got)
	}
}

func TestClassInitializerFromAlias(t *testing.T) {
	// Class-typed binding initialized from an existing instance.
	got := mustRun(t, `
		ship Pirate {
			chest doubloon treasures;
			beginsail(doubloon t) { treasures = t; }
		}
		Pirate jack(3d);
		chest Pirate alias = jack;
		ahoy(alias.treasures);
	`)
	if got != "3\n" {
		t.Errorf("got %q", got)
	}
}

func TestArrayElementTypeMismatchOnAssign(t *testing.T) {
	// Regression: `xs[i] = wrongType;` used to bypass the array's declared
	// element type and silently store the bad value.
	_, err := runSrc(t, `
		chest doubloon[] xs = [1d, 2d];
		xs[0] = "bad";
	`)
	if err == nil || !strings.Contains(err.Error(), "expected doubloon") {
		t.Errorf("expected element-type error, got %v", err)
	}
}

func TestLogicalShortCircuit(t *testing.T) {
	got := mustRun(t, `
		chest rum a = aye;
		chest rum b = nay;
		avast (a || b) { ahoy("or"); }
		avast (a && !b) { ahoy("and"); }
	`)
	if got != "or\nand\n" {
		t.Errorf("got %q", got)
	}
}
