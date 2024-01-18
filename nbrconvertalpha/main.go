package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arr := os.Args[1:]
	var arr2 []int
	cap := false
	for _, ar := range arr {
		if ar == "--upper" {
			cap = true
		} else {
			num := 0
			for _, m := range ar {
				if m >= '0' && m <= '9' {
					num = (num * 10) + int(m-'0')
				}
			}
			arr2 = append(arr2, num)
		}
	}
	for _, i := range arr2 {
		if i < 0 || i > 26 {
			z01.PrintRune(' ')
		} else {
			if cap {
				z01.PrintRune(rune(i + 64))
			} else {
				z01.PrintRune(rune(i + 96))
			}
		}
	}
	if len(arr) > 1 {
		z01.PrintRune('\n')
	}
}
