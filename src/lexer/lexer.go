package lexer

import "velocity/src/token"

type Lexer struct {
	input string  // current input
	pos   int     // current position
	ch    byte    // current character
}

func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.pos >= len(l.input) {  // end of input
		l.ch = 0
	} else {
		l.ch = l.input[l.pos]
	}

	l.pos++  // for next character
}

func (l *Lexer) NextToken() token.Token {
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
		tok = token.Token{Type: token.ILLEGAL, Literal: string(l.ch)}
	}

	l.readChar()
	return tok
}
