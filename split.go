package piscine

func Split(s, sep string) []string {
	sl := len(s)
	sepl := len(sep)
	var arr []string
	start := 0
	for i := 0; i <= sl; i++ {
		if sepl+i <= sl {
			if s[i:sepl+i] == sep {
				arr = append(arr, s[start:i])
				start = i + sepl
			}
		}
	}
	arr = append(arr, s[start:])
	return arr
}
