package piscine

func AlphaCount(s string) int {
	ln := 0
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			ln++
		}
	}
	return ln
}
