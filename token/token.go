package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

var keywords = map[string]TokenType{
	"fn":       FUNCTION,
	"let":      LET,
	"true":     TRUE,
	"false":    FALSE,
	"if":       IF,
	"else":     ELSE,
	"for":      FOR,
	"return":   RETURN,
	"range":    RANGE,
	"break":    BREAK,
	"continue": CONTINUE,
	"struct":   STRUCT,
	"new":      NEW,
	"import":   IMPORT,
	"pub":      PUB,
	"as":       AS,
	"switch":   SWITCH,
	"case":     CASE,
	"null":     NULL,
	"defer":    DEFER,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

const (
	ILLEGAL            = "ILLEGAL"
	UNTERMINATEDSTRING = "UNTERMINATEDSTRING"
	EOF                = "EOF"

	STRING = "STRING"

	// Identifiers + literals
	IDENT = "IDENT" // add, foobar, x, y, ...
	INT   = "INT"   // 1343456
	FLOAT = "FLOAT"
	// Operators
	ASSIGN      = "="
	PLUS        = "+"
	PLUSASSIGN  = "+="
	MINUSASSIGN = "-="
	MULTASSIGN  = "*="
	DIVASSIGN   = "/="
	MINUS       = "-"
	BANG        = "!"
	ELLIPSIS    = "..."
	REFERENCE   = "&"
	ASTERISK    = "*"
	MODULO      = "%"
	SLASH       = "/"
	AND         = "&&"
	OR          = "||"

	NEWLINE = "\n"

	LT   = "<"
	GT   = ">"
	LTEQ = "<="
	GTEQ = ">="

	EQ     = "=="
	NOT_EQ = "!="

	// Delimiters
	COMMA     = ","
	SEMICOLON = ";"
	COLON     = ":"
	DOT       = "."

	COMMENT = "//"

	LPAREN   = "("
	RPAREN   = ")"
	LBRACE   = "{"
	RBRACE   = "}"
	LBRACKET = "["
	RBRACKET = "]"

	// Keywords
	NULL     = "NULL"
	FUNCTION = "FUNCTION"
	SWITCH   = "SWITCH"
	CASE     = "case"
	LET      = "LET"
	TRUE     = "TRUE"
	FALSE    = "FALSE"
	IF       = "IF"
	ELSE     = "ELSE"
	RETURN   = "RETURN"
	FOR      = "FOR"
	RANGE    = "RANGE"
	BREAK    = "BREAK"
	CONTINUE = "CONTINUE"
	STRUCT   = "STRUCT"
	NEW      = "NEW"
	IMPORT   = "IMPORT"
	PUB      = "PUB"
	AS       = "AS"
	DEFER    = "DEFER"
)
