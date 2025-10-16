package piscine

import "fmt"

func EightQueens() {
	board := make([]int, 8)
	solve(board, 0)
}

func solve(board []int, col int) {
	// Base case: all queens are placed
	if col == 8 {
		printSolution(board)
		return
	}

	// Try placing queen in each row of current column
	for row := 1; row <= 8; row++ {
		if isSafe(board, col, row) {
			board[col] = row
			solve(board, col+1)
		}
	}
}

func isSafe(board []int, col int, row int) bool {
	// Check if placing queen at (col, row) is safe
	for i := 0; i < col; i++ {
		// Check same row
		if board[i] == row {
			return false
		}
		// Check diagonals
		if abs(board[i]-row) == abs(i-col) {
			return false
		}
	}
	return true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func printSolution(board []int) {
	for i := 0; i < 8; i++ {
		fmt.Print(board[i])
	}
	fmt.Println()
}
