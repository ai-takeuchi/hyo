package tir

func MarshalJSON(doc *Document) ([]byte, error)
func UnmarshalJSON(data []byte) (*Document, error)
