package formula

import (
	"strings"

	"github.com/shopspring/decimal"
)

func NumberValue(s string) (Value, error) {
	d, err := decimal.NewFromString(
		s,
	)
	if err != nil {
		return Value{}, err
	}

	return NewDecimal(d), nil
}

func ParseLiteral(s string) (Value, error) {
	s = strings.TrimSpace(s)

	// 空セル
	if s == "" {
		return NumberValue("0")
	}

	// decimal
	if _, err := decimal.NewFromString(s); err == nil {
		return NumberValue(s)
	}

	// bool
	switch strings.ToUpper(s) {
	case "TRUE":
		return NewBool(true), nil
	case "FALSE":
		return NewBool(false), nil
	}

	// string
	return NewString(s), nil
}

// --------------------

func NewDecimal(d decimal.Decimal) Value {
	return Value{
		Kind:    KindDecimal,
		Decimal: d,
	}
}

func NewString(s string) Value {
	return Value{
		Kind:   KindString,
		String: s,
	}
}

func NewBool(b bool) Value {
	return Value{
		Kind: KindBool,
		Bool: b,
	}
}

func NewError(err error) Value {
	return Value{
		Kind: KindError,
		Err:  err,
	}
}

// -------------

// toColumnName は列インデックスを "A", "B", ... "Z", "AA" 形式に変換します
func ToColumnName(index int) string {
	name := ""
	for index >= 0 {
		name = string(rune('A'+index%26)) + name
		index = (index / 26) - 1
	}
	return name
}
