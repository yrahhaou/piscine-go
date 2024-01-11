package piscine

import "strconv"

func BasicAtoi(s string) int {
	b, err := strconv.Atoi(s)
	if err != nil {
		return 0
	} else {
		return b
	}
}
