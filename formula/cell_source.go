package formula

type CellSource interface {
	GetRaw(ref string) (string, bool)
}
