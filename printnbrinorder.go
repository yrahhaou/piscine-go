package piscine

import "github.com/01-edu/z01"

// func Nlen(n int) int {
// 	ln := 0
// 	for i := n; i > 0; i /= 10 {
// 		ln++
// 	}
// 	return ln
// }

// func Ndiv(ln int) int {
// 	div := 1
// 	for b := 1; b <= ln; b++ {
// 		div *= 10
// 	}
// 	return div
// }

func Order(numar []int) []int {
	for range numar {
		for i := range numar {
			if i < len(numar)-1 {
				if numar[i] > numar[i+1] {
					n1 := numar[i]
					numar[i] = numar[i+1]
					numar[i+1] = n1
				}
			}
		}
	}
	return numar
}

// func PrintNbrInOrder(n int) {
// 	if n >= 0 {
// 		if n == 0 {
// 			z01.PrintRune('0')
// 		} else {
// 			ln := Nlen(n)
// 			div := Ndiv(ln)
// 			numar := []int{}
// 			for b := 0; b <= ln; b++ {
// 				num := n / div
// 				div2 := div * 10
// 				num2 := (n / div2) * 10
// 				if num > 9 {
// 					num = num - num2
// 				}
// 				if num != 0 {
// 					numar = append(numar, num)
// 				}
// 				div /= 10
// 			}
// 			numar = Order(numar)
// 			for _, i := range numar {
// 				z01.PrintRune(rune(i + '0'))
// 			}
// 		}
// 	}
// }

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	digits := []int{}
	for n > 0 {
		digit := n % 10
		digits = append(digits, digit)
		n /= 10
	}

	digits = Order(digits)

	for _, digit := range digits {
		z01.PrintRune(rune('0' + digit))
	}
}
