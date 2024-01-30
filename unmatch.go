package piscine

func Unmatch(a []int) int {
	occurrences := make(map[int]int)

	// Count occurrences of each element
	for _, num := range a {
		occurrences[num]++
	}

	// Check each element in the original order
	for _, num := range a {
		if occurrences[num]%2 != 0 {
			return num
		}
	}

	// All elements have a pair
	return -1
}
