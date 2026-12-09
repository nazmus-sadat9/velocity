package token

type Type int

const (
	ILLEGAL Type = iota // ununderstandable byte
	EOF                 // End of file

	IDENT  // identifire
	INT    // integer
	ASSIGN // =
	PLUS   // +
	MINUS  // -
	STAR   // *
	SLASH  // /
	LPAREN // (
	RPAREN// )
)

type Token struct {
	Type    Type    // token type
	Literal string  // main texts
}
