package piscine

func IsAlphaNumeric(r rune) bool {
	return (r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
}

func IsAlphaLower(r rune) bool {
	return (r >= 'a' && r <= 'z')
}

func IsAlphaUpper(r rune) bool {
	return (r >= 'A' && r <= 'Z')
}

func Capitalize(s string) string {
	str := ""
	capitalize := false
	for i, r := range s {
		if i == 0 {
			if IsAlphaLower(r) {
				str += string(r - 32)
			} else {
				str += string(r)
			}
			if !IsAlphaNumeric(r) {
				capitalize = true
			}
		} else {
			if capitalize {
				capitalize = false
				if IsAlphaLower(r) {
					str += string(r - 32)
				} else {
					str += string(r)
				}
			} else {
				if IsAlphaUpper(r) {
					str += string(r + 32)
				} else {
					str += string(r)
				}
			}
			if !IsAlphaNumeric(r) {
				capitalize = true
			}
		}
	}
	return str
}
