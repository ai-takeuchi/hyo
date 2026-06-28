package tir

func MarshalMarkdown(t *Table) ([]byte, error)
func UnmarshalMarkdown(data []byte) (*Table, error)
