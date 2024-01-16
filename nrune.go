package piscine

func NRune(s string, n int) rune {
	for i, r := range s {
		if n < 0 {
			b := len(s) + n
			if b == i {
				return r
			}
		} else if n < len(s) {
			if i == (n - 1) {
				return r
			}
		}
	}
	return 0
}
