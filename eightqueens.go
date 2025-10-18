package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int
	placeQueen(0, &board)
}

func placeQueen(column int, board *[8]int) {
	if column == 8 {
		for i := 0; i < 8; i++ {
			z01.PrintRune(rune(board[i] + '0'))
		}
		z01.PrintRune('\n')
		return
	}

	for row := 1; row <= 8; row++ {
		if isSafe(column, row, board) {
			board[column] = row
			placeQueen(column+1, board)
		}
	}
}

func isSafe(column, row int, board *[8]int) bool {
	for prev := 0; prev < column; prev++ {
		if board[prev] == row {
			return false
		}
		if board[prev]-row == prev-column || row-board[prev] == prev-column {
			return false
		}
	}
	return true
}
