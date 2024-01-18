package piscine

func MakeRange(min, max int) []int {
	var array []int
	num := 0
	if min >= max {
		return array
	}
	for i := min; i < max; i++ {
		num += 1
	}
	array = make([]int, num)
	in := 0
	for i := min; i < max; i++ {
		array[in] = i
		in++
	}
	return array
}
