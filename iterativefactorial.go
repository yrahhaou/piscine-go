package piscine

func IterativeFactorial(nb int) int {
	result := 1
	if nb < 0 {
		return 0
	}
	for i := 1; i <= nb; i++ {
		if result <= 9223372036854775807 {
			result = result * i
		} else {
			return 0
		}
	}

	return result
}
