package piscine

func Compact(ptr *[]string) int {
	result := 0
	for _, v := range *ptr {
		if v != "" {
			result++
		}
	}
	return result
}
