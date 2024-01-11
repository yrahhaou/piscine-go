package piscine

func BasicAtoi2(s string) int {
	a := 0

	for _, n := range s {
		if n < '0' || n > '9' {
			return 0
		} else {
			v := int(n - '0')
			a *= 10
			a += v
		}
	}
	return a
}
