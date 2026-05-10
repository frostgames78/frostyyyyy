package lexer

type TokenType string

const (
	// Keywords
	REQUIRED   = "REQUIRED"
	IMPORT     = "IMPORT"
	FN         = "FN"
	LET        = "LET"
	CONST      = "CONST"
	IF         = "IF"
	ELSE       = "ELSE"
	WHILE      = "WHILE"
	RETURN     = "RETURN"
	STRUCT     = "STRUCT"
	CLASS      = "CLASS"
	SWITCH     = "SWITCH"
	CASE       = "CASE"
	DEFAULT    = "DEFAULT"
	TRUE       = "TRUE"
	FALSE      = "FALSE"
	PRINT      = "PRINT"
	MATCH      = "MATCH"
	UNDERSCORE = "_"

	// Identifiers + Literals
	IDENT  = "IDENT"
	INT    = "INT"
	FLOAT  = "FLOAT"
	STRING = "STRING"

	// Operators
	ASSIGN   = "="
	ARROW    = "=>"
	PLUS     = "+"
	MINUS    = "-"
	ASTERISK = "*"
	SLASH    = "/"
	MOD      = "%"
	INC      = "++"
	DEC      = "--"
	PLUS_EQ  = "+="
	MINUS_EQ = "-="
	MUL_EQ   = "*="
	EQ       = "=="
	NOT_EQ   = "!="
	BANG     = "!"
	LT       = "<"
	GT       = ">"
	LTE      = "<="
	GTE      = ">="
	LSHIFT   = "<<"
	RSHIFT   = ">>"
	AND      = "&&"
	OR       = "||"
	BIT_AND  = "&"
	BIT_OR   = "|"
	BIT_XOR  = "^"
	BIT_NOT  = "~"

	// Delimiters
	COMMA    = ","
	DOT      = "."
	COLON    = ":"
	LPAREN   = "("
	RPAREN   = ")"
	LBRACE   = "{"
	RBRACE   = "}"
	LBRACKET = "["
	RBRACKET = "]"

	// Special
	EOF = "EOF"
)

type Token struct {
	Type    TokenType
	Literal string
}

func LookupIdent(ident string) TokenType {
	switch ident {
	case "required":
		return REQUIRED
	case "import":
		return IMPORT
	case "fn":
		return FN
	case "let":
		return LET
	case "const":
		return CONST
	case "if":
		return IF
	case "else":
		return ELSE
	case "while":
		return WHILE
	case "return":
		return RETURN
	case "struct":
		return STRUCT
	case "class":
		return CLASS
	case "switch":
		return SWITCH
	case "case":
		return CASE
	case "default":
		return DEFAULT
	case "true":
		return TRUE
	case "false":
		return FALSE
	case "print":
		return PRINT
	case "match":
		return MATCH
	case "_":
		return UNDERSCORE
	default:
		return IDENT
	}
}