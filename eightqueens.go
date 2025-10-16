package piscine

func EightQueens() {
	var board [8]int
	solve(&board, 0)
}

func solve(board *[8]int, col int) {
	if col == 8 {
		// Print solution
		for i := 0; i < 8; i++ {
			printDigit(board[i])
		}
		printNewline()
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

func printDigit(n int) {
	// Convert digit to character and print using built-in print
	switch n {
	case 1:
		print("1")
	case 2:
		print("2")
	case 3:
		print("3")
	case 4:
		print("4")
	case 5:
		print("5")
	case 6:
		print("6")
	case 7:
		print("7")
	case 8:
		print("8")
	}
}

func printNewline() {
	print("\n")
}
