package formula

import (
	"fmt"
	"strings"
)

type FuncHandler func(
	args []Node,
	ctx Context,
) (Value, error)

var funcRegistry map[string]FuncHandler

func init() {
	funcRegistry = map[string]FuncHandler{
		"SUM":   evalSUM,
		"MIN":   evalMIN,
		"MAX":   evalMAX,
		"AVG":   evalAVG,
		"ABS":   evalABS,
		"ROUND": evalROUND,
	}
}

func evalFunc(
	n *FuncCallNode,
	ctx Context,
) (Value, error) {

	name := strings.ToUpper(n.Name)

	fn, ok := funcRegistry[name]
	if !ok {
		return Value{},
			ErrUnknownFunction(name)
	}

	return fn(n.Args, ctx)
}

func ErrUnknownFunction(name string) error {
	return fmt.Errorf(
		"unknown function: %s",
		name,
	)
}
