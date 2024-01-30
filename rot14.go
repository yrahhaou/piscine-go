package piscine

func Rot14(s string) string {
	str := ""

	for _, char := range s {
		if (char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z') {
			shift := 14
			if char >= 'A' && char <= 'Z' {
				// Rotate uppercase letters
				str += string((char-'A'+rune(shift))%26 + 'A')
			} else {
				// Rotate lowercase letters
				str += string((char-'a'+rune(shift))%26 + 'a')
			}
		} else {
			// Add non-alphabetic characters as is
			str += string(char)
		}
	}
	return str
}
