package piscine

func Map(f func(int) bool, a []int) []bool {
	// var arr []bool
	// for _, item := range a {
	// 	if f(item) {
	// 		arr = append(arr, true)
	// 	} else {
	// 		arr = append(arr, false)
	// 	}
	// }
	// return arr
	res := make([]bool, len(a))
	for i, v := range a {
		res[i] = f(v)
	}
	return res
}
