package parser

import (
	"fmt"
	"strconv"

	"github.com/amantham20/c-shanties/internal/ast"
	"github.com/amantham20/c-shanties/internal/token"
)

type Parser struct {
	toks   []token.Token
	pos    int
	errors []string
}

func New(toks []token.Token) *Parser { return &Parser{toks: toks} }

func (p *Parser) Errors() []string { return p.errors }

func (p *Parser) peek() token.Token { return p.toks[p.pos] }

func (p *Parser) peekAt(n int) token.Token {
	if p.pos+n >= len(p.toks) {
		return p.toks[len(p.toks)-1]
	}
	return p.toks[p.pos+n]
}

func (p *Parser) advance() token.Token {
	t := p.toks[p.pos]
	if t.Type != token.EOF {
		p.pos++
	}
	return t
}

func (p *Parser) check(t token.Type) bool { return p.peek().Type == t }

func (p *Parser) match(t token.Type) bool {
	if p.check(t) {
		p.advance()
		return true
	}
	return false
}

func (p *Parser) expect(t token.Type) token.Token {
	if p.check(t) {
		return p.advance()
	}
	tk := p.peek()
	p.errf(tk.Line, tk.Col, "expected %s, got %s (%q)", t, tk.Type, tk.Literal)
	return tk
}

func (p *Parser) errf(line, col int, format string, args ...any) {
	p.errors = append(p.errors, fmt.Sprintf("parse error at %d:%d: %s", line, col, fmt.Sprintf(format, args...)))
}

func (p *Parser) Parse() *ast.Program {
	prog := &ast.Program{}
	for !p.check(token.EOF) {
		if s := p.parseDecl(); s != nil {
			prog.Stmts = append(prog.Stmts, s)
		} else {
			// avoid infinite loop on a stuck error; advance one token
			if !p.check(token.EOF) {
				p.advance()
			}
		}
	}
	return prog
}

// ---- statements / declarations ----

func (p *Parser) parseDecl() ast.Statement {
	switch p.peek().Type {
	case token.PARLEY:
		return p.parseFuncDecl()
	case token.SHIP:
		return p.parseClassDecl()
	}
	return p.parseStmt()
}

func (p *Parser) parseStmt() ast.Statement {
	switch p.peek().Type {
	case token.CHEST:
		return p.parseChestDecl()
	case token.AVAST:
		return p.parseIf()
	case token.WHILE:
		return p.parseWhile()
	case token.SAIL:
		return p.parseFor()
	case token.RETURN:
		return p.parseReturn()
	case token.AHOY:
		return p.parsePrint()
	case token.AYECAPTAIN:
		return p.parseRead()
	case token.LBRACE:
		return p.parseBlock()
	}
	// Could be: typedVarDecl (e.g. "Pirate jack;" or "doubloon x;"),
	// assignment, or expression statement.
	if p.looksLikeTypedDecl() {
		return p.parseTypedVarDecl()
	}
	return p.parseAssignOrExprStmt()
}

// looksLikeTypedDecl returns true if the next tokens form a typed declaration:
//   - <typeKeyword> IDENT
//   - IDENT IDENT             (class instance: `Pirate jack`)
//   - IDENT '[' ']' IDENT     (array of class)
//   - <typeKeyword> '[' ']' IDENT
func (p *Parser) looksLikeTypedDecl() bool {
	if isTypeKeyword(p.peek().Type) {
		// builtin type keyword
		if p.peekAt(1).Type == token.IDENT {
			return true
		}
		if p.peekAt(1).Type == token.LBRACKET && p.peekAt(2).Type == token.RBRACKET && p.peekAt(3).Type == token.IDENT {
			return true
		}
		return false
	}
	if p.peek().Type == token.IDENT {
		// IDENT IDENT → class instance decl
		if p.peekAt(1).Type == token.IDENT {
			return true
		}
		if p.peekAt(1).Type == token.LBRACKET && p.peekAt(2).Type == token.RBRACKET && p.peekAt(3).Type == token.IDENT {
			return true
		}
	}
	return false
}

func isTypeKeyword(t token.Type) bool {
	switch t {
	case token.DOUBLOON, token.PIECESOFEIGHT, token.SCROLL, token.BUCCANEER, token.RUM, token.VOID:
		return true
	}
	return false
}

func (p *Parser) parseType() ast.TypeTag {
	tk := p.advance()
	var name string
	switch tk.Type {
	case token.DOUBLOON, token.PIECESOFEIGHT, token.SCROLL, token.BUCCANEER, token.RUM, token.VOID, token.IDENT:
		name = tk.Literal
		// keyword tokens carry their literal (e.g. "doubloon")
		if tk.Type != token.IDENT && name == "" {
			name = tk.Type.String()
		}
	default:
		p.errf(tk.Line, tk.Col, "expected type, got %s", tk.Type)
		name = "?"
	}
	tag := ast.TypeTag{Name: name}
	if p.check(token.LBRACKET) {
		p.advance()
		p.expect(token.RBRACKET)
		inner := tag
		tag = ast.TypeTag{Element: &inner}
	}
	return tag
}

func (p *Parser) parseChestDecl() ast.Statement {
	start := p.advance() // chest
	typ := p.parseType()
	name := p.expect(token.IDENT)
	v := &ast.VarDecl{Line: start.Line, Col: start.Col, Type: typ, Name: name.Literal}
	if p.match(token.ASSIGN) {
		v.Value = p.parseExpr()
	}
	p.expect(token.SEMICOLON)
	return v
}

func (p *Parser) parseTypedVarDecl() ast.Statement {
	start := p.peek()
	typ := p.parseType()
	name := p.expect(token.IDENT)
	v := &ast.VarDecl{Line: start.Line, Col: start.Col, Type: typ, Name: name.Literal}
	if p.match(token.ASSIGN) {
		v.Value = p.parseExpr()
	} else if p.match(token.LPAREN) {
		// Constructor args: `Pirate jack(a, b);`
		v.IsClass = true
		if !p.check(token.RPAREN) {
			v.CtorArgs = append(v.CtorArgs, p.parseExpr())
			for p.match(token.COMMA) {
				v.CtorArgs = append(v.CtorArgs, p.parseExpr())
			}
		}
		p.expect(token.RPAREN)
	}
	p.expect(token.SEMICOLON)
	return v
}

func (p *Parser) parseIf() ast.Statement {
	start := p.advance() // avast
	p.expect(token.LPAREN)
	cond := p.parseExpr()
	p.expect(token.RPAREN)
	then := p.parseBlock()
	stmt := &ast.IfStmt{Line: start.Line, Col: start.Col, Cond: cond, Then: then}
	if p.match(token.BELAY) {
		// Allow `belay avast (...)` as else-if chain
		if p.check(token.AVAST) {
			elseIf := p.parseIf().(*ast.IfStmt)
			stmt.Else = &ast.Block{Line: elseIf.Line, Col: elseIf.Col, Stmts: []ast.Statement{elseIf}}
		} else {
			stmt.Else = p.parseBlock()
		}
	}
	return stmt
}

func (p *Parser) parseWhile() ast.Statement {
	start := p.advance()
	p.expect(token.LPAREN)
	cond := p.parseExpr()
	p.expect(token.RPAREN)
	body := p.parseBlock()
	return &ast.WhileStmt{Line: start.Line, Col: start.Col, Cond: cond, Body: body}
}

func (p *Parser) parseFor() ast.Statement {
	start := p.advance() // sail
	p.expect(token.LPAREN)
	var init ast.Statement
	if !p.check(token.SEMICOLON) {
		switch {
		case p.check(token.CHEST):
			init = p.parseChestDecl() // consumes its own semicolon
		case p.looksLikeTypedDecl():
			init = p.parseTypedVarDecl() // consumes its own semicolon
		default:
			init = p.parseAssignOrExprStmt() // consumes its own semicolon
		}
	} else {
		p.advance() // ;
	}
	cond := p.parseExpr()
	p.expect(token.SEMICOLON)
	step := p.parseAssignOrExprNoSemi()
	p.expect(token.RPAREN)
	body := p.parseBlock()
	return &ast.ForStmt{Line: start.Line, Col: start.Col, Init: init, Cond: cond, Step: step, Body: body}
}

func (p *Parser) parseReturn() ast.Statement {
	start := p.advance()
	r := &ast.ReturnStmt{Line: start.Line, Col: start.Col}
	if !p.check(token.SEMICOLON) {
		r.Value = p.parseExpr()
	}
	p.expect(token.SEMICOLON)
	return r
}

func (p *Parser) parsePrint() ast.Statement {
	start := p.advance()
	p.expect(token.LPAREN)
	stmt := &ast.PrintStmt{Line: start.Line, Col: start.Col}
	if !p.check(token.RPAREN) {
		stmt.Args = append(stmt.Args, p.parseExpr())
		for p.match(token.COMMA) {
			stmt.Args = append(stmt.Args, p.parseExpr())
		}
	}
	p.expect(token.RPAREN)
	p.expect(token.SEMICOLON)
	return stmt
}

func (p *Parser) parseRead() ast.Statement {
	start := p.advance() // ayeCaptain
	typ := p.parseType()
	name := p.expect(token.IDENT)
	p.expect(token.SEMICOLON)
	return &ast.ReadStmt{Line: start.Line, Col: start.Col, Type: typ, Name: name.Literal}
}

func (p *Parser) parseBlock() *ast.Block {
	start := p.expect(token.LBRACE)
	block := &ast.Block{Line: start.Line, Col: start.Col}
	for !p.check(token.RBRACE) && !p.check(token.EOF) {
		if s := p.parseDecl(); s != nil {
			block.Stmts = append(block.Stmts, s)
		} else {
			if !p.check(token.EOF) {
				p.advance()
			}
		}
	}
	p.expect(token.RBRACE)
	return block
}

func (p *Parser) parseFuncDecl() ast.Statement {
	start := p.advance() // parley
	ret := p.parseType()
	name := p.expect(token.IDENT)
	params := p.parseParams()
	body := p.parseBlock()
	return &ast.FuncDecl{Line: start.Line, Col: start.Col, ReturnType: ret, Name: name.Literal, Params: params, Body: body}
}

func (p *Parser) parseParams() []ast.Param {
	p.expect(token.LPAREN)
	var ps []ast.Param
	if !p.check(token.RPAREN) {
		for {
			typ := p.parseType()
			name := p.expect(token.IDENT)
			ps = append(ps, ast.Param{Type: typ, Name: name.Literal})
			if !p.match(token.COMMA) {
				break
			}
		}
	}
	p.expect(token.RPAREN)
	return ps
}

func (p *Parser) parseClassDecl() ast.Statement {
	start := p.advance() // ship
	name := p.expect(token.IDENT)
	cls := &ast.ClassDecl{Line: start.Line, Col: start.Col, Name: name.Literal}
	p.expect(token.LBRACE)
	for !p.check(token.RBRACE) && !p.check(token.EOF) {
		switch {
		case p.check(token.CHEST):
			d := p.parseChestDecl().(*ast.VarDecl)
			cls.Fields = append(cls.Fields, ast.FieldDecl{Type: d.Type, Name: d.Name})
		case p.check(token.PARLEY):
			fd := p.parseFuncDecl().(*ast.FuncDecl)
			cls.Methods = append(cls.Methods, fd)
		case p.check(token.BEGINSAIL):
			cstart := p.advance()
			params := p.parseParams()
			body := p.parseBlock()
			cls.Constructor = &ast.FuncDecl{
				Line: cstart.Line, Col: cstart.Col,
				ReturnType: ast.TypeTag{Name: "void"},
				Name:       "beginsail",
				Params:     params,
				Body:       body,
			}
		default:
			tk := p.peek()
			p.errf(tk.Line, tk.Col, "unexpected %s in ship body", tk.Type)
			p.advance()
		}
	}
	p.expect(token.RBRACE)
	return cls
}

// parseAssignOrExprStmt parses `lvalue = expr;` or `expr;`.
func (p *Parser) parseAssignOrExprStmt() ast.Statement {
	stmt := p.parseAssignOrExprNoSemi()
	p.expect(token.SEMICOLON)
	return stmt
}

func (p *Parser) parseAssignOrExprNoSemi() ast.Statement {
	start := p.peek()
	expr := p.parseExpr()
	if p.match(token.ASSIGN) {
		val := p.parseExpr()
		if !isAssignTarget(expr) {
			p.errf(start.Line, start.Col, "invalid assignment target")
		}
		return &ast.AssignStmt{Line: start.Line, Col: start.Col, Target: expr, Value: val}
	}
	return &ast.ExprStmt{Line: start.Line, Col: start.Col, Expr: expr}
}

func isAssignTarget(e ast.Expression) bool {
	switch e.(type) {
	case *ast.Ident, *ast.IndexExpr, *ast.MemberAccess:
		return true
	}
	return false
}

// ---- expressions (Pratt) ----

func (p *Parser) parseExpr() ast.Expression { return p.parseLogicOr() }

func (p *Parser) parseLogicOr() ast.Expression {
	left := p.parseLogicAnd()
	for p.check(token.OR) {
		op := p.advance()
		right := p.parseLogicAnd()
		left = &ast.BinaryExpr{Line: op.Line, Col: op.Col, Op: "||", Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseLogicAnd() ast.Expression {
	left := p.parseEquality()
	for p.check(token.AND) {
		op := p.advance()
		right := p.parseEquality()
		left = &ast.BinaryExpr{Line: op.Line, Col: op.Col, Op: "&&", Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseEquality() ast.Expression {
	left := p.parseComparison()
	for p.check(token.EQ) || p.check(token.NEQ) {
		op := p.advance()
		right := p.parseComparison()
		left = &ast.BinaryExpr{Line: op.Line, Col: op.Col, Op: op.Type.String(), Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseComparison() ast.Expression {
	left := p.parseAdditive()
	for p.check(token.LT) || p.check(token.LTE) || p.check(token.GT) || p.check(token.GTE) {
		op := p.advance()
		right := p.parseAdditive()
		left = &ast.BinaryExpr{Line: op.Line, Col: op.Col, Op: op.Type.String(), Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseAdditive() ast.Expression {
	left := p.parseMultiplicative()
	for p.check(token.PLUS) || p.check(token.MINUS) {
		op := p.advance()
		right := p.parseMultiplicative()
		left = &ast.BinaryExpr{Line: op.Line, Col: op.Col, Op: op.Type.String(), Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseMultiplicative() ast.Expression {
	left := p.parseUnary()
	for p.check(token.STAR) || p.check(token.SLASH) || p.check(token.PERCENT) {
		op := p.advance()
		right := p.parseUnary()
		left = &ast.BinaryExpr{Line: op.Line, Col: op.Col, Op: op.Type.String(), Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseUnary() ast.Expression {
	if p.check(token.MINUS) || p.check(token.BANG) {
		op := p.advance()
		right := p.parseUnary()
		return &ast.UnaryExpr{Line: op.Line, Col: op.Col, Op: op.Type.String(), Right: right}
	}
	return p.parseCallOrIndex()
}

func (p *Parser) parseCallOrIndex() ast.Expression {
	expr := p.parsePrimary()
	for {
		switch p.peek().Type {
		case token.LPAREN:
			tk := p.advance()
			var args []ast.Expression
			if !p.check(token.RPAREN) {
				args = append(args, p.parseExpr())
				for p.match(token.COMMA) {
					args = append(args, p.parseExpr())
				}
			}
			p.expect(token.RPAREN)
			expr = &ast.CallExpr{Line: tk.Line, Col: tk.Col, Callee: expr, Args: args}
		case token.LBRACKET:
			tk := p.advance()
			idx := p.parseExpr()
			p.expect(token.RBRACKET)
			expr = &ast.IndexExpr{Line: tk.Line, Col: tk.Col, Target: expr, Index: idx}
		case token.DOT:
			tk := p.advance()
			name := p.expect(token.IDENT)
			expr = &ast.MemberAccess{Line: tk.Line, Col: tk.Col, Target: expr, Name: name.Literal}
		default:
			return expr
		}
	}
}

func (p *Parser) parsePrimary() ast.Expression {
	tk := p.peek()
	switch tk.Type {
	case token.INT:
		p.advance()
		v, err := strconv.ParseInt(tk.Literal, 10, 64)
		if err != nil {
			p.errf(tk.Line, tk.Col, "invalid integer %q", tk.Literal)
		}
		return &ast.IntLit{Line: tk.Line, Col: tk.Col, Value: v}
	case token.FLOAT:
		p.advance()
		v, err := strconv.ParseFloat(tk.Literal, 64)
		if err != nil {
			p.errf(tk.Line, tk.Col, "invalid float %q", tk.Literal)
		}
		return &ast.FloatLit{Line: tk.Line, Col: tk.Col, Value: v}
	case token.STRING:
		p.advance()
		return &ast.StringLit{Line: tk.Line, Col: tk.Col, Value: tk.Literal}
	case token.CHAR:
		p.advance()
		var r rune
		for _, c := range tk.Literal {
			r = c
			break
		}
		return &ast.CharLit{Line: tk.Line, Col: tk.Col, Value: r}
	case token.AYE:
		p.advance()
		return &ast.BoolLit{Line: tk.Line, Col: tk.Col, Value: true}
	case token.NAY:
		p.advance()
		return &ast.BoolLit{Line: tk.Line, Col: tk.Col, Value: false}
	case token.IDENT:
		p.advance()
		return &ast.Ident{Line: tk.Line, Col: tk.Col, Name: tk.Literal}
	case token.LPAREN:
		p.advance()
		e := p.parseExpr()
		p.expect(token.RPAREN)
		return e
	case token.LBRACKET:
		return p.parseArrayLit()
	}
	p.errf(tk.Line, tk.Col, "unexpected token %s in expression", tk.Type)
	p.advance()
	return &ast.IntLit{Line: tk.Line, Col: tk.Col, Value: 0}
}

func (p *Parser) parseArrayLit() ast.Expression {
	tk := p.advance() // [
	lit := &ast.ArrayLit{Line: tk.Line, Col: tk.Col}
	if !p.check(token.RBRACKET) {
		lit.Elements = append(lit.Elements, p.parseExpr())
		for p.match(token.COMMA) {
			lit.Elements = append(lit.Elements, p.parseExpr())
		}
	}
	p.expect(token.RBRACKET)
	return lit
}
