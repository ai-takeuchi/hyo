package formula

import "errors"

func CollectRefs(
	node Node,
	out map[string]struct{},
	expandRange func(string, string) []string,
) {
	switch n := node.(type) {

	case *RefNode:
		out[n.Ref] = struct{}{}

	case *RangeNode:
		for _, ref := range expandRange(
			n.Start,
			n.End,
		) {
			out[ref] = struct{}{}
		}

	case *BinaryNode:
		CollectRefs(n.Left, out, expandRange)
		CollectRefs(n.Right, out, expandRange)

	case *UnaryNode:
		CollectRefs(n.Expr, out, expandRange)

	case *FuncCallNode:
		for _, arg := range n.Args {
			CollectRefs(arg, out, expandRange)
		}
	}
}

type Graph struct {
	Deps map[string][]string
}

// Topological Sort
// 依存関係を正しく並べ替える
func TopoSort(
	g map[string][]string,
) ([]string, error) {

	inDegree := map[string]int{}
	reverse := map[string][]string{}

	for node, deps := range g {

		if _, ok := inDegree[node]; !ok {
			inDegree[node] = 0
		}

		for _, dep := range deps {

			// これが重要
			if _, ok := inDegree[dep]; !ok {
				inDegree[dep] = 0
			}

			inDegree[node]++

			reverse[dep] = append(
				reverse[dep],
				node,
			)
		}
	}

	queue := []string{}

	for node, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, node)
		}
	}

	order := []string{}

	for len(queue) > 0 {

		n := queue[0]
		queue = queue[1:]

		order = append(order, n)

		for _, next := range reverse[n] {
			inDegree[next]--

			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(order) != len(inDegree) {
		return nil, errors.New(
			"circular reference",
		)
	}

	return order, nil
}

func CollectRefList(node Node) []string {
	out := map[string]struct{}{}

	CollectRefs(node, out, ExpandRange)

	deps := make([]string, 0, len(out))
	for ref := range out {
		deps = append(deps, ref)
	}

	return deps
}
