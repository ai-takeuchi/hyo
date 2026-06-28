package formula

import (
	"github.com/shopspring/decimal"
)

type Kind int

const (
	KindNull Kind = iota
	KindDecimal
	KindString
	KindBool
	KindError
)

type Value struct {
	Kind Kind

	Decimal decimal.Decimal
	String  string
	Bool    bool

	Err error
}

func (v Value) ToString() string {
	switch v.Kind {
	case KindDecimal:
		return v.Decimal.String()
	case KindString:
		return v.String
	case KindBool:
		if v.Bool {
			return "TRUE"
		}
		return "FALSE"
	case KindError:
		if v.Err != nil {
			return "#ERROR"
		}
	}
	return ""
}
