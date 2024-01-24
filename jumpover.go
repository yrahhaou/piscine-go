package piscine

import "github.com/01-edu/z01"

func JumpOver(str string) string {
	newStr := ""
	if len(str) < 3 || str == "" {
		z01.PrintRune('\n')
	} else {
		in := 3
		for i, r := range str {
			if i+1 == in {
				newStr += string(r)
				in += 3
			}
		}
		z01.PrintRune('\n')
	}
	return newStr
}
