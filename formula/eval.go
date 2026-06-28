package formula

import "github.com/shopspring/decimal"

func Eval(
	node Node,
	ctx Context,
) (Value, error) {

	switch n := node.(type) {

	case *NumberNode:

		d, err := decimal.NewFromString(
			n.Value,
		)
		if err != nil {
			return Value{}, err
		}

		return NewDecimal(d), nil

	case *RefNode:

		return ctx.Get(n.Ref)

	case *BinaryNode:

		left, err := Eval(n.Left, ctx)
		if err != nil {
			return Value{}, err
		}

		right, err := Eval(n.Right, ctx)
		if err != nil {
			return Value{}, err
		}

		return evalBinary(
			n.Op,
			left,
			right,
		)

	case *FuncCallNode:

		return evalFunc(n, ctx)
	}

	return Value{}, nil
}
