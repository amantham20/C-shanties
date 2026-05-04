package ast

import (
	"fmt"
	"strings"
)

// TypeTag identifies a declared type. Element != nil signals an array of Element.
type TypeTag struct {
	Name    string   // "doubloon", "scroll", "Pirate", ...
	Element *TypeTag // non-nil for arrays
}

func (t TypeTag) String() string {
	if t.Element != nil {
		return t.Element.String() + "[]"
	}
	return t.Name
}

func (t TypeTag) IsVoid() bool { return t.Name == "void" && t.Element == nil }

// Node is implemented by every AST node.
type Node interface {
	Pos() (line, col int)
	String() string
}

type Statement interface {
	Node
	stmtNode()
}

type Expression interface {
	Node
	exprNode()
}

// ---- Program ----

type Program struct {
	Stmts []Statement
}

func (p *Program) Pos() (int, int) { return 1, 1 }
func (p *Program) String() string {
	var b strings.Builder
	for _, s := range p.Stmts {
		b.WriteString(s.String())
		b.WriteString("\n")
	}
	return b.String()
}

// ---- Statements ----

type Block struct {
	Line, Col int
	Stmts     []Statement
}

func (b *Block) Pos() (int, int) { return b.Line, b.Col }
func (b *Block) stmtNode()       {}
func (b *Block) String() string {
	var sb strings.Builder
	sb.WriteString("{ ")
	for _, s := range b.Stmts {
		sb.WriteString(s.String())
		sb.WriteString(" ")
	}
	sb.WriteString("}")
	return sb.String()
}

type VarDecl struct {
	Line, Col int
	Type      TypeTag
	Name      string
	Value     Expression // may be nil
	IsClass   bool       // true if Type names a class (resolved later); informational
	CtorArgs  []Expression
}

func (v *VarDecl) Pos() (int, int) { return v.Line, v.Col }
func (v *VarDecl) stmtNode()       {}
func (v *VarDecl) String() string {
	if v.Value != nil {
		return fmt.Sprintf("(decl %s %s = %s)", v.Type, v.Name, v.Value)
	}
	if len(v.CtorArgs) > 0 {
		return fmt.Sprintf("(new %s %s(%s))", v.Type, v.Name, exprList(v.CtorArgs))
	}
	return fmt.Sprintf("(decl %s %s)", v.Type, v.Name)
}

type AssignStmt struct {
	Line, Col int
	Target    Expression // Ident, MemberAccess, or IndexExpr
	Value     Expression
}

func (a *AssignStmt) Pos() (int, int) { return a.Line, a.Col }
func (a *AssignStmt) stmtNode()       {}
func (a *AssignStmt) String() string  { return fmt.Sprintf("(set %s %s)", a.Target, a.Value) }

type ExprStmt struct {
	Line, Col int
	Expr      Expression
}

func (e *ExprStmt) Pos() (int, int) { return e.Line, e.Col }
func (e *ExprStmt) stmtNode()       {}
func (e *ExprStmt) String() string  { return e.Expr.String() + ";" }

type IfStmt struct {
	Line, Col int
	Cond      Expression
	Then      *Block
	Else      *Block // may be nil
}

func (i *IfStmt) Pos() (int, int) { return i.Line, i.Col }
func (i *IfStmt) stmtNode()       {}
func (i *IfStmt) String() string {
	if i.Else != nil {
		return fmt.Sprintf("(avast %s %s %s)", i.Cond, i.Then, i.Else)
	}
	return fmt.Sprintf("(avast %s %s)", i.Cond, i.Then)
}

type WhileStmt struct {
	Line, Col int
	Cond      Expression
	Body      *Block
}

func (w *WhileStmt) Pos() (int, int) { return w.Line, w.Col }
func (w *WhileStmt) stmtNode()       {}
func (w *WhileStmt) String() string  { return fmt.Sprintf("(while %s %s)", w.Cond, w.Body) }

type ForStmt struct {
	Line, Col int
	Init      Statement // VarDecl or AssignStmt or ExprStmt or nil
	Cond      Expression
	Step      Statement // typically AssignStmt; may be nil
	Body      *Block
}

func (f *ForStmt) Pos() (int, int) { return f.Line, f.Col }
func (f *ForStmt) stmtNode()       {}
func (f *ForStmt) String() string {
	return fmt.Sprintf("(sail %v ; %s ; %v %s)", f.Init, f.Cond, f.Step, f.Body)
}

type ReturnStmt struct {
	Line, Col int
	Value     Expression // may be nil
}

func (r *ReturnStmt) Pos() (int, int) { return r.Line, r.Col }
func (r *ReturnStmt) stmtNode()       {}
func (r *ReturnStmt) String() string {
	if r.Value == nil {
		return "(return)"
	}
	return fmt.Sprintf("(return %s)", r.Value)
}

type Param struct {
	Type TypeTag
	Name string
}

type FuncDecl struct {
	Line, Col  int
	ReturnType TypeTag
	Name       string
	Params     []Param
	Body       *Block
}

func (f *FuncDecl) Pos() (int, int) { return f.Line, f.Col }
func (f *FuncDecl) stmtNode()       {}
func (f *FuncDecl) String() string {
	return fmt.Sprintf("(parley %s %s(%d) %s)", f.ReturnType, f.Name, len(f.Params), f.Body)
}

type PrintStmt struct {
	Line, Col int
	Args      []Expression
}

func (p *PrintStmt) Pos() (int, int) { return p.Line, p.Col }
func (p *PrintStmt) stmtNode()       {}
func (p *PrintStmt) String() string  { return fmt.Sprintf("(ahoy %s)", exprList(p.Args)) }

type ReadStmt struct {
	Line, Col int
	Type      TypeTag
	Name      string
}

func (r *ReadStmt) Pos() (int, int) { return r.Line, r.Col }
func (r *ReadStmt) stmtNode()       {}
func (r *ReadStmt) String() string  { return fmt.Sprintf("(ayeCaptain %s %s)", r.Type, r.Name) }

type FieldDecl struct {
	Type TypeTag
	Name string
}

type ClassDecl struct {
	Line, Col   int
	Name        string
	Fields      []FieldDecl
	Methods     []*FuncDecl
	Constructor *FuncDecl // may be nil
}

func (c *ClassDecl) Pos() (int, int) { return c.Line, c.Col }
func (c *ClassDecl) stmtNode()       {}
func (c *ClassDecl) String() string {
	return fmt.Sprintf("(ship %s fields=%d methods=%d)", c.Name, len(c.Fields), len(c.Methods))
}

// ---- Expressions ----

type IntLit struct {
	Line, Col int
	Value     int64
}

func (n *IntLit) Pos() (int, int) { return n.Line, n.Col }
func (n *IntLit) exprNode()       {}
func (n *IntLit) String() string  { return fmt.Sprintf("%dd", n.Value) }

type FloatLit struct {
	Line, Col int
	Value     float64
}

func (n *FloatLit) Pos() (int, int) { return n.Line, n.Col }
func (n *FloatLit) exprNode()       {}
func (n *FloatLit) String() string  { return fmt.Sprintf("%gp", n.Value) }

type StringLit struct {
	Line, Col int
	Value     string
}

func (n *StringLit) Pos() (int, int) { return n.Line, n.Col }
func (n *StringLit) exprNode()       {}
func (n *StringLit) String() string  { return fmt.Sprintf("%q", n.Value) }

type CharLit struct {
	Line, Col int
	Value     rune
}

func (n *CharLit) Pos() (int, int) { return n.Line, n.Col }
func (n *CharLit) exprNode()       {}
func (n *CharLit) String() string  { return fmt.Sprintf("'%c'", n.Value) }

type BoolLit struct {
	Line, Col int
	Value     bool
}

func (n *BoolLit) Pos() (int, int) { return n.Line, n.Col }
func (n *BoolLit) exprNode()       {}
func (n *BoolLit) String() string {
	if n.Value {
		return "aye"
	}
	return "nay"
}

type Ident struct {
	Line, Col int
	Name      string
}

func (n *Ident) Pos() (int, int) { return n.Line, n.Col }
func (n *Ident) exprNode()       {}
func (n *Ident) String() string  { return n.Name }

type BinaryExpr struct {
	Line, Col int
	Op        string
	Left      Expression
	Right     Expression
}

func (n *BinaryExpr) Pos() (int, int) { return n.Line, n.Col }
func (n *BinaryExpr) exprNode()       {}
func (n *BinaryExpr) String() string  { return fmt.Sprintf("(%s %s %s)", n.Op, n.Left, n.Right) }

type UnaryExpr struct {
	Line, Col int
	Op        string
	Right     Expression
}

func (n *UnaryExpr) Pos() (int, int) { return n.Line, n.Col }
func (n *UnaryExpr) exprNode()       {}
func (n *UnaryExpr) String() string  { return fmt.Sprintf("(%s %s)", n.Op, n.Right) }

type CallExpr struct {
	Line, Col int
	Callee    Expression // Ident or MemberAccess (for method calls)
	Args      []Expression
}

func (n *CallExpr) Pos() (int, int) { return n.Line, n.Col }
func (n *CallExpr) exprNode()       {}
func (n *CallExpr) String() string  { return fmt.Sprintf("(%s %s)", n.Callee, exprList(n.Args)) }

type IndexExpr struct {
	Line, Col int
	Target    Expression
	Index     Expression
}

func (n *IndexExpr) Pos() (int, int) { return n.Line, n.Col }
func (n *IndexExpr) exprNode()       {}
func (n *IndexExpr) String() string  { return fmt.Sprintf("(idx %s %s)", n.Target, n.Index) }

type MemberAccess struct {
	Line, Col int
	Target    Expression
	Name      string
}

func (n *MemberAccess) Pos() (int, int) { return n.Line, n.Col }
func (n *MemberAccess) exprNode()       {}
func (n *MemberAccess) String() string  { return fmt.Sprintf("(. %s %s)", n.Target, n.Name) }

type ArrayLit struct {
	Line, Col int
	Elements  []Expression
}

func (n *ArrayLit) Pos() (int, int) { return n.Line, n.Col }
func (n *ArrayLit) exprNode()       {}
func (n *ArrayLit) String() string  { return fmt.Sprintf("[%s]", exprList(n.Elements)) }

func exprList(xs []Expression) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = x.String()
	}
	return strings.Join(parts, ", ")
}
