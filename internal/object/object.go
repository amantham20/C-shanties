package object

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/amantham20/c-shanties/internal/ast"
)

type Type string

const (
	TDoubloon      Type = "doubloon"
	TPiecesOfEight Type = "piecesOfEight"
	TScroll        Type = "scroll"
	TBuccaneer     Type = "buccaneer"
	TRum           Type = "rum"
	TArray         Type = "array"
	TFunction      Type = "function"
	TClass         Type = "class"
	TInstance      Type = "instance"
	TVoid          Type = "void"
	TReturn        Type = "<return>"
)

type Object interface {
	Type() Type
	Inspect() string
}

type Doubloon struct{ Value int64 }

func (d *Doubloon) Type() Type      { return TDoubloon }
func (d *Doubloon) Inspect() string { return strconv.FormatInt(d.Value, 10) }

type PiecesOfEight struct{ Value float64 }

func (p *PiecesOfEight) Type() Type      { return TPiecesOfEight }
func (p *PiecesOfEight) Inspect() string { return strconv.FormatFloat(p.Value, 'g', -1, 64) }

type Scroll struct{ Value string }

func (s *Scroll) Type() Type      { return TScroll }
func (s *Scroll) Inspect() string { return s.Value }

type Buccaneer struct{ Value rune }

func (b *Buccaneer) Type() Type      { return TBuccaneer }
func (b *Buccaneer) Inspect() string { return string(b.Value) }

type Rum struct{ Value bool }

func (r *Rum) Type() Type { return TRum }
func (r *Rum) Inspect() string {
	if r.Value {
		return "aye"
	}
	return "nay"
}

type Array struct {
	ElemType ast.TypeTag
	Elements []Object
}

func (a *Array) Type() Type { return TArray }
func (a *Array) Inspect() string {
	parts := make([]string, len(a.Elements))
	for i, e := range a.Elements {
		parts[i] = e.Inspect()
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

type Function struct {
	Decl *ast.FuncDecl
	Env  *Environment
	// For methods: bound to an instance.
	Receiver *Instance
}

func (f *Function) Type() Type { return TFunction }
func (f *Function) Inspect() string {
	return fmt.Sprintf("<parley %s/%d>", f.Decl.Name, len(f.Decl.Params))
}

type Class struct {
	Decl    *ast.ClassDecl
	Env     *Environment // env where the class was declared
	Methods map[string]*ast.FuncDecl
}

func (c *Class) Type() Type      { return TClass }
func (c *Class) Inspect() string { return "<ship " + c.Decl.Name + ">" }

type Instance struct {
	Class  *Class
	Fields map[string]Object
}

func (i *Instance) Type() Type { return TInstance }
func (i *Instance) Inspect() string {
	parts := []string{}
	for k, v := range i.Fields {
		parts = append(parts, k+"="+v.Inspect())
	}
	return "<" + i.Class.Decl.Name + " " + strings.Join(parts, " ") + ">"
}

type ReturnValue struct{ Value Object }

func (r *ReturnValue) Type() Type      { return TReturn }
func (r *ReturnValue) Inspect() string { return r.Value.Inspect() }

type Void struct{}

func (Void) Type() Type      { return TVoid }
func (Void) Inspect() string { return "<void>" }
