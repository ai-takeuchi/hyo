package formula

import (
	"fmt"
	"strconv"
	"unicode"
)

// A1 → (col,row)
func SplitRef(ref string) (int, int, error) {
	col := 0
	i := 0

	// 列部分
	for ; i < len(ref); i++ {
		r := rune(ref[i])
		if !unicode.IsLetter(r) {
			break
		}
		col = col*26 + int(unicode.ToUpper(r)-'A'+1)
	}

	if i == 0 {
		return 0, 0, fmt.Errorf("invalid ref: %s", ref)
	}

	// 行部分
	row, err := strconv.Atoi(ref[i:])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid ref: %s", ref)
	}

	return col, row, nil
}

// (col,row) → A1
func MakeRef(col, row int) string {
	var chars []byte

	for col > 0 {
		col--
		chars = append([]byte{byte('A' + col%26)}, chars...)
		col /= 26
	}

	return fmt.Sprintf("%s%d", string(chars), row)
}

// A1:B3 → [A1 A2 A3 B1 B2 B3]
func ExpandRange(start, end string) []string {
	sc, sr, err := SplitRef(start)
	if err != nil {
		return nil
	}

	ec, er, err := SplitRef(end)
	if err != nil {
		return nil
	}

	// 順不同でも対応
	if sc > ec {
		sc, ec = ec, sc
	}
	if sr > er {
		sr, er = er, sr
	}

	var refs []string
	for c := sc; c <= ec; c++ {
		for r := sr; r <= er; r++ {
			refs = append(refs, MakeRef(c, r))
		}
	}

	return refs
}
