package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for a := '0'; a <= '9'; a++ {
		for b := '0'; b <= '9'; b++ {
			for c := '0'; c <= '9'; c++ {
				for d := '0'; d <= '9'; d++ {
					str1 := string(a)
					str2 := string(b)
					str3 := string(c)
					str4 := string(d)

					num := str1 + str2 // parses the combined string as an integer
					num2 := str3 + str4 // parses the combined string as an integer
					if num < num2 {
						z01.PrintRune(a)
						z01.PrintRune(b)
						z01.PrintRune(' ')
						z01.PrintRune(c)
						z01.PrintRune(d)
						if a == '9' && b == '8' && c == '9' && d == '9' {
							z01.PrintRune('\n')
						} else {
							z01.PrintRune(',')
							z01.PrintRune(' ')
						}
					}
				}
			}
		}
	}
}
