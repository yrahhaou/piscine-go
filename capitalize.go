package piscine

func IsAlphaNumeric(r rune) bool {
	return (r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
}

func IsAlphaLower(r rune) bool {
	return (r >= 'a' && r <= 'z')
}

func Capitalize(s string) string {
	str := ""
	capitalize := false
	for _, r := range s {
		if capitalize {
			capitalize = false
			if IsAlphaLower(r) {
				str += string(r - 32)
			} else {
				str += string(r)
			}
		} else {
			str += string(r)
		}
		if !IsAlphaNumeric(r) {
			capitalize = true
		}
	}
	return str
}
