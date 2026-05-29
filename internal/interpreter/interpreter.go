package interpreter

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/amantham20/c-shanties/internal/ast"
	"github.com/amantham20/c-shanties/internal/object"
)

// RuntimeError carries a source position so failures point at user code.
type RuntimeError struct {
	Line, Col int
	Msg       string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("runtime error at %d:%d: %s", e.Line, e.Col, e.Msg)
}

func errf(line, col int, format string, args ...any) *RuntimeError {
	return &RuntimeError{Line: line, Col: col, Msg: fmt.Sprintf(format, args...)}
}

type Interpreter struct {
	globals *object.Environment
	out     io.Writer
	in      *bufio.Reader
}

func New(out io.Writer, in io.Reader) *Interpreter {
	return &Interpreter{
		globals: object.NewEnvironment(),
		out:     out,
		in:      bufio.NewReader(in),
	}
}

func (i *Interpreter) Run(prog *ast.Program) error {
	// Two-pass to allow forward references to functions and classes.
	for _, s := range prog.Stmts {
		switch d := s.(type) {
		case *ast.FuncDecl:
			i.globals.Define(d.Name, &object.Function{Decl: d, Env: i.globals})
		case *ast.ClassDecl:
			i.globals.Define(d.Name, makeClass(d, i.globals))
		}
	}
	for _, s := range prog.Stmts {
		switch s.(type) {
		case *ast.FuncDecl, *ast.ClassDecl:
			continue
		}
		if _, err := i.execStmt(s, i.globals); err != nil {
			return err
		}
	}
	return nil
}

func makeClass(d *ast.ClassDecl, env *object.Environment) *object.Class {
	methods := map[string]*ast.FuncDecl{}
	for _, m := range d.Methods {
		methods[m.Name] = m
	}
	return &object.Class{Decl: d, Env: env, Methods: methods}
}

// ---- statements ----

func (i *Interpreter) execStmt(s ast.Statement, env *object.Environment) (object.Object, *RuntimeError) {
	switch n := s.(type) {
	case *ast.VarDecl:
		return nil, i.execVarDecl(n, env)
	case *ast.AssignStmt:
		return nil, i.execAssign(n, env)
	case *ast.ExprStmt:
		_, err := i.eval(n.Expr, env)
		return nil, err
	case *ast.IfStmt:
		return i.execIf(n, env)
	case *ast.WhileStmt:
		return i.execWhile(n, env)
	case *ast.ForStmt:
		return i.execFor(n, env)
	case *ast.ReturnStmt:
		var val object.Object = object.Void{}
		if n.Value != nil {
			v, err := i.eval(n.Value, env)
			if err != nil {
				return nil, err
			}
			val = v
		}
		return &object.ReturnValue{Value: val}, nil
	case *ast.PrintStmt:
		return nil, i.execPrint(n, env)
	case *ast.ReadStmt:
		return nil, i.execRead(n, env)
	case *ast.Block:
		return i.execBlock(n, object.NewEnclosedEnvironment(env))
	case *ast.FuncDecl:
		env.Define(n.Name, &object.Function{Decl: n, Env: env})
		return nil, nil
	case *ast.ClassDecl:
		env.Define(n.Name, makeClass(n, env))
		return nil, nil
	}
	line, col := s.Pos()
	return nil, errf(line, col, "unknown statement %T", s)
}

func (i *Interpreter) execBlock(b *ast.Block, env *object.Environment) (object.Object, *RuntimeError) {
	for _, s := range b.Stmts {
		v, err := i.execStmt(s, env)
		if err != nil {
			return nil, err
		}
		if rv, ok := v.(*object.ReturnValue); ok {
			return rv, nil
		}
	}
	return nil, nil
}

func (i *Interpreter) execVarDecl(d *ast.VarDecl, env *object.Environment) *RuntimeError {
	// `Pirate p;` and `Pirate p(args);` go through the dedicated class
	// instantiation path. A class-typed declaration with an explicit
	// initializer (`chest Pirate p = Pirate(7d);` or `Pirate p = other;`)
	// falls through to the normal evaluator below so the initializer is
	// honored.
	if d.Value == nil && isClassType(d.Type, env) {
		return i.execClassInstanceDecl(d, env)
	}
	var val object.Object
	if d.Value != nil {
		v, err := i.eval(d.Value, env)
		if err != nil {
			return err
		}
		val = v
	} else {
		val = zeroValue(d.Type)
	}
	if err := checkType(d.Type, val, d.Line, d.Col); err != nil {
		return err
	}
	env.Define(d.Name, val)
	return nil
}

func (i *Interpreter) execClassInstanceDecl(d *ast.VarDecl, env *object.Environment) *RuntimeError {
	cls, _ := env.Get(d.Type.Name)
	class, ok := cls.(*object.Class)
	if !ok {
		return errf(d.Line, d.Col, "%q is not a ship", d.Type.Name)
	}
	inst := &object.Instance{Class: class, Fields: map[string]object.Object{}}
	for _, f := range class.Decl.Fields {
		inst.Fields[f.Name] = zeroValue(f.Type)
	}
	if class.Decl.Constructor != nil {
		args := make([]object.Object, len(d.CtorArgs))
		for k, a := range d.CtorArgs {
			v, err := i.eval(a, env)
			if err != nil {
				return err
			}
			args[k] = v
		}
		if _, err := i.callFunction(class.Decl.Constructor, args, class.Env, inst, d.Line, d.Col); err != nil {
			return err
		}
	} else if len(d.CtorArgs) > 0 {
		return errf(d.Line, d.Col, "ship %q has no beginsail constructor", class.Decl.Name)
	}
	env.Define(d.Name, inst)
	return nil
}

func (i *Interpreter) execAssign(a *ast.AssignStmt, env *object.Environment) *RuntimeError {
	val, err := i.eval(a.Value, env)
	if err != nil {
		return err
	}
	switch t := a.Target.(type) {
	case *ast.Ident:
		if !env.Set(t.Name, val) {
			return errf(a.Line, a.Col, "assignment to undefined %q", t.Name)
		}
		return nil
	case *ast.IndexExpr:
		container, err := i.eval(t.Target, env)
		if err != nil {
			return err
		}
		arr, ok := container.(*object.Array)
		if !ok {
			return errf(a.Line, a.Col, "cannot index into %s", container.Type())
		}
		idx, err := i.eval(t.Index, env)
		if err != nil {
			return err
		}
		di, ok := idx.(*object.Doubloon)
		if !ok {
			return errf(a.Line, a.Col, "array index must be doubloon, got %s", idx.Type())
		}
		if di.Value < 0 || di.Value >= int64(len(arr.Elements)) {
			return errf(a.Line, a.Col, "index %d out of range [0, %d)", di.Value, len(arr.Elements))
		}
		// Honor the array's declared element type. Arrays produced by an
		// untyped literal (e.g. a value returned from a function) have an
		// empty ElemType and are skipped.
		if arr.ElemType.Name != "" || arr.ElemType.Element != nil {
			if err := checkType(arr.ElemType, val, a.Line, a.Col); err != nil {
				return err
			}
		}
		arr.Elements[di.Value] = val
		return nil
	case *ast.MemberAccess:
		recv, err := i.eval(t.Target, env)
		if err != nil {
			return err
		}
		inst, ok := recv.(*object.Instance)
		if !ok {
			return errf(a.Line, a.Col, "cannot set field on %s", recv.Type())
		}
		if _, ok := inst.Fields[t.Name]; !ok {
			return errf(a.Line, a.Col, "ship %q has no field %q", inst.Class.Decl.Name, t.Name)
		}
		inst.Fields[t.Name] = val
		return nil
	}
	return errf(a.Line, a.Col, "invalid assignment target")
}

func (i *Interpreter) execIf(n *ast.IfStmt, env *object.Environment) (object.Object, *RuntimeError) {
	cond, err := i.eval(n.Cond, env)
	if err != nil {
		return nil, err
	}
	b, ok := cond.(*object.Rum)
	if !ok {
		return nil, errf(n.Line, n.Col, "avast condition must be rum, got %s", cond.Type())
	}
	if b.Value {
		return i.execBlock(n.Then, object.NewEnclosedEnvironment(env))
	}
	if n.Else != nil {
		return i.execBlock(n.Else, object.NewEnclosedEnvironment(env))
	}
	return nil, nil
}

func (i *Interpreter) execWhile(n *ast.WhileStmt, env *object.Environment) (object.Object, *RuntimeError) {
	for {
		cond, err := i.eval(n.Cond, env)
		if err != nil {
			return nil, err
		}
		b, ok := cond.(*object.Rum)
		if !ok {
			return nil, errf(n.Line, n.Col, "while condition must be rum, got %s", cond.Type())
		}
		if !b.Value {
			return nil, nil
		}
		v, err := i.execBlock(n.Body, object.NewEnclosedEnvironment(env))
		if err != nil {
			return nil, err
		}
		if rv, ok := v.(*object.ReturnValue); ok {
			return rv, nil
		}
	}
}

func (i *Interpreter) execFor(n *ast.ForStmt, env *object.Environment) (object.Object, *RuntimeError) {
	loop := object.NewEnclosedEnvironment(env)
	if n.Init != nil {
		if _, err := i.execStmt(n.Init, loop); err != nil {
			return nil, err
		}
	}
	for {
		cond, err := i.eval(n.Cond, loop)
		if err != nil {
			return nil, err
		}
		b, ok := cond.(*object.Rum)
		if !ok {
			return nil, errf(n.Line, n.Col, "sail condition must be rum, got %s", cond.Type())
		}
		if !b.Value {
			return nil, nil
		}
		v, err := i.execBlock(n.Body, object.NewEnclosedEnvironment(loop))
		if err != nil {
			return nil, err
		}
		if rv, ok := v.(*object.ReturnValue); ok {
			return rv, nil
		}
		if n.Step != nil {
			if _, err := i.execStmt(n.Step, loop); err != nil {
				return nil, err
			}
		}
	}
}

func (i *Interpreter) execPrint(n *ast.PrintStmt, env *object.Environment) *RuntimeError {
	var sb strings.Builder
	for _, a := range n.Args {
		v, err := i.eval(a, env)
		if err != nil {
			return err
		}
		sb.WriteString(v.Inspect())
	}
	fmt.Fprintln(i.out, sb.String())
	return nil
}

func (i *Interpreter) execRead(n *ast.ReadStmt, env *object.Environment) *RuntimeError {
	tok, err := readToken(i.in)
	if err != nil {
		return errf(n.Line, n.Col, "ayeCaptain: %v", err)
	}
	val, rerr := parseInput(tok, n.Type, n.Line, n.Col)
	if rerr != nil {
		return rerr
	}
	env.Define(n.Name, val)
	return nil
}

func readToken(r *bufio.Reader) (string, error) {
	var b strings.Builder
	// skip leading whitespace
	for {
		ch, _, err := r.ReadRune()
		if err != nil {
			return "", err
		}
		if ch != ' ' && ch != '\t' && ch != '\r' && ch != '\n' {
			b.WriteRune(ch)
			break
		}
	}
	for {
		ch, _, err := r.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			break
		}
		b.WriteRune(ch)
	}
	return b.String(), nil
}

func parseInput(s string, typ ast.TypeTag, line, col int) (object.Object, *RuntimeError) {
	switch typ.Name {
	case "doubloon":
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, errf(line, col, "expected doubloon, got %q", s)
		}
		return &object.Doubloon{Value: v}, nil
	case "piecesOfEight":
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, errf(line, col, "expected piecesOfEight, got %q", s)
		}
		return &object.PiecesOfEight{Value: v}, nil
	case "scroll":
		return &object.Scroll{Value: s}, nil
	case "buccaneer":
		if len(s) == 0 {
			return nil, errf(line, col, "expected buccaneer, got empty input")
		}
		runes := []rune(s)
		return &object.Buccaneer{Value: runes[0]}, nil
	case "rum":
		switch s {
		case "aye":
			return &object.Rum{Value: true}, nil
		case "nay":
			return &object.Rum{Value: false}, nil
		}
		return nil, errf(line, col, "expected rum (aye|nay), got %q", s)
	}
	return nil, errf(line, col, "ayeCaptain not supported for type %s", typ)
}

// ---- expressions ----

func (i *Interpreter) eval(e ast.Expression, env *object.Environment) (object.Object, *RuntimeError) {
	switch n := e.(type) {
	case *ast.IntLit:
		return &object.Doubloon{Value: n.Value}, nil
	case *ast.FloatLit:
		return &object.PiecesOfEight{Value: n.Value}, nil
	case *ast.StringLit:
		return &object.Scroll{Value: n.Value}, nil
	case *ast.CharLit:
		return &object.Buccaneer{Value: n.Value}, nil
	case *ast.BoolLit:
		return &object.Rum{Value: n.Value}, nil
	case *ast.Ident:
		if v, ok := env.Get(n.Name); ok {
			return v, nil
		}
		return nil, errf(n.Line, n.Col, "undefined name %q", n.Name)
	case *ast.UnaryExpr:
		return i.evalUnary(n, env)
	case *ast.BinaryExpr:
		return i.evalBinary(n, env)
	case *ast.CallExpr:
		return i.evalCall(n, env)
	case *ast.IndexExpr:
		return i.evalIndex(n, env)
	case *ast.MemberAccess:
		return i.evalMember(n, env)
	case *ast.ArrayLit:
		return i.evalArrayLit(n, env)
	}
	line, col := e.Pos()
	return nil, errf(line, col, "unknown expression %T", e)
}

func (i *Interpreter) evalUnary(n *ast.UnaryExpr, env *object.Environment) (object.Object, *RuntimeError) {
	v, err := i.eval(n.Right, env)
	if err != nil {
		return nil, err
	}
	switch n.Op {
	case "-":
		switch x := v.(type) {
		case *object.Doubloon:
			return &object.Doubloon{Value: -x.Value}, nil
		case *object.PiecesOfEight:
			return &object.PiecesOfEight{Value: -x.Value}, nil
		}
		return nil, errf(n.Line, n.Col, "cannot negate %s", v.Type())
	case "!":
		b, ok := v.(*object.Rum)
		if !ok {
			return nil, errf(n.Line, n.Col, "! expects rum, got %s", v.Type())
		}
		return &object.Rum{Value: !b.Value}, nil
	}
	return nil, errf(n.Line, n.Col, "unknown unary op %q", n.Op)
}

func (i *Interpreter) evalBinary(n *ast.BinaryExpr, env *object.Environment) (object.Object, *RuntimeError) {
	// Short-circuit logicals.
	if n.Op == "&&" || n.Op == "||" {
		left, err := i.eval(n.Left, env)
		if err != nil {
			return nil, err
		}
		lb, ok := left.(*object.Rum)
		if !ok {
			return nil, errf(n.Line, n.Col, "%s expects rum, got %s", n.Op, left.Type())
		}
		if n.Op == "&&" && !lb.Value {
			return &object.Rum{Value: false}, nil
		}
		if n.Op == "||" && lb.Value {
			return &object.Rum{Value: true}, nil
		}
		right, err := i.eval(n.Right, env)
		if err != nil {
			return nil, err
		}
		rb, ok := right.(*object.Rum)
		if !ok {
			return nil, errf(n.Line, n.Col, "%s expects rum, got %s", n.Op, right.Type())
		}
		return &object.Rum{Value: rb.Value}, nil
	}

	left, err := i.eval(n.Left, env)
	if err != nil {
		return nil, err
	}
	right, err := i.eval(n.Right, env)
	if err != nil {
		return nil, err
	}

	// scroll concatenation
	if n.Op == "+" {
		if ls, ok := left.(*object.Scroll); ok {
			return &object.Scroll{Value: ls.Value + scrollify(right)}, nil
		}
		if rs, ok := right.(*object.Scroll); ok {
			return &object.Scroll{Value: scrollify(left) + rs.Value}, nil
		}
	}

	// Numeric ops with int/float promotion.
	if isNumeric(left) && isNumeric(right) {
		if _, lf := left.(*object.PiecesOfEight); lf {
			return numFloat(n.Op, asFloat(left), asFloat(right), n.Line, n.Col)
		}
		if _, rf := right.(*object.PiecesOfEight); rf {
			return numFloat(n.Op, asFloat(left), asFloat(right), n.Line, n.Col)
		}
		return numInt(n.Op, left.(*object.Doubloon).Value, right.(*object.Doubloon).Value, n.Line, n.Col)
	}

	// Equality on any matching primitive types.
	if n.Op == "==" || n.Op == "!=" {
		eq := primitiveEq(left, right)
		if n.Op == "!=" {
			eq = !eq
		}
		return &object.Rum{Value: eq}, nil
	}
	return nil, errf(n.Line, n.Col, "operator %s not defined for %s and %s", n.Op, left.Type(), right.Type())
}

func numInt(op string, a, b int64, line, col int) (object.Object, *RuntimeError) {
	switch op {
	case "+":
		return &object.Doubloon{Value: a + b}, nil
	case "-":
		return &object.Doubloon{Value: a - b}, nil
	case "*":
		return &object.Doubloon{Value: a * b}, nil
	case "/":
		if b == 0 {
			return nil, errf(line, col, "division by zero")
		}
		return &object.Doubloon{Value: a / b}, nil
	case "%":
		if b == 0 {
			return nil, errf(line, col, "modulo by zero")
		}
		return &object.Doubloon{Value: a % b}, nil
	case "<":
		return &object.Rum{Value: a < b}, nil
	case "<=":
		return &object.Rum{Value: a <= b}, nil
	case ">":
		return &object.Rum{Value: a > b}, nil
	case ">=":
		return &object.Rum{Value: a >= b}, nil
	case "==":
		return &object.Rum{Value: a == b}, nil
	case "!=":
		return &object.Rum{Value: a != b}, nil
	}
	return nil, errf(line, col, "bad int op %q", op)
}

func numFloat(op string, a, b float64, line, col int) (object.Object, *RuntimeError) {
	switch op {
	case "+":
		return &object.PiecesOfEight{Value: a + b}, nil
	case "-":
		return &object.PiecesOfEight{Value: a - b}, nil
	case "*":
		return &object.PiecesOfEight{Value: a * b}, nil
	case "/":
		if b == 0 {
			return nil, errf(line, col, "division by zero")
		}
		return &object.PiecesOfEight{Value: a / b}, nil
	case "<":
		return &object.Rum{Value: a < b}, nil
	case "<=":
		return &object.Rum{Value: a <= b}, nil
	case ">":
		return &object.Rum{Value: a > b}, nil
	case ">=":
		return &object.Rum{Value: a >= b}, nil
	case "==":
		return &object.Rum{Value: a == b}, nil
	case "!=":
		return &object.Rum{Value: a != b}, nil
	}
	return nil, errf(line, col, "bad float op %q", op)
}

func primitiveEq(a, b object.Object) bool {
	if a.Type() != b.Type() {
		return false
	}
	switch x := a.(type) {
	case *object.Doubloon:
		return x.Value == b.(*object.Doubloon).Value
	case *object.PiecesOfEight:
		return x.Value == b.(*object.PiecesOfEight).Value
	case *object.Scroll:
		return x.Value == b.(*object.Scroll).Value
	case *object.Buccaneer:
		return x.Value == b.(*object.Buccaneer).Value
	case *object.Rum:
		return x.Value == b.(*object.Rum).Value
	}
	return false
}

func (i *Interpreter) evalCall(n *ast.CallExpr, env *object.Environment) (object.Object, *RuntimeError) {
	switch callee := n.Callee.(type) {
	case *ast.MemberAccess:
		// Method call.
		recv, err := i.eval(callee.Target, env)
		if err != nil {
			return nil, err
		}
		inst, ok := recv.(*object.Instance)
		if !ok {
			return nil, errf(n.Line, n.Col, "method call on non-ship %s", recv.Type())
		}
		method, ok := inst.Class.Methods[callee.Name]
		if !ok {
			return nil, errf(n.Line, n.Col, "ship %q has no method %q", inst.Class.Decl.Name, callee.Name)
		}
		args, err := i.evalArgs(n.Args, env)
		if err != nil {
			return nil, err
		}
		return i.callFunction(method, args, inst.Class.Env, inst, n.Line, n.Col)
	case *ast.Ident:
		// Could be: function call, or "len" pseudo-builtin.
		if callee.Name == "len" {
			if len(n.Args) != 1 {
				return nil, errf(n.Line, n.Col, "len expects 1 argument")
			}
			v, err := i.eval(n.Args[0], env)
			if err != nil {
				return nil, err
			}
			switch x := v.(type) {
			case *object.Array:
				return &object.Doubloon{Value: int64(len(x.Elements))}, nil
			case *object.Scroll:
				return &object.Doubloon{Value: int64(len([]rune(x.Value)))}, nil
			}
			return nil, errf(n.Line, n.Col, "len: unsupported type %s", v.Type())
		}
		fn, ok := env.Get(callee.Name)
		if !ok {
			return nil, errf(n.Line, n.Col, "undefined function %q", callee.Name)
		}
		args, err := i.evalArgs(n.Args, env)
		if err != nil {
			return nil, err
		}
		switch f := fn.(type) {
		case *object.Function:
			return i.callFunction(f.Decl, args, f.Env, f.Receiver, n.Line, n.Col)
		case *object.Class:
			// Allow Foo(args) — same as `Foo tmp(args);` returning the instance.
			inst := &object.Instance{Class: f, Fields: map[string]object.Object{}}
			for _, fd := range f.Decl.Fields {
				inst.Fields[fd.Name] = zeroValue(fd.Type)
			}
			if f.Decl.Constructor != nil {
				if _, err := i.callFunction(f.Decl.Constructor, args, f.Env, inst, n.Line, n.Col); err != nil {
					return nil, err
				}
			}
			return inst, nil
		}
		return nil, errf(n.Line, n.Col, "not callable: %s", fn.Type())
	}
	return nil, errf(n.Line, n.Col, "unsupported callee")
}

func (i *Interpreter) evalArgs(args []ast.Expression, env *object.Environment) ([]object.Object, *RuntimeError) {
	out := make([]object.Object, len(args))
	for k, a := range args {
		v, err := i.eval(a, env)
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

func (i *Interpreter) callFunction(fn *ast.FuncDecl, args []object.Object, defEnv *object.Environment, recv *object.Instance, line, col int) (object.Object, *RuntimeError) {
	if len(args) != len(fn.Params) {
		return nil, errf(line, col, "%s expects %d args, got %d", fn.Name, len(fn.Params), len(args))
	}
	callEnv := object.NewEnclosedEnvironment(defEnv)
	if recv != nil {
		// Expose instance fields as local bindings; writes go through methodWriteback below.
		for k, v := range recv.Fields {
			callEnv.Define(k, v)
		}
		// Make methods callable by bare name within the body.
		for name, mdecl := range recv.Class.Methods {
			callEnv.Define(name, &object.Function{Decl: mdecl, Env: recv.Class.Env, Receiver: recv})
		}
		// Expose `this` as the instance.
		callEnv.Define("this", recv)
	}
	for k, p := range fn.Params {
		if err := checkType(p.Type, args[k], line, col); err != nil {
			return nil, err
		}
		callEnv.Define(p.Name, args[k])
	}
	v, err := i.execBlock(fn.Body, callEnv)
	if err != nil {
		return nil, err
	}
	// Sync field writes back to the instance.
	if recv != nil {
		for name := range recv.Fields {
			if updated, ok := callEnv.Get(name); ok {
				recv.Fields[name] = updated
			}
		}
	}
	if rv, ok := v.(*object.ReturnValue); ok {
		if !fn.ReturnType.IsVoid() {
			if err := checkType(fn.ReturnType, rv.Value, line, col); err != nil {
				return nil, err
			}
		}
		return rv.Value, nil
	}
	if !fn.ReturnType.IsVoid() && fn.Name != "beginsail" {
		return nil, errf(line, col, "%s did not return a value", fn.Name)
	}
	return object.Void{}, nil
}

func (i *Interpreter) evalIndex(n *ast.IndexExpr, env *object.Environment) (object.Object, *RuntimeError) {
	target, err := i.eval(n.Target, env)
	if err != nil {
		return nil, err
	}
	idx, err := i.eval(n.Index, env)
	if err != nil {
		return nil, err
	}
	di, ok := idx.(*object.Doubloon)
	if !ok {
		return nil, errf(n.Line, n.Col, "index must be doubloon, got %s", idx.Type())
	}
	switch x := target.(type) {
	case *object.Array:
		if di.Value < 0 || di.Value >= int64(len(x.Elements)) {
			return nil, errf(n.Line, n.Col, "index %d out of range [0, %d)", di.Value, len(x.Elements))
		}
		return x.Elements[di.Value], nil
	case *object.Scroll:
		runes := []rune(x.Value)
		if di.Value < 0 || di.Value >= int64(len(runes)) {
			return nil, errf(n.Line, n.Col, "index %d out of range [0, %d)", di.Value, len(runes))
		}
		return &object.Buccaneer{Value: runes[di.Value]}, nil
	}
	return nil, errf(n.Line, n.Col, "cannot index %s", target.Type())
}

func (i *Interpreter) evalMember(n *ast.MemberAccess, env *object.Environment) (object.Object, *RuntimeError) {
	target, err := i.eval(n.Target, env)
	if err != nil {
		return nil, err
	}
	if inst, ok := target.(*object.Instance); ok {
		if v, ok := inst.Fields[n.Name]; ok {
			return v, nil
		}
		if m, ok := inst.Class.Methods[n.Name]; ok {
			return &object.Function{Decl: m, Env: inst.Class.Env, Receiver: inst}, nil
		}
		return nil, errf(n.Line, n.Col, "ship %q has no member %q", inst.Class.Decl.Name, n.Name)
	}
	return nil, errf(n.Line, n.Col, "cannot access member on %s", target.Type())
}

func (i *Interpreter) evalArrayLit(n *ast.ArrayLit, env *object.Environment) (object.Object, *RuntimeError) {
	elems := make([]object.Object, len(n.Elements))
	for k, e := range n.Elements {
		v, err := i.eval(e, env)
		if err != nil {
			return nil, err
		}
		elems[k] = v
	}
	return &object.Array{Elements: elems}, nil
}

// ---- helpers ----

func isClassType(t ast.TypeTag, env *object.Environment) bool {
	if t.Element != nil {
		return false
	}
	if v, ok := env.Get(t.Name); ok {
		_, isClass := v.(*object.Class)
		return isClass
	}
	return false
}

func zeroValue(t ast.TypeTag) object.Object {
	if t.Element != nil {
		return &object.Array{ElemType: *t.Element, Elements: nil}
	}
	switch t.Name {
	case "doubloon":
		return &object.Doubloon{Value: 0}
	case "piecesOfEight":
		return &object.PiecesOfEight{Value: 0}
	case "scroll":
		return &object.Scroll{Value: ""}
	case "buccaneer":
		return &object.Buccaneer{Value: 0}
	case "rum":
		return &object.Rum{Value: false}
	}
	return object.Void{}
}

func checkType(t ast.TypeTag, v object.Object, line, col int) *RuntimeError {
	if t.Element != nil {
		if a, ok := v.(*object.Array); ok {
			a.ElemType = *t.Element
			for _, e := range a.Elements {
				if !objectMatchesType(*t.Element, e) {
					return errf(line, col, "array element type %s mismatch: got %s", t.Element, e.Type())
				}
			}
			return nil
		}
		return errf(line, col, "expected %s, got %s", t, v.Type())
	}
	if t.Name == "" {
		return nil
	}
	if !objectMatchesType(t, v) {
		return errf(line, col, "expected %s, got %s", t, v.Type())
	}
	return nil
}

func objectMatchesType(t ast.TypeTag, v object.Object) bool {
	if t.Element != nil {
		_, ok := v.(*object.Array)
		return ok
	}
	switch t.Name {
	case "doubloon":
		_, ok := v.(*object.Doubloon)
		return ok
	case "piecesOfEight":
		if _, ok := v.(*object.PiecesOfEight); ok {
			return true
		}
		_, ok := v.(*object.Doubloon) // promote int → float
		return ok
	case "scroll":
		_, ok := v.(*object.Scroll)
		return ok
	case "buccaneer":
		_, ok := v.(*object.Buccaneer)
		return ok
	case "rum":
		_, ok := v.(*object.Rum)
		return ok
	case "void":
		_, ok := v.(object.Void)
		return ok
	}
	// Class types: name must match.
	if inst, ok := v.(*object.Instance); ok {
		return inst.Class.Decl.Name == t.Name
	}
	return false
}

func isNumeric(v object.Object) bool {
	switch v.(type) {
	case *object.Doubloon, *object.PiecesOfEight:
		return true
	}
	return false
}

func asFloat(v object.Object) float64 {
	switch x := v.(type) {
	case *object.Doubloon:
		return float64(x.Value)
	case *object.PiecesOfEight:
		return x.Value
	}
	return 0
}

func scrollify(v object.Object) string { return v.Inspect() }
