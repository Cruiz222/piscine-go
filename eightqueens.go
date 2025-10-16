package piscine

func EightQueens() {
	var result string
	var board [8]int
	solve(&board, 0, &result)
}

func solve(board *[8]int, col int, result *string) {
	if col == 8 {
		// Build solution string
		for i := 0; i < 8; i++ {
			*result += string('0' + board[i])
		}
		*result += "\n"
		return
	}

	for row := 1; row <= 8; row++ {
		if isSafe(board, col, row) {
			board[col] = row
			solve(board, col+1, result)
		}
	}
}

func isSafe(board *[8]int, col int, row int) bool {
	for i := 0; i < col; i++ {
		// Check same row
		if board[i] == row {
			return false
		}
		// Check diagonals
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
