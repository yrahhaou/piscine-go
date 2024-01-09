package main

import "github.com/01-edu/z01"

func main()  {
	for s := 'a'; s <= 'z'; s++ {
		z01.PrintRune(s)
	}
	z01.PrintRune('\n')
}
