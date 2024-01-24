package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	var array []string
	var str2 string
	for _, r := range str {
		if r == ' ' {
			array = append(array, str2)
			str2 = ""
		} else {
			str2 += string(r)
		}
	}
	if str2 != "" {
		array = append(array, str2)
		str2 = ""
	}
	shopping := make(map[string]int)
	for _, s := range array {
		if _, ok := shopping[s]; !ok {
			shopping[s] = 1
		} else {
			shopping[s]++
		}
	}
	return shopping
}
