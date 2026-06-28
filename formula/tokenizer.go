package formula

import "unicode"

// number は string のまま保持
// float 禁止

type Tokenizer struct {
	input []rune
	pos   int
}

func NewTokenizer(s string) *Tokenizer {
	return &Tokenizer{
		input: []rune(s),
	}
}

// helpers

func (t *Tokenizer) current() rune {
	if t.pos >= len(t.input) {
		return 0
	}
	return t.input[t.pos]
}

func (t *Tokenizer) advance() {
	t.pos++
}

func (t *Tokenizer) skipSpaces() {
	for unicode.IsSpace(t.current()) {
		t.advance()
	}
}

//

func (t *Tokenizer) NextToken() Token {
	t.skipSpaces()

	ch := t.current()

	switch ch {

	case 0:
		return Token{
			Type: TokenEOF,
		}

	case '+':
		t.advance()
		return Token{
			Type:    TokenPlus,
			Literal: "+",
		}

	case '-':
		t.advance()
		return Token{
			Type:    TokenMinus,
			Literal: "-",
		}

	case '*':
		t.advance()
		return Token{
			Type:    TokenMul,
			Literal: "*",
		}

	case '/':
		t.advance()
		return Token{
			Type:    TokenDiv,
			Literal: "/",
		}

	case '(':
		t.advance()
		return Token{
			Type:    TokenLParen,
			Literal: "(",
		}

	case ')':
		t.advance()
		return Token{
			Type:    TokenRParen,
			Literal: ")",
		}

	case ',':
		t.advance()
		return Token{
			Type:    TokenComma,
			Literal: ",",
		}

	case ':':
		t.advance()
		return Token{
			Type:    TokenColon,
			Literal: ":",
		}

	case '"':
		return t.readString()
	}

	if unicode.IsDigit(ch) {
		return t.readNumber()
	}

	if unicode.IsLetter(ch) {
		return t.readIdentifier()
	}

	t.advance()

	return Token{
		Type: TokenEOF,
	}
}

// float parse 禁止

func (t *Tokenizer) readNumber() Token {
	start := t.pos

	dot := false

	for {
		ch := t.current()

		if unicode.IsDigit(ch) {
			t.advance()
			continue
		}

		if ch == '.' && !dot {
			dot = true
			t.advance()
			continue
		}

		break
	}

	return Token{
		Type: TokenNumber,
		Literal: string(
			t.input[start:t.pos],
		),
	}
}

// A1, SUM, TOTAL

func (t *Tokenizer) readIdentifier() Token {
	start := t.pos

	for {
		ch := t.current()

		if unicode.IsLetter(ch) ||
			unicode.IsDigit(ch) ||
			ch == '_' {
			t.advance()
			continue
		}

		break
	}

	return Token{
		Type: TokenIdentifier,
		Literal: string(
			t.input[start:t.pos],
		),
	}
}

//

func (t *Tokenizer) readString() Token {
	t.advance()

	start := t.pos

	for t.current() != '"' && t.current() != 0 {
		t.advance()
	}

	value := string(
		t.input[start:t.pos],
	)

	if t.current() == '"' {
		t.advance()
	}

	return Token{
		Type:    TokenString,
		Literal: value,
	}
}
