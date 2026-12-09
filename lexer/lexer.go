package lexer

import (
	"strings"

	"github.com/BobdaProgrammer/bolt/token"
)

type Comment struct {
	StartLine, EndLine, StartCol int
	Message                      string
}

type Lexer struct {
	input        string
	comments     []Comment
	position     int
	readPosition int
	ch           byte
	line         int
	column       int
}

func (l *Lexer) Comments() []Comment {
	return l.comments
}

func New(input string) *Lexer {
	l := &Lexer{
		input:    input,
		line:     1,
		column:   -1,
		comments: []Comment{},
	}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}

	l.position = l.readPosition
	l.readPosition += 1
	l.column += 1
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token
	comment := Comment{StartLine: -1, StartCol: -1, EndLine: -1, Message: ""}
	wasComment := false
	letterOrDigit := false
Outer:
	wasNewline := l.skipWhitespace()
	// if there was a whitespace between two comments then seperate them
	if wasNewline && wasComment {
		l.comments = append(l.comments, comment)
		comment = Comment{StartLine: -1, StartCol: -1, EndLine: -1, Message: ""}
	}

	switch l.ch {
	case '%':
		tok = l.newToken(token.MODULO, l.ch)
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.EQ, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.ASSIGN, l.ch)
		}
	case '+':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.PLUSASSIGN, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.PLUS, l.ch)
		}
	case '-':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.MINUSASSIGN, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.MINUS, l.ch)
		}
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.NOT_EQ, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.BANG, l.ch)
		}
	case '&':
		if l.peekChar() == '&' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.AND, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.REFERENCE, l.ch)
		}
	case '|':
		if l.peekChar() == '|' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.OR, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.ILLEGAL, l.ch)
		}
	case '[':
		tok = l.newToken(token.LBRACKET, l.ch)
	case ']':
		tok = l.newToken(token.RBRACKET, l.ch)
	case ':':
		tok = l.newToken(token.COLON, l.ch)
	case '.':
		if l.peekChar() == '.' {
			l.readChar()
			if l.peekChar() == '.' {
				l.readChar()
				tok = token.Token{Type: token.ELLIPSIS, Literal: "...", Line: l.line, Column: l.column}
			} else {
				tok = token.Token{Type: token.ILLEGAL, Literal: ".." + string(l.peekChar()), Line: l.line, Column: l.column}
			}
		} else {
			tok = l.newToken(token.DOT, l.ch)
		}
	case '"', '\'', '`':
		tok.Type = token.STRING
		lit, valid := l.readString(l.ch)
		if !valid {
			tok.Type = token.UNTERMINATEDSTRING
			tok.Literal = ""
		} else {
			tok.Literal = lit
		}
		tok.Line = l.line
		tok.Column = l.column
	case '/':
		if l.peekChar() == '/' {
			l.skipComment(&comment)
			wasComment = true
			goto Outer
		} else if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.DIVASSIGN, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.SLASH, l.ch)
		}
	case '*':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.MULTASSIGN, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.ASTERISK, l.ch)
		}
	case '<':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.LTEQ, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.LT, l.ch)
		}
	case '>':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.GTEQ, Literal: literal, Line: l.line, Column: l.column}
		} else {
			tok = l.newToken(token.GT, l.ch)
		}
	case ';':
		tok = l.newToken(token.SEMICOLON, l.ch)
	case ',':
		tok = l.newToken(token.COMMA, l.ch)
	case '{':
		tok = l.newToken(token.LBRACE, l.ch)
	case '}':
		tok = l.newToken(token.RBRACE, l.ch)
	case '(':
		tok = l.newToken(token.LPAREN, l.ch)
	case ')':
		tok = l.newToken(token.RPAREN, l.ch)
	case 0:
		tok.Literal = ""
		tok.Line = l.line
		tok.Column = l.column
		tok.Type = token.EOF
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdent(tok.Literal)
			tok.Line = l.line
			tok.Column = l.column
			letterOrDigit = true
		} else if isDigit(l.ch) {
			tok.Type = token.INT
			tok.Line = l.line
			tok.Column = l.column
			tok.Literal = l.readNumber()
			if strings.Contains(tok.Literal, ".") {
				tok.Type = token.FLOAT
			}
			letterOrDigit = true
		} else {
			tok = l.newToken(token.ILLEGAL, l.ch)
		}
	}

	if wasComment {
		l.comments = append(l.comments, comment)
	}

	if !letterOrDigit {
		l.readChar()
	}
	return tok

}

func (l *Lexer) readString(strChar byte) (string, bool) {
	str := ""

	for {
		l.readChar()

		if l.ch == strChar {
			break
		}

		if l.ch == 0 {
			return "", false
		}

		if l.ch == '\\' {
			l.readChar()

			switch l.ch {
			case 'n':
				str += "\n"
			case 't':
				str += "\t"
			case 'r':
				str += "\r"
			case '\\':
				str += "\\"
			case '"':
				str += "\""
			default:
				// Either error or preserve the escape
				str += "\\" + string(rune(l.ch))
			}

			continue
		}

		if l.ch == '\n' {
			l.line++
			l.column = -1
		}

		str += string(rune(l.ch))
	}

	return str, true
}

func (l *Lexer) readNumber() string {
	position := l.position
	for isDigit(l.ch) || l.ch == '.' {
		l.readChar()
	}
	return l.input[position:l.position]
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

// skipComment will get the data of a comment and add it on to previous comments if there is previous (comment block) otherwise it will create a new comment
func (l *Lexer) skipComment(comment *Comment) {
	if comment.StartLine == -1 {
		comment.StartLine = l.line
	}
	if comment.StartCol == -1 {
		comment.StartCol = l.column
	}
	message := ""
	if comment.Message != "" {
		message = comment.Message + "\n"
	}
	// Skip the second /
	l.readChar()
	for l.ch != '\n' && l.ch != 0 {
		l.readChar()
		if l.ch != '\n' && l.ch != 0 {
			message += string(l.ch)
		}
	}
	message = strings.Trim(message, " ")
	comment.EndLine = l.line
	comment.Message = message
}

func (l *Lexer) skipWhitespace() bool {
	res := false
	if l.ch == '\n' {
		res = true
	}
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		if l.ch == '\n' {
			l.line++
			l.column = -1
		}
		l.readChar()
	}
	return res
}

func (l *Lexer) peekChar() byte {
	if l.readPosition < len(l.input) {
		return l.input[l.readPosition]
	}
	return 0
}

func (l *Lexer) newToken(tokenType token.TokenType, ch byte) token.Token {
	return token.Token{
		Type:    tokenType,
		Literal: string(ch),
		Line:    l.line,
		Column:  l.column,
	}
}

func isLetter(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ch == '_'
}

func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}
