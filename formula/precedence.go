package formula

// precedence / 優先順位

const (
	Lowest = iota
	Sum
	Product
	Prefix
	Call
	Range
)

var precedences = map[TokenType]int{
	TokenPlus:   Sum,
	TokenMinus:  Sum,
	TokenMul:    Product,
	TokenDiv:    Product,
	TokenLParen: Call,
	TokenColon:  Range,
}
