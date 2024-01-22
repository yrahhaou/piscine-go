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

func PrintStr(str string) {
	for _, r := range str {
		z01.PrintRune(r)
	}
}

func NumToStr(num int) string {
	str := ""
	str2 := ""
	for num > 0 {
		str += string(rune(num%10) + '0')
		num /= 10
	}
	for i := len(str) - 1; i >= 0; i-- {
		str2 += string(str[i])
	}
	return str2
}

func main() {
	points := &point{}
	xStr := "x = "
	yStr := ", y = "
	setPoint(points)
	PrintStr(xStr)
	PrintStr(NumToStr(points.x))
	PrintStr(yStr)
	PrintStr(NumToStr(points.y))
	z01.PrintRune('\n')
}
