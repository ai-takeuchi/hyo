// helper.go

package tir

// Flatten

// CSV/計算用：

func (t *Table) FlattenRows() []*Row

// Section を潰す。

// Range

// セル参照：

func (t *Table) Cell(ref string) (*Cell, error)
func (t *Table) SetCell(ref string, c *Cell) error

// かなり便利。

// Clone

// 変換前処理用：

func (d *Document) Clone() *Document
func (t *Table) Clone() *Table

// exporter で破壊回避。
