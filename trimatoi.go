package piscine

func TrimAtoi(s string) int {
	str := ""
	isnegative := false
	num := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			str += string(r)
		} else if str == "" && r == '-' {
			isnegative = true
		}
	}
	if len(str) >= 1 {
		for _, r := range str {
			num = (num * 10) + int(r-'0')
		}
		if isnegative {
			num *= -1
		}
	}
	return num
}
