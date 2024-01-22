package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func NumToStr(num int) {
	a := '0'
	if num < 10 {
		for i := 0; i <= num; i++ {
			if i == num {
				z01.PrintRune(a)
				break
			}
			a++
		}
	} else {
		NumToStr(num / 10)
		NumToStr(num % 10)
	}
}

func PrintStr(str string) {
	for _, r := range str {
		z01.PrintRune(r)
	}
}

func main() {
	points := &point{}
	xtext := "x = "
	ytext := ", y = "
	setPoint(points)
	PrintStr(xtext)
	NumToStr(points.x)
	PrintStr(ytext)
	NumToStr(points.y)
	z01.PrintRune('\n')
}
