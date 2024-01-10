package piscine

import "github.com/01-edu/z01"

func printi(b, n, a, i int, l string) {
	a++
	for j := b + 1; j < 10-n+a; j++ {
		if a < n {
			printi(j, n, a, i, l+strconv.Itoa(j))
		} else {
			z01.PrintRune(l)
			z01.PrintRune(j)
			if i < 10-n {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			} else {
				z01.PrintRune('\n')
			}
		}
	}
}

func PrintCombN(n int) {
	for i := 0; i < 10; i++ {
		if n > 1 {
			printi(i, n, 1, i, strconv.Itoa(i))
		} else {
			z01.PrintRune(i)
			if i < 10-n {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			} else {
				z01.PrintRune('\n')
			}
		}
	}
}
