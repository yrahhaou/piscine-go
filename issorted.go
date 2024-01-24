package piscine

func f(a int, b int) int {
	if a > b {
		return -1
	} else if a == b {
		return 0
	}
	return 1
}

func IsSorted(f func(a, b int) int, a []int) bool {
	for i := 0; i < len(a)-1; i++ {
		x := a[i]
		if f(x, a[i+1]) != 1 {
			return true
		}
	}
	return false
}
