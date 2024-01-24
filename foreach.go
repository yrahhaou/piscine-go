package piscine

import "github.com/01-edu/z01"

func ForEach(f func(int), a []int) {
	for _, num := range a {
		f(num)
	}
	z01.PrintRune('\n')
}
