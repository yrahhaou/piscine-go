package piscine

func StrRev(s string) string {
	nS := ""
	for b := len(s) - 1; b >= 0; b-- {
		nS = nS + string(s[b])
	}
	return nS
}
