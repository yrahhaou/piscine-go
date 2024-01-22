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

// func NumToRune(num2 int) {
// 	num := ""
// 	switch num2 {
// 	case 0:
// 		num = "0"
// 	case 1:
// 		num = "1"
// 	case 2:
// 		num = "2"
// 	case 3:
// 		num = "3"
// 	case 4:
// 		num = "4"
// 	case 5:
// 		num = "5"
// 	case 6:
// 		num = "6"
// 	case 7:
// 		num = "7"
// 	case 8:
// 		num = "8"
// 	case 9:
// 		num = "9"
// 	}
// 	for _, i := range num {
// 		z01.PrintRune(i)
// 	}
// }

// func Numlast(num int) {
// 	num2 := 0
// 	num3 := 0
// 	num2 = num / 10
// 	num3 = num % 10
// 	NumToRune(num2)
// 	NumToRune(num3)
// }

func main() {
	points := &point{}
	str := "x = 42, y = 21"
	// yStr := ", y = 21"
	setPoint(points)
	// PrintStr(xStr)
	// Numlast(points.x)
	// PrintStr(yStr)
	// Numlast(points.y)
	for _, r := range str {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
