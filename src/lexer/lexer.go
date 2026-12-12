package lexer

import "velocity/src/token"

type Lexer struct {
	input string // current input
	pos   int    // current position
	ch    byte   // current character
}

func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.pos >= len(l.input) { // end of input
		l.ch = 0
	} else {
		l.ch = l.input[l.pos]
	}

	l.pos++ // keep moving while is end
}

func (l *Lexer) NextToken() token.Token {
	l.skipWhitespace()
	var tok token.Token

	switch l.ch {
	case '=': // assignment
		tok = token.Token{Type: token.ASSIGN, Literal: "="}

	case '+': // addition
		tok = token.Token{Type: token.PLUS, Literal: "+"}

	case '-': // subtraction
		tok = token.Token{Type: token.MINUS, Literal: "-"}

	case '*': // multiplication
		tok = token.Token{Type: token.STAR, Literal: "*"}

	case '/': // division
		tok = token.Token{Type: token.SLASH, Literal: "/"}

	case '(': // left parenthesis
		tok = token.Token{Type: token.LPAREN, Literal: "("}

	case ')': // right parenthesis
		tok = token.Token{Type: token.RPAREN, Literal: ")"}

	case 0: // end of input
		tok = token.Token{Type: token.EOF, Literal: ""}

	default: // unknown character
		if isLetter(l.ch) {
			lit := l.readIdent()
			return token.Token{Type: token.LookUpIdent(lit), Literal: lit}
		} else if isDigit(l.ch) {
			return token.Token{Type: token.INT, Literal: l.readNumber()}
		}
		tok = token.Token{Type: token.ILLEGAL, Literal: string(l.ch)}
	}

	l.readChar()
	return tok
}

// remove the white spaces
func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

// read a whole word and return as a string
func (l *Lexer) readIdent() string {
	start := l.pos - 1   // index where the word start
	for isLetter(l.ch) { // keep moving while it is a letter
		l.readChar()
	}
	return l.input[start : l.pos-1]
}

// read a number and return as a string
func (l *Lexer) readNumber() string {
	start := l.pos - 1  // index where the number start
	for isDigit(l.ch) { // keep moving while it is a number
		l.readChar()
	}
	return l.input[start : l.pos-1]
}

// check is character letter or not
func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

// check is character digit or not
func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
