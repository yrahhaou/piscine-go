package piscine

func Split(s, sep string) []string {
	sl := len(s)
	sepl := len(sep)
	var arr []string
	word := ""
	char := false
	for i := 0; i <= sl; i++ {
		if sepl+i <= sl {
			if s[i:sepl+i] == sep {
				char = true
				arr = append(arr, word)
				word = ""

			} else {
				if char {
					char = false
				} else {
					word += string(rune(s[i]))
				}
			}
		}
	}
	if word != "" {
		word += string(s[sl-1])
		arr = append(arr, word)
	}
	return arr
}
