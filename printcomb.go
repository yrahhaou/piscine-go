package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	for i := '0'; i <= '9'; i++ {
		for b := '1'; b <= '9'; b++ {
			for c := '2'; c <= '9'; c++ {
				if c > b && b > i {
					z01.PrintRune(i)
					z01.PrintRune(b)
					z01.PrintRune(c)
					if i < '7' && b < '8' && c < '9' {
						z01.PrintRune(',')
						z01.PrintRune(' ')
					}
				}
			}
		}
	}
	z01.PrintRune('\n')
}
