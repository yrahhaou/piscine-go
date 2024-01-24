package piscine

// import "fmt"
func StringToIntSlice(str string) []int {
	var sl []int
	for _, char := range str {
		sl = append(sl, int(char))
	}
	return sl
}
