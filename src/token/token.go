package token

type Type int

const (
	ILLEGAL Type = iota // ununderstandable byte
	EOF                 // End of file

	IDENT  // identifire
	INT    // integer
	ASSIGN // equal =
	PLUS   // addition +
	MINUS  //  substraction -
	STAR   // multiplication *
	SLASH  // division /
	LPAREN // left parenthisis (
	RPAREN // right parenthisis )

	LET      // variable
	FUNCTION // function
)

type Token struct {
	Type    Type   // token type
	Literal string // main text
}

var keywords = map[string]Type{
	"let": LET,
	"fn":  FUNCTION,
}

func LookUpIdent(ident string) Type {
	// find the keywords
	switch ident {
	case "let":
		return LET
	case "fn":
		return FUNCTION
	default:
		return IDENT
	}
}
