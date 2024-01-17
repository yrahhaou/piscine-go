package piscine

import "github.com/01-edu/z01"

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
