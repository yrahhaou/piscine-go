package piscine

func IsPrintable(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
		} else {
			return false
		}
	}
	return true
}
