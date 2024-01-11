package piscine

func StrRev(s string) string {
	n := 0
	for range s {
		n++
	}
	nS := ""
	for b := n - 1; b >= 0; b-- {
		nS = nS + string(s[b])
	}
	return nS
}
