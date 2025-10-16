package piscine

var Solutions string

func EightQueens() {
	Solutions = ""
	var board [8]int
	solve(&board, 0)
}

func solve(board *[8]int, col int) {
	if col == 8 {
		// Build the solution string
		for i := 0; i < 8; i++ {
			Solutions += string(rune(board[i] + '0'))
		}
		Solutions += "\n"
		return
	}

	for row := 1; row <= 8; row++ {
		if isSafe(board, col, row) {
			board[col] = row
			solve(board, col+1)
		}
	}
}

func isSafe(board *[8]int, col int, row int) bool {
	for i := 0; i < col; i++ {
		if board[i] == row {
			return false
		}
		diff1 := board[i] - row
		diff2 := i - col
		if diff1 < 0 {
			diff1 = -diff1
		}
		if diff2 < 0 {
			diff2 = -diff2
		}
		if diff1 == diff2 {
			return false
		}
	}
	return true
}
