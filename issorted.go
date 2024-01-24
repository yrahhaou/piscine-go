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
	myvar := true
	var2 := true
	for i := 0; i < len(a)-1; i++ {
		x := a[i]
		if f(x, a[i+1]) > 0 && f(x, a[i+1]) < 0 {
			return false
		}
	}
	return myvar || var2
}
