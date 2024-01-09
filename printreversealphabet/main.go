package main

import "github.com/01-edu/z01"

func main() {
	for s := 'z'; s >= 'a'; s-- {
		z01.PrintRune(s)
	}
	z01.PrintRune('\n')
}
