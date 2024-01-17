package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	queens := []int{1, 2, 3, 4, 5, 6, 7, 8}
	solve(queens, 0)
}

func solve(queens []int, row int) {
	if row == 8 {
		printSolution(queens)
		return
	}

	for col := 0; col < 8; col++ {
		if isSafe(queens, row, col) {
			queens[row] = col
			solve(queens, row+1)
		}
	}
}

func isSafe(queens []int, row, col int) bool {
	for i := 0; i < row; i++ {
		if queens[i] == col ||
			abs(queens[i]-col) == abs(i-row) {
			return false
		}
	}
	return true
}

func printSolution(queens []int) {
	for _, col := range queens {
		z01.PrintRune(rune('1' + col))
	}
	z01.PrintRune('\n')
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
