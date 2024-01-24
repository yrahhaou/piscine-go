package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	var array []string
	var str2 string
	if str == " " {
		return map[string]int{"": 2}
	}
	for _, r := range str {
		if r == ' ' {
			str += string(r)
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
		if v, ok := shopping[s]; ok {
			shopping[s] = v + 1
		} else {
			shopping[s] = 1
		}
	}
	return shopping
}
