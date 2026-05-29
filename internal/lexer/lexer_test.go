package lexer

import (
	"testing"

	"github.com/amantham20/c-shanties/internal/token"
)

func TestKeywordsAndPunctuation(t *testing.T) {
	src := `chest doubloon x = 10d;`
	want := []token.Type{
		token.CHEST, token.DOUBLOON, token.IDENT, token.ASSIGN, token.INT, token.SEMICOLON, token.EOF,
	}
	got := New(src).Tokenize()
	if len(got) != len(want) {
		t.Fatalf("token count: got %d, want %d (%v)", len(got), len(want), got)
	}
	for i, tk := range got {
		if tk.Type != want[i] {
			t.Errorf("token %d: got %v(%q), want %v", i, tk.Type, tk.Literal, want[i])
		}
	}
}

func TestStringAndChar(t *testing.T) {
	src := `"Ahoy, matey!" 'A'`
	got := New(src).Tokenize()
	if got[0].Type != token.STRING || got[0].Literal != "Ahoy, matey!" {
		t.Errorf("string: got %v(%q)", got[0].Type, got[0].Literal)
	}
	if got[1].Type != token.CHAR || got[1].Literal != "A" {
		t.Errorf("char: got %v(%q)", got[1].Type, got[1].Literal)
	}
}

func TestStringEscapes(t *testing.T) {
	src := `"line1\nline2\t\"quoted\""`
	got := New(src).Tokenize()
	want := "line1\nline2\t\"quoted\""
	if got[0].Literal != want {
		t.Errorf("escapes: got %q, want %q", got[0].Literal, want)
	}
}

func TestNumberSuffixes(t *testing.T) {
	src := `10d 3.14p 42 1.5`
	got := New(src).Tokenize()
	cases := []struct {
		typ token.Type
		lit string
	}{
		{token.INT, "10"},
		{token.FLOAT, "3.14"},
		{token.INT, "42"},
		{token.FLOAT, "1.5"},
	}
	for i, c := range cases {
		if got[i].Type != c.typ || got[i].Literal != c.lit {
			t.Errorf("num %d: got %v(%q), want %v(%q)", i, got[i].Type, got[i].Literal, c.typ, c.lit)
		}
	}
}

func TestOperators(t *testing.T) {
	src := `+ - * / % == != < <= > >= && || ! = . , ; ( ) { } [ ]`
	want := []token.Type{
		token.PLUS, token.MINUS, token.STAR, token.SLASH, token.PERCENT,
		token.EQ, token.NEQ, token.LT, token.LTE, token.GT, token.GTE,
		token.AND, token.OR, token.BANG, token.ASSIGN,
		token.DOT, token.COMMA, token.SEMICOLON,
		token.LPAREN, token.RPAREN, token.LBRACE, token.RBRACE,
		token.LBRACKET, token.RBRACKET, token.EOF,
	}
	got := New(src).Tokenize()
	if len(got) != len(want) {
		t.Fatalf("count: got %d want %d", len(got), len(want))
	}
	for i, tk := range got {
		if tk.Type != want[i] {
			t.Errorf("%d: got %v want %v", i, tk.Type, want[i])
		}
	}
}

func TestSingleLineComment(t *testing.T) {
	src := `chest doubloon x = 1d; shiver me timbers! this is a comment
chest doubloon y = 2d;`
	got := New(src).Tokenize()
	// Should see two complete declarations only.
	want := []token.Type{
		token.CHEST, token.DOUBLOON, token.IDENT, token.ASSIGN, token.INT, token.SEMICOLON,
		token.CHEST, token.DOUBLOON, token.IDENT, token.ASSIGN, token.INT, token.SEMICOLON,
		token.EOF,
	}
	if len(got) != len(want) {
		t.Fatalf("count: got %d want %d (%v)", len(got), len(want), got)
	}
	for i, tk := range got {
		if tk.Type != want[i] {
			t.Errorf("%d: got %v want %v", i, tk.Type, want[i])
		}
	}
}

func TestMultiLineComment(t *testing.T) {
	src := `shiver me timbers!
this is line one
this is line two

chest doubloon x = 1d;`
	got := New(src).Tokenize()
	want := []token.Type{
		token.CHEST, token.DOUBLOON, token.IDENT, token.ASSIGN, token.INT, token.SEMICOLON, token.EOF,
	}
	if len(got) != len(want) {
		t.Fatalf("count: got %d want %d (%v)", len(got), len(want), got)
	}
}

func TestAyeNayKeywords(t *testing.T) {
	got := New(`aye nay`).Tokenize()
	if got[0].Type != token.AYE || got[1].Type != token.NAY {
		t.Errorf("aye/nay: got %v %v", got[0].Type, got[1].Type)
	}
}

func TestUnterminatedString(t *testing.T) {
	l := New(`"oops`)
	l.Tokenize()
	if len(l.Errors()) == 0 {
		t.Error("expected error for unterminated string")
	}
}
