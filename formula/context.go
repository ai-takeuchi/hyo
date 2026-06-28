package formula

type Context interface {
	Get(ref string) (Value, error)

	Set(ref string, v Value)

	GetRange(start, end string) ([]Value, error)

	All() map[string]string

	ToCSV() [][]string
}

type MapSource map[string]string

func (m MapSource) GetRaw(ref string) (string, bool) {
	v, ok := m[ref]
	return v, ok
}
