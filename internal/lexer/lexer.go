package lexer

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/amantham20/c-shanties/internal/token"
)

const commentMarker = "shiver me timbers!"

type Lexer struct {
	src    []rune
	pos    int
	line   int
	col    int
	errors []string
}

func New(input string) *Lexer {
	return &Lexer{src: []rune(input), line: 1, col: 1}
}

func (l *Lexer) Errors() []string { return l.errors }

func (l *Lexer) errf(line, col int, format string, args ...any) {
	l.errors = append(l.errors, fmt.Sprintf("lex error at %d:%d: %s", line, col, fmt.Sprintf(format, args...)))
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	return l.src[l.pos]
}

func (l *Lexer) peekAt(offset int) rune {
	if l.pos+offset >= len(l.src) {
		return 0
	}
	return l.src[l.pos+offset]
}

func (l *Lexer) advance() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	r := l.src[l.pos]
	l.pos++
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func (l *Lexer) match(r rune) bool {
	if l.peek() == r {
		l.advance()
		return true
	}
	return false
}

// hasPrefixAt reports whether the source starting at pos matches s.
func (l *Lexer) hasPrefixAt(pos int, s string) bool {
	rs := []rune(s)
	if pos+len(rs) > len(l.src) {
		return false
	}
	for i, r := range rs {
		if l.src[pos+i] != r {
			return false
		}
	}
	return true
}

// Tokenize returns all tokens in the input; appends a final EOF.
func (l *Lexer) Tokenize() []token.Token {
	var out []token.Token
	for {
		t := l.NextToken()
		out = append(out, t)
		if t.Type == token.EOF {
			break
		}
	}
	return out
}

func (l *Lexer) NextToken() token.Token {
	l.skipWhitespaceAndComments()

	startLine, startCol := l.line, l.col
	if l.pos >= len(l.src) {
		return token.Token{Type: token.EOF, Line: startLine, Col: startCol}
	}

	r := l.peek()

	switch {
	case r == '"':
		return l.readString(startLine, startCol)
	case r == '\'':
		return l.readChar(startLine, startCol)
	case unicode.IsDigit(r):
		return l.readNumber(startLine, startCol)
	case isIdentStart(r):
		return l.readIdent(startLine, startCol)
	}

	l.advance()
	switch r {
	case '(':
		return tk(token.LPAREN, "(", startLine, startCol)
	case ')':
		return tk(token.RPAREN, ")", startLine, startCol)
	case '{':
		return tk(token.LBRACE, "{", startLine, startCol)
	case '}':
		return tk(token.RBRACE, "}", startLine, startCol)
	case '[':
		return tk(token.LBRACKET, "[", startLine, startCol)
	case ']':
		return tk(token.RBRACKET, "]", startLine, startCol)
	case ';':
		return tk(token.SEMICOLON, ";", startLine, startCol)
	case ',':
		return tk(token.COMMA, ",", startLine, startCol)
	case '.':
		return tk(token.DOT, ".", startLine, startCol)
	case '+':
		return tk(token.PLUS, "+", startLine, startCol)
	case '-':
		return tk(token.MINUS, "-", startLine, startCol)
	case '*':
		return tk(token.STAR, "*", startLine, startCol)
	case '/':
		return tk(token.SLASH, "/", startLine, startCol)
	case '%':
		return tk(token.PERCENT, "%", startLine, startCol)
	case '=':
		if l.match('=') {
			return tk(token.EQ, "==", startLine, startCol)
		}
		return tk(token.ASSIGN, "=", startLine, startCol)
	case '!':
		if l.match('=') {
			return tk(token.NEQ, "!=", startLine, startCol)
		}
		return tk(token.BANG, "!", startLine, startCol)
	case '<':
		if l.match('=') {
			return tk(token.LTE, "<=", startLine, startCol)
		}
		return tk(token.LT, "<", startLine, startCol)
	case '>':
		if l.match('=') {
			return tk(token.GTE, ">=", startLine, startCol)
		}
		return tk(token.GT, ">", startLine, startCol)
	case '&':
		if l.match('&') {
			return tk(token.AND, "&&", startLine, startCol)
		}
	case '|':
		if l.match('|') {
			return tk(token.OR, "||", startLine, startCol)
		}
	}

	l.errf(startLine, startCol, "unexpected character %q", r)
	return tk(token.ILLEGAL, string(r), startLine, startCol)
}

func (l *Lexer) skipWhitespaceAndComments() {
	for l.pos < len(l.src) {
		r := l.peek()
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
			l.advance()
			continue
		}
		if l.hasPrefixAt(l.pos, commentMarker) {
			l.consumeComment()
			continue
		}
		return
	}
}

// consumeComment handles both "shiver me timbers!" forms.
//
// Single-line: text continues on the same line after the marker → eat to EOL.
// Multi-line:  marker is alone on the line (only whitespace after it) → eat
// until a blank line or EOF.
func (l *Lexer) consumeComment() {
	for i := 0; i < len([]rune(commentMarker)); i++ {
		l.advance()
	}
	// Decide single- vs multi-line by scanning the rest of the current line.
	restIsBlank := true
	for i := l.pos; i < len(l.src); i++ {
		r := l.src[i]
		if r == '\n' {
			break
		}
		if r != ' ' && r != '\t' && r != '\r' {
			restIsBlank = false
			break
		}
	}
	if !restIsBlank {
		// Single-line: consume through end of line.
		for l.pos < len(l.src) && l.peek() != '\n' {
			l.advance()
		}
		return
	}
	// Multi-line: skip the rest of this line, then keep going until we hit
	// a blank line (a \n preceded only by whitespace on that line).
	for l.pos < len(l.src) && l.peek() != '\n' {
		l.advance()
	}
	if l.pos < len(l.src) {
		l.advance() // consume the newline that ended the marker line
	}
	for l.pos < len(l.src) {
		// Check whether the current line is blank.
		i := l.pos
		blank := true
		for i < len(l.src) && l.src[i] != '\n' {
			if l.src[i] != ' ' && l.src[i] != '\t' && l.src[i] != '\r' {
				blank = false
				break
			}
			i++
		}
		if blank {
			// Consume the blank line itself and stop.
			for l.pos < len(l.src) && l.peek() != '\n' {
				l.advance()
			}
			if l.pos < len(l.src) {
				l.advance()
			}
			return
		}
		// Otherwise, consume this whole non-blank line.
		for l.pos < len(l.src) && l.peek() != '\n' {
			l.advance()
		}
		if l.pos < len(l.src) {
			l.advance()
		}
	}
}

func (l *Lexer) readString(line, col int) token.Token {
	l.advance() // opening "
	var b strings.Builder
	for l.pos < len(l.src) && l.peek() != '"' {
		r := l.advance()
		if r == '\\' {
			esc := l.advance()
			switch esc {
			case 'n':
				b.WriteRune('\n')
			case 't':
				b.WriteRune('\t')
			case 'r':
				b.WriteRune('\r')
			case '\\':
				b.WriteRune('\\')
			case '"':
				b.WriteRune('"')
			case '\'':
				b.WriteRune('\'')
			case '0':
				b.WriteRune(0)
			default:
				l.errf(line, col, "unknown escape \\%c", esc)
			}
			continue
		}
		if r == '\n' {
			l.errf(line, col, "unterminated string literal")
			return tk(token.ILLEGAL, b.String(), line, col)
		}
		b.WriteRune(r)
	}
	if l.pos >= len(l.src) {
		l.errf(line, col, "unterminated string literal")
		return tk(token.ILLEGAL, b.String(), line, col)
	}
	l.advance() // closing "
	return tk(token.STRING, b.String(), line, col)
}

func (l *Lexer) readChar(line, col int) token.Token {
	l.advance() // opening '
	if l.pos >= len(l.src) {
		l.errf(line, col, "unterminated char literal")
		return tk(token.ILLEGAL, "", line, col)
	}
	var r rune
	if l.peek() == '\\' {
		l.advance()
		esc := l.advance()
		switch esc {
		case 'n':
			r = '\n'
		case 't':
			r = '\t'
		case 'r':
			r = '\r'
		case '\\':
			r = '\\'
		case '\'':
			r = '\''
		case '"':
			r = '"'
		case '0':
			r = 0
		default:
			l.errf(line, col, "unknown escape \\%c", esc)
			r = esc
		}
	} else {
		r = l.advance()
	}
	if l.peek() != '\'' {
		l.errf(line, col, "unterminated char literal")
		return tk(token.ILLEGAL, string(r), line, col)
	}
	l.advance() // closing '
	return tk(token.CHAR, string(r), line, col)
}

func (l *Lexer) readNumber(line, col int) token.Token {
	start := l.pos
	for l.pos < len(l.src) && unicode.IsDigit(l.peek()) {
		l.advance()
	}
	isFloat := false
	if l.peek() == '.' && unicode.IsDigit(l.peekAt(1)) {
		isFloat = true
		l.advance() // .
		for l.pos < len(l.src) && unicode.IsDigit(l.peek()) {
			l.advance()
		}
	}
	digits := string(l.src[start:l.pos])

	switch {
	case l.peek() == 'd' && !isFloat:
		l.advance()
		return tk(token.INT, digits, line, col)
	case l.peek() == 'p':
		l.advance()
		if !isFloat {
			digits += ".0"
		}
		return tk(token.FLOAT, digits, line, col)
	case isFloat:
		// Float without a suffix — accept as float for ergonomics.
		return tk(token.FLOAT, digits, line, col)
	default:
		// Integer without `d` suffix — accept for ergonomics (e.g. array
		// indices, loop bounds in casual programs).
		return tk(token.INT, digits, line, col)
	}
}

func (l *Lexer) readIdent(line, col int) token.Token {
	start := l.pos
	for l.pos < len(l.src) && isIdentPart(l.peek()) {
		l.advance()
	}
	lit := string(l.src[start:l.pos])
	return token.Token{Type: token.LookupIdent(lit), Literal: lit, Line: line, Col: col}
}

func tk(t token.Type, lit string, line, col int) token.Token {
	return token.Token{Type: t, Literal: lit, Line: line, Col: col}
}

func isIdentStart(r rune) bool { return unicode.IsLetter(r) || r == '_' }
func isIdentPart(r rune) bool  { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }
