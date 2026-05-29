package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/amantham20/c-shanties/internal/ast"
	"github.com/amantham20/c-shanties/internal/interpreter"
	"github.com/amantham20/c-shanties/internal/lexer"
	"github.com/amantham20/c-shanties/internal/parser"
)

// version is set by the release build via -ldflags "-X main.version=...".
var version = "dev"

const usage = `shanty - the C-shanties language interpreter

Usage:
  shanty run <file.shanty>     Execute a source file
  shanty repl                  Start an interactive REPL
  shanty tokens <file>         Print the token stream
  shanty ast <file>            Print the AST
  shanty version               Print the build version
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}
	switch os.Args[1] {
	case "run":
		if len(os.Args) < 3 {
			fmt.Fprint(os.Stderr, usage)
			os.Exit(1)
		}
		os.Exit(runFile(os.Args[2]))
	case "repl":
		os.Exit(repl())
	case "tokens":
		if len(os.Args) < 3 {
			fmt.Fprint(os.Stderr, usage)
			os.Exit(1)
		}
		os.Exit(dumpTokens(os.Args[2]))
	case "ast":
		if len(os.Args) < 3 {
			fmt.Fprint(os.Stderr, usage)
			os.Exit(1)
		}
		os.Exit(dumpAST(os.Args[2]))
	case "version", "--version", "-v":
		fmt.Println(version)
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}
}

func readFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func runFile(path string) int {
	src, err := readFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	prog, ok := parseSource(src)
	if !ok {
		return 1
	}
	i := interpreter.New(os.Stdout, os.Stdin)
	if err := i.Run(prog); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func parseSource(src string) (*ast.Program, bool) {
	l := lexer.New(src)
	toks := l.Tokenize()
	if errs := l.Errors(); len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		return nil, false
	}
	p := parser.New(toks)
	prog := p.Parse()
	if errs := p.Errors(); len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		return nil, false
	}
	return prog, true
}

func dumpTokens(path string) int {
	src, err := readFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	for _, tk := range lexer.New(src).Tokenize() {
		fmt.Printf("%4d:%-3d %-14s %q\n", tk.Line, tk.Col, tk.Type, tk.Literal)
	}
	return 0
}

func dumpAST(path string) int {
	src, err := readFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	prog, ok := parseSource(src)
	if !ok {
		return 1
	}
	fmt.Print(prog.String())
	return 0
}

func repl() int {
	fmt.Println(`Ahoy! C-shanties REPL. Type ".exit" to quit.`)
	in := bufio.NewReader(os.Stdin)
	i := interpreter.New(os.Stdout, os.Stdin)
	var buf strings.Builder
	for {
		if buf.Len() == 0 {
			fmt.Print("shanty> ")
		} else {
			fmt.Print("    ... ")
		}
		line, err := in.ReadString('\n')
		if err == io.EOF {
			fmt.Println()
			return 0
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == ".exit" {
			return 0
		}
		buf.WriteString(line)
		// Heuristic: only execute when braces balance and line ends with ; or }.
		if !readyToRun(buf.String()) {
			continue
		}
		src := buf.String()
		buf.Reset()
		prog, ok := parseSource(src)
		if !ok {
			continue
		}
		if err := i.Run(prog); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func readyToRun(src string) bool {
	depth := 0
	for _, r := range src {
		switch r {
		case '{':
			depth++
		case '}':
			depth--
		}
	}
	if depth > 0 {
		return false
	}
	t := strings.TrimRight(src, " \t\r\n")
	return strings.HasSuffix(t, ";") || strings.HasSuffix(t, "}")
}
