package piscine

func SplitWhiteSpaces(s string) []string {
	var arr []string
	var str string
	for _, r := range s {
		if r != ' ' {
			str += string(r)
		} else {
			if str != "" {
				arr = append(arr, str)
				str = ""
			}
		}
	}
	if str != "" {
		arr = append(arr, str)
	}
	return arr
}
