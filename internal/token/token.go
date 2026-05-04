package token

type Type int

const (
	ILLEGAL Type = iota
	EOF

	IDENT
	INT     // 10d
	FLOAT   // 3.14p
	STRING  // "..."
	CHAR    // 'x'

	// Keywords
	CHEST
	DOUBLOON
	PIECESOFEIGHT
	SCROLL
	BUCCANEER
	RUM
	AYE
	NAY
	AVAST
	BELAY
	WHILE
	SAIL
	PARLEY
	RETURN
	AYECAPTAIN
	AHOY
	SHIP
	BEGINSAIL
	VOID

	// Punctuation
	LPAREN
	RPAREN
	LBRACE
	RBRACE
	LBRACKET
	RBRACKET
	SEMICOLON
	COMMA
	DOT

	// Operators
	ASSIGN
	PLUS
	MINUS
	STAR
	SLASH
	PERCENT
	EQ
	NEQ
	LT
	LTE
	GT
	GTE
	AND
	OR
	BANG
)

type Token struct {
	Type    Type
	Literal string
	Line    int
	Col     int
}

var keywords = map[string]Type{
	"chest":         CHEST,
	"doubloon":      DOUBLOON,
	"piecesOfEight": PIECESOFEIGHT,
	"scroll":        SCROLL,
	"buccaneer":     BUCCANEER,
	"rum":           RUM,
	"aye":           AYE,
	"nay":           NAY,
	"avast":         AVAST,
	"belay":         BELAY,
	"while":         WHILE,
	"sail":          SAIL,
	"parley":        PARLEY,
	"return":        RETURN,
	"ayeCaptain":    AYECAPTAIN,
	"ahoy":          AHOY,
	"ship":          SHIP,
	"beginsail":     BEGINSAIL,
	"void":          VOID,
}

// LookupIdent returns the token type for an identifier, mapping reserved words
// to their keyword type and falling back to IDENT.
func LookupIdent(ident string) Type {
	if t, ok := keywords[ident]; ok {
		return t
	}
	return IDENT
}

func (t Type) String() string {
	switch t {
	case ILLEGAL:
		return "ILLEGAL"
	case EOF:
		return "EOF"
	case IDENT:
		return "IDENT"
	case INT:
		return "INT"
	case FLOAT:
		return "FLOAT"
	case STRING:
		return "STRING"
	case CHAR:
		return "CHAR"
	case CHEST:
		return "chest"
	case DOUBLOON:
		return "doubloon"
	case PIECESOFEIGHT:
		return "piecesOfEight"
	case SCROLL:
		return "scroll"
	case BUCCANEER:
		return "buccaneer"
	case RUM:
		return "rum"
	case AYE:
		return "aye"
	case NAY:
		return "nay"
	case AVAST:
		return "avast"
	case BELAY:
		return "belay"
	case WHILE:
		return "while"
	case SAIL:
		return "sail"
	case PARLEY:
		return "parley"
	case RETURN:
		return "return"
	case AYECAPTAIN:
		return "ayeCaptain"
	case AHOY:
		return "ahoy"
	case SHIP:
		return "ship"
	case BEGINSAIL:
		return "beginsail"
	case VOID:
		return "void"
	case LPAREN:
		return "("
	case RPAREN:
		return ")"
	case LBRACE:
		return "{"
	case RBRACE:
		return "}"
	case LBRACKET:
		return "["
	case RBRACKET:
		return "]"
	case SEMICOLON:
		return ";"
	case COMMA:
		return ","
	case DOT:
		return "."
	case ASSIGN:
		return "="
	case PLUS:
		return "+"
	case MINUS:
		return "-"
	case STAR:
		return "*"
	case SLASH:
		return "/"
	case PERCENT:
		return "%"
	case EQ:
		return "=="
	case NEQ:
		return "!="
	case LT:
		return "<"
	case LTE:
		return "<="
	case GT:
		return ">"
	case GTE:
		return ">="
	case AND:
		return "&&"
	case OR:
		return "||"
	case BANG:
		return "!"
	}
	return "?"
}
