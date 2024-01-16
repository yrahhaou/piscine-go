package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	numbers := []rune{'1', '3', '5', '7', '2', '4', '6', '8'}
	// odd := []rune{'1','3','5','7'}
	// even := []rune{'2','4','6','8'}
	for _, n := range numbers {
		z01.PrintRune(n)
	}
	z01.PrintRune('\n')
}
