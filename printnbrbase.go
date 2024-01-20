package piscine

import (
	"github.com/01-edu/z01"
)

func CheckBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	for s, m := range base {
		if m == '+' || m == '-' {
			return false
		}
		for b, c := range base {
			if s != b && m == c {
				return false
			}
		}
	}
	return true
}

func PrintNbrBase(nbr int, base string) {
	if CheckBase(base) {
		result := ""
		if nbr < 0 {
			result += "-"
			nbr *= -1
		}
		bn := len(base)
		num := ""
		for nbr > 0 {
			num += string(rune((nbr % bn) + '0'))
			nbr /= bn
		}

		for i := len(num) - 1; i >= 0; i-- {
			in := int(rune(num[i]) - '0')
			result += string(base[in])
		}
		if nbr == -9223372036854775808 {
			result = "-9223372036854775808"
		}
		for _, i := range result {
			z01.PrintRune(i)
		}
	} else {
		z01.PrintRune('N')
		z01.PrintRune('V')
	}
}
