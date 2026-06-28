package formula

type Parser struct {
	t *Tokenizer

	curToken  Token
	peekToken Token
}

func NewParser(input string) *Parser {
	t := NewTokenizer(input)

	p := &Parser{
		t: t,
	}

	p.nextToken()
	p.nextToken()

	return p
}

// token advance

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.t.NextToken()
}

// Parse entry

func (p *Parser) Parse() Node {
	return p.parseExpression(Lowest)
}

// parseExpression

func (p *Parser) parseExpression(
	precedence int,
) Node {

	var left Node

	switch p.curToken.Type {

	case TokenNumber:
		left = p.parseNumber()

	case TokenString:
		left = p.parseString()

	case TokenIdentifier:
		left = p.parseIdentifier()

	case TokenMinus:
		left = p.parsePrefix()

	case TokenLParen:
		left = p.parseGrouped()
	}

	for p.peekToken.Type != TokenEOF &&
		precedence < p.peekPrecedence() {

		switch p.peekToken.Type {

		case TokenPlus,
			TokenMinus,
			TokenMul,
			TokenDiv,
			TokenColon:

			p.nextToken()
			left = p.parseInfix(left)

		case TokenLParen:

			p.nextToken()
			left = p.parseCall(left)

		default:
			return left
		}
	}

	return left
}

// prefix

// Number

func (p *Parser) parseNumber() Node {
	return &NumberNode{
		Value: p.curToken.Literal,
	}
}

// String

func (p *Parser) parseString() Node {
	return &StringNode{
		Value: p.curToken.Literal,
	}
}

// Identifier

func (p *Parser) parseIdentifier() Node {
	return &RefNode{
		Ref: p.curToken.Literal,
	}
}

// Prefix

func (p *Parser) parsePrefix() Node {
	op := p.curToken.Type

	p.nextToken()

	right := p.parseExpression(Prefix)

	return &UnaryNode{
		Op:   op,
		Expr: right,
	}
}

// Group

func (p *Parser) parseGrouped() Node {
	p.nextToken()

	exp := p.parseExpression(Lowest)

	if p.peekToken.Type == TokenRParen {
		p.nextToken()
	}

	return exp
}

// infix

func (p *Parser) parseInfix(
	left Node,
) Node {

	op := p.curToken.Type
	precedence := p.curPrecedence()

	p.nextToken()

	right := p.parseExpression(precedence)

	if op == TokenColon {
		l := left.(*RefNode)
		r := right.(*RefNode)

		return &RangeNode{
			Start: l.Ref,
			End:   r.Ref,
		}
	}

	return &BinaryNode{
		Op:    op,
		Left:  left,
		Right: right,
	}
}

// function call

func (p *Parser) parseCall(
	left Node,
) Node {

	ref := left.(*RefNode)

	args := []Node{}

	if p.peekToken.Type == TokenRParen {
		p.nextToken()
		return &FuncCallNode{
			Name: ref.Ref,
			Args: args,
		}
	}

	p.nextToken()

	args = append(
		args,
		p.parseExpression(Lowest),
	)

	for p.peekToken.Type == TokenComma {
		p.nextToken()
		p.nextToken()

		args = append(
			args,
			p.parseExpression(Lowest),
		)
	}

	if p.peekToken.Type == TokenRParen {
		p.nextToken()
	}

	return &FuncCallNode{
		Name: ref.Ref,
		Args: args,
	}
}

// precedence helpers

func (p *Parser) peekPrecedence() int {
	if v, ok := precedences[p.peekToken.Type]; ok {
		return v
	}
	return Lowest
}

func (p *Parser) curPrecedence() int {
	if v, ok := precedences[p.curToken.Type]; ok {
		return v
	}
	return Lowest
}
