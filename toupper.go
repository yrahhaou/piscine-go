package piscine

func ToUpper(s string) string {
	str := ""
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			str += string(r - 32)
		} else {
			str += string(r)
		}
	}
	return str
}
