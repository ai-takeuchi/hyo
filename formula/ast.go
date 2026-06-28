// formula/ast.go

package formula

type Node interface {
	isNode()
}

type NumberNode struct {
	Value string
}

func (*NumberNode) isNode() {}

type StringNode struct {
	Value string
}

func (*StringNode) isNode() {}

type RefNode struct {
	Ref string // A1
}

func (*RefNode) isNode() {}

type BinaryNode struct {
	Op    TokenType
	Left  Node
	Right Node
}

func (*BinaryNode) isNode() {}

type UnaryNode struct {
	Op   TokenType
	Expr Node
}

func (*UnaryNode) isNode() {}

type FuncCallNode struct {
	Name string
	Args []Node
}

func (*FuncCallNode) isNode() {}

type RangeNode struct {
	Start string // A1
	End   string // A10
}

func (*RangeNode) isNode() {}
