package piscine

func ActiveBits(n int) int {
	result := 0
	for n > 0 {
		mod := n % 2
		n = n / 2
		if mod == 1 {
			result++
		}
	}
	return result
}
