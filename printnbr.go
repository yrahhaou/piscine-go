package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
    if n < 0 {
        z01.PrintRune('-')
        n = -n
    }

    digits := []rune{}
    for n > 0 {
        digit := rune(n % 10) + '0'
        digits = append(digits, digit)
        n /= 10
    }

    for i := len(digits) - 1; i >= 0; i-- {
        z01.PrintRune(digits[i])
    }
}
