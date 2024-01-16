package piscine

func Index(s string, toFind string) int {
	i := len(s)
	m := len(toFind)
	for b := range s {
		if b+m <= i {
			if s[b:b+m] == toFind {
				return b
			}
		}
	}
	return -1
}
