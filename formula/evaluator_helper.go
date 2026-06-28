// formula/evaluator_helper.go

package formula

import (
	"errors"
	"math"

	"github.com/shopspring/decimal"
)

func evalBinary(
	op TokenType,
	left, right Value,
) (Value, error) {

	if left.Kind != KindDecimal {
		return Value{}, errors.New("left not decimal")
	}

	if right.Kind != KindDecimal {
		return Value{}, errors.New("right not decimal")
	}

	switch op {

	case TokenPlus:
		return NewDecimal(
			left.Decimal.Add(right.Decimal),
		), nil

	case TokenMinus:
		return NewDecimal(
			left.Decimal.Sub(right.Decimal),
		), nil

	case TokenMul:
		return NewDecimal(
			left.Decimal.Mul(right.Decimal),
		), nil

	case TokenDiv:

		if right.Decimal.IsZero() {
			return Value{},
				errors.New("division by zero")
		}

		return NewDecimal(
			left.Decimal.Div(right.Decimal),
		), nil
	}

	return Value{}, errors.New("unknown operator")
}

func flattenValues(
	args []Node,
	ctx Context,
) ([]decimal.Decimal, error) {

	values := []decimal.Decimal{}

	for _, arg := range args {

		switch a := arg.(type) {

		case *RangeNode:
			vs, err := ctx.GetRange(
				a.Start,
				a.End,
			)
			if err != nil {
				return nil, err
			}

			for _, v := range vs {
				if v.Kind == KindDecimal {
					values = append(
						values,
						v.Decimal,
					)
				}
			}

		default:
			v, err := Eval(arg, ctx)
			if err != nil {
				return nil, err
			}

			if v.Kind == KindDecimal {
				values = append(
					values,
					v.Decimal,
				)
			}
		}
	}

	return values, nil
}

func evalSUM(
	args []Node,
	ctx Context,
) (Value, error) {

	values, err := flattenValues(args, ctx)
	if err != nil {
		return Value{}, err
	}

	total := decimal.Zero

	for _, v := range values {
		total = total.Add(v)
	}

	return NewDecimal(total), nil
}

func evalMIN(
	args []Node,
	ctx Context,
) (Value, error) {

	values, err := flattenValues(args, ctx)
	if err != nil {
		return Value{}, err
	}

	if len(values) == 0 {
		return Value{}, errors.New("MIN empty")
	}

	min := values[0]

	for _, v := range values[1:] {
		if v.LessThan(min) {
			min = v
		}
	}

	return NewDecimal(min), nil
}

func evalMAX(
	args []Node,
	ctx Context,
) (Value, error) {

	values, err := flattenValues(args, ctx)
	if err != nil {
		return Value{}, err
	}

	if len(values) == 0 {
		return Value{}, errors.New("MAX empty")
	}

	max := values[0]

	for _, v := range values[1:] {
		if v.GreaterThan(max) {
			max = v
		}
	}

	return NewDecimal(max), nil
}

func evalAVG(
	args []Node,
	ctx Context,
) (Value, error) {

	values, err := flattenValues(args, ctx)
	if err != nil {
		return Value{}, err
	}

	if len(values) == 0 {
		return Value{}, errors.New("AVG empty")
	}

	total := decimal.Zero

	for _, v := range values {
		total = total.Add(v)
	}

	count := decimal.NewFromInt(
		int64(len(values)),
	)

	return NewDecimal(
		total.Div(count),
	), nil
}

func evalABS(
	args []Node,
	ctx Context,
) (Value, error) {

	if len(args) != 1 {
		return Value{},
			errors.New("ABS expects 1 arg")
	}

	v, err := Eval(args[0], ctx)
	if err != nil {
		return Value{}, err
	}

	if v.Kind != KindDecimal {
		return Value{},
			errors.New("ABS requires decimal")
	}

	return NewDecimal(
		v.Decimal.Abs(),
	), nil
}

func evalROUND(
	args []Node,
	ctx Context,
) (Value, error) {

	if len(args) != 2 {
		return Value{},
			errors.New(
				"ROUND(value, digits)",
			)
	}

	value, err := Eval(args[0], ctx)
	if err != nil {
		return Value{}, err
	}

	digits, err := Eval(args[1], ctx)
	if err != nil {
		return Value{}, err
	}

	if value.Kind != KindDecimal {
		return Value{},
			errors.New("ROUND value not decimal")
	}

	if digits.Kind != KindDecimal {
		return Value{},
			errors.New("ROUND digits not decimal")
	}

	// そのまま cast 禁止
	places := digits.Decimal.IntPart()

	if places > math.MaxInt32 || places < math.MinInt32 {
		return Value{},
			errors.New("ROUND digits out of range")
	}

	return NewDecimal(
		value.Decimal.Round(
			int32(places),
		),
	), nil
}
