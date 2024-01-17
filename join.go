package piscine

func Join(strs []string, sep string) string {
	str := ""
	for i, s := range strs {
		str += s
		if i < len(strs)-1 {
			str += sep
		}
	}
	return str
}
