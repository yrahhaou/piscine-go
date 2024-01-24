package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	asign := true
	up := true
	for i := 0; i < len(a)-1; i++ {
		x := a[i]
		if f(x, a[i+1]) > 0 {
			asign = false
		}
		if f(x, a[i+1]) < 0 {
			up = false
		}
	}
	// if !asign {
	// 	asign = true
	// 	for i := 0; i < len(a)-1; i++ {
	// 		x := a[i]
	// 		if f(x, a[i+1]) < 0 {
	// 			return false
	// 		}
	// 	}
	// }
	return asign || up
}
