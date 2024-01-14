package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	ln := 0
	div := 1
	if n < 0 {
		n *= -1
		z01.PrintRune('-')
	}
	if n > 0 {
		for i := n; i > 0; i /= 10 {
			ln++
		}
	} else {
		ln = 1
	}
	for i := 1; i < ln; i++ {
		div *= 10
	}
	for i := 1; i <= ln; i++ {
		num1 := n / div
		div /= 10
		if num1 > 9 {
			num2 := (num1 / 10) * 10
			num1 -= num2
		}
		z01.PrintRune(rune(num1 + '0'))
	}
}
