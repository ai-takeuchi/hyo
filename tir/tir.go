// TIR (Table Intermediate Representation)

package tir

type Document struct {
	Version string   `json:"version"`
	Tables  []*Table `json:"tables"`
}

type Table struct {
	ID string `json:"id,omitempty"`

	Caption string `json:"caption,omitempty"`

	Columns  []*Column  `json:"columns,omitempty"`
	Sections []*Section `json:"sections"`

	HTML *HTMLAttrs `json:"html,omitempty"`
}

type Section struct {
	Type SectionType `json:"type"`
	Name string      `json:"name,omitempty"`

	Rows []*Row `json:"rows"`

	HTML *HTMLAttrs `json:"html,omitempty"`
}

type SectionType string

const (
	SectionHeader SectionType = "header"
	SectionBody   SectionType = "body"
	SectionFooter SectionType = "footer"
	SectionGroup  SectionType = "group"
	SectionMeta   SectionType = "meta"
)

type Column struct {
	Width int `json:"width,omitempty"`
}

type Row struct {
	Cells []*Cell `json:"cells"`

	HTML *HTMLAttrs `json:"html,omitempty"`
}

type Cell struct {
	// ===== Kind =====

	Kind CellKind `json:"kind,omitempty"`

	// ===== Source =====

	// 編集時の生データ
	Raw string `json:"raw,omitempty"`

	// 表示形式
	Format string `json:"format,omitempty"`

	// ===== Formula =====

	// 例: "A2+B2"
	Formula string `json:"formula,omitempty"`

	// 計算結果
	Result *Value `json:"result,omitempty"`

	// ===== Value =====

	// 固定値セル
	Value *Value `json:"value,omitempty"`

	// ===== Layout =====

	Align Align `json:"align,omitempty"`

	Merge *Merge `json:"merge,omitempty"`

	// merge 先 (例: "A1")
	MergedInto string `json:"mergedInto,omitempty"`

	// ===== Style =====

	Class string            `json:"class,omitempty"`
	Style map[string]string `json:"style,omitempty"`

	// ===== Meta =====

	Meta map[string]any `json:"meta,omitempty"`

	HTML *HTMLAttrs `json:"html,omitempty"`
}

type CellKind string

const (
	CellData   CellKind = "data"   // 通常セル (<td>)
	CellHeader CellKind = "header" // 見出しセル (<th>)
)

type Merge struct {
	RowSpan int `json:"rowSpan,omitempty"`
	ColSpan int `json:"colSpan,omitempty"`
}

type Value struct {
	Type  ValueType `json:"type"`
	Value string    `json:"value"`
}

type Align string

const (
	AlignLeft   Align = "left"
	AlignCenter Align = "center"
	AlignRight  Align = "right"
)

type ValueType string

const (
	ValueString  ValueType = "string"
	ValueDecimal ValueType = "decimal"
	ValueBool    ValueType = "bool"
	ValueDate    ValueType = "date"
	ValueNull    ValueType = "null"
)

type HTMLAttrs struct {
	ID    string            `json:"id,omitempty"`
	Class []string          `json:"class,omitempty"`
	Style map[string]string `json:"style,omitempty"`

	ColSpan int `json:"colspan,omitempty"`
	RowSpan int `json:"rowspan,omitempty"`

	Scope   string   `json:"scope,omitempty"` // th用
	Headers []string `json:"headers,omitempty"`

	Data  map[string]string `json:"data,omitempty"`  // data-*
	Attrs map[string]string `json:"attrs,omitempty"` // 任意属性
}
