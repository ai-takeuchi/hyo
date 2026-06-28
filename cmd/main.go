package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/ai-takeuchi/hyo/formula"
)

type ctx struct {
	values map[string]formula.Value // 評価済みキャッシュ
	source formula.CellSource
}

func NewContext(source formula.CellSource) *ctx {
	return &ctx{
		values: map[string]formula.Value{},
		source: source,
	}
}

func (c *ctx) Get(ref string) (formula.Value, error) {
	if v, ok := c.values[ref]; ok {
		return v, nil
	}

	raw, ok := c.source.GetRaw(ref)
	if !ok {
		return formula.NumberValue("0")
	}

	if len(raw) == 0 || raw[0] != '=' {
		v, err := formula.ParseLiteral(raw)
		if err != nil {
			return formula.Value{}, err
		}
		c.values[ref] = v
		return v, nil
	}

	node := formula.NewParser(raw[1:]).Parse()

	v, err := formula.Eval(node, c)
	if err != nil {
		return formula.Value{}, err
	}

	c.values[ref] = v
	return v, nil
}

func (c *ctx) Set(ref string, v formula.Value) {
	c.values[ref] = v
}

func (c *ctx) GetRange(start, end string) ([]formula.Value, error) {

	refs := formula.ExpandRange(start, end)

	out := make([]formula.Value, 0, len(refs))

	for _, ref := range refs {
		v, err := c.Get(ref)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}

	return out, nil
}

func (c *ctx) All() map[string]string {
	if src, ok := c.source.(formula.MapSource); ok {
		out := make(map[string]string, len(src))
		for k, v := range src {
			out[k] = v
		}
		return out
	}
	panic("ctx source is not MapSource")
}

func (c *ctx) ToCSV() [][]string {
	raw := c.All()

	maxRow, maxCol := 0, 0

	for ref := range raw {
		col, row, err := formula.SplitRef(ref)
		if err != nil {
			continue
		}
		if row > maxRow {
			maxRow = row
		}
		if col > maxCol {
			maxCol = col
		}
	}

	out := make([][]string, maxRow)
	for r := range out {
		out[r] = make([]string, maxCol)
	}

	for ref, rawVal := range raw {
		col, row, err := formula.SplitRef(ref)
		if err != nil {
			continue
		}

		val := rawVal
		if v, ok := c.values[ref]; ok {
			val = v.ToString()
		}

		out[row-1][col-1] = val
	}

	return out
}

func Compute(mappedData map[string]string) (formula.Context, formula.Value) {
	log.Println("mappedData", mappedData)
	source := formula.MapSource(mappedData)
	c := NewContext(source)

	g := formula.Graph{
		Deps: map[string][]string{},
	}
	for key, f := range mappedData {
		// '=' で始まるかチェック
		if strings.HasPrefix(f, "=") {
			content := strings.TrimPrefix(f, "=")
			p := formula.NewParser(content)
			node := p.Parse()
			g.Deps[key] = formula.CollectRefList(node)
		}
	}
	log.Println("g.Deps", g.Deps)

	// TopoSort 結果, この順番に評価する
	deps, err := formula.TopoSort(g.Deps)
	if err != nil {
		return c, formula.NewError(err)
	}
	log.Println("deps", deps, err)

	//

	for _, ref := range deps {
		expr, ok := mappedData[ref]
		if !ok {
			return c, formula.NewError(
				fmt.Errorf(
					"%s: undefined ref",
					ref,
				),
			)
		}

		if len(expr) > 0 && expr[0] == '=' {
			rawExpr := expr[1:]

			node := formula.NewParser(rawExpr).Parse()

			v, err := formula.Eval(node, c)
			if err != nil {
				return c, formula.NewError(
					fmt.Errorf(
						"%s (=%s): %w",
						ref,
						rawExpr,
						err,
					),
				)
			}

			log.Println("v", v)
			c.Set(ref, v)

		} else {
			v, err := formula.ParseLiteral(expr)
			if err != nil {
				return c, formula.NewError(
					fmt.Errorf(
						"%s (%s): %w",
						ref,
						expr,
						err,
					),
				)
			}

			log.Println("v", v)
			c.Set(ref, v)
		}
	}

	log.Println("ctx", c)

	return c, formula.NewError(nil)
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: ./hyo data.csv")
	}

	// 1番目の引数をファイルパスとして取得
	filePath := os.Args[1]

	records := readCsv(filePath)
	mappedData := RecordsToMap(records)

	c, err := Compute(mappedData)
	if err.Err != nil {
		log.Fatalln(err)
	} else {
		log.Println("ctx", c)
		log.Println(c.ToCSV())
	}
}
