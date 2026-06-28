package tir

import (
	"bytes"
	"encoding/csv"
)

/*
数式保持モード

type CSVOptions struct {
	UseFormula bool
}

func MarshalCSVWithOptions(t *Table, opt CSVOptions) ([]byte, error)

type CSVOptions struct {
	HasHeader bool
	InferType bool
}
*/

func MarshalCSV(t *Table) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	for _, sec := range t.Sections {
		for _, row := range sec.Rows {
			record := make([]string, len(row.Cells))

			for i, cell := range row.Cells {
				if cell == nil {
					continue
				}

				// mergeされた側は空にする
				if cell.MergedInto != "" {
					record[i] = ""
					continue
				}

				record[i] = cellCSVValue(cell)
			}

			if err := w.Write(record); err != nil {
				return nil, err
			}
		}
	}

	w.Flush()

	if err := w.Error(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func cellCSVValue(c *Cell) string {
	if c == nil {
		return ""
	}

	// 固定値
	if c.Value != nil {
		return c.Value.Value
	}

	// 計算済み
	if c.Result != nil {
		return c.Result.Value
	}

	// 生入力
	if c.Raw != "" {
		return c.Raw
	}

	// 数式
	if c.Formula != "" {
		return "=" + c.Formula
	}

	return ""
}

func UnmarshalCSV(data []byte) (*Table, error) {
	r := csv.NewReader(bytes.NewReader(data))

	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	t := &Table{
		Sections: []*Section{
			{
				Type: SectionBody,
				Rows: make([]*Row, 0, len(records)),
			},
		},
	}

	body := t.Sections[0]

	maxCols := 0

	for _, record := range records {
		row := &Row{
			Cells: make([]*Cell, len(record)),
		}

		if len(record) > maxCols {
			maxCols = len(record)
		}

		for i, s := range record {
			row.Cells[i] = &Cell{
				Kind: CellData,
				Raw:  s,
				Value: &Value{
					Type:  ValueString,
					Value: s,
				},
			}
		}

		body.Rows = append(body.Rows, row)
	}

	// Column 数を合わせる
	t.Columns = make([]*Column, maxCols)
	for i := range t.Columns {
		t.Columns[i] = &Column{}
	}

	return t, nil
}
