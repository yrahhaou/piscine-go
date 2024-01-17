package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	for n, i := range args {
		if n > 0 {
			for _, n := range i {
				z01.PrintRune(n)
			}
			z01.PrintRune('\n')
		}
	}
}
