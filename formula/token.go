package formula

type TokenType int

const (
	TokenEOF TokenType = iota

	TokenNumber
	TokenString
	TokenIdentifier

	TokenPlus
	TokenMinus
	TokenMul
	TokenDiv

	TokenLParen
	TokenRParen
	TokenComma
	TokenColon
)

type Token struct {
	Type    TokenType
	Literal string
}
