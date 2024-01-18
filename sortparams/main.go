package main

import (
	"os"

	"github.com/01-edu/z01"
)

// func Sort(arr []string) string {
// 	for range arr {
// 		for i := 0; i <= len(arr)-1; i++ {
// 			if i+1 < len(arr)-1 {
// 				if arr[i] > arr[i+1] {
// 					arr2 := arr[i]
// 					arr[i] = arr[i+1]
// 					arr[i+1] = arr2
// 				}
// 			}
// 		}
// 	}
// 	str := ""
// 	for _, r := range arr {
// 		str += r
// 	}
// 	return str
// }

// func PrintChar(str string) {
// 	for _, r := range str {
// 		z01.PrintRune(r)
// 	}
// 	z01.PrintRune('\n')
// }

// func main() {
// 	args := os.Args[1:]
// 	nums := []string{}
// 	uppers := []string{}
// 	lowers := []string{}
// 	other := []string{}
// 	for _, item := range args {
// 		if item >= "0" && item <= "9" {
// 			nums = append(nums, item)
// 		} else if item >= "A" && item <= "Z" {
// 			uppers = append(uppers, item)
// 		} else if item >= "a" && item <= "z" {
// 			lowers = append(lowers, item)
// 		} else {
// 			other = append(other, item)
// 		}
// 	}
// 	strOther := Sort(other)
// 	strNums := Sort(nums)
// 	strUpper := Sort(uppers)
// 	strLower := Sort(lowers)
// 	PrintChar(strOther)
// 	PrintChar(strNums)
// 	PrintChar(strUpper)
// 	PrintChar(strLower)
// }
func PrintStr(arr []string) {
	for _, str := range arr {
		for _, c := range str {
			z01.PrintRune(c)
		}
		z01.PrintRune('\n')
	}
}

func main() {
	args := os.Args[1:]
	for i := 0; i < len(args)-1; i++ {
		for j := 0; j < len(args)-1-i; j++ {
			if args[j] > args[j+1] {
				args[j], args[j+1] = args[j+1], args[j]
			}
		}
	}
	PrintStr(args)
}
