package piscine

func ToLower(s string) string {
	str := ""
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			str += string(r + 32)
		} else {
			str += string(r)
		}
	}
	return str
}
