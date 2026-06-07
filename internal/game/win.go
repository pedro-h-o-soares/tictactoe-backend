package game

import "github.com/pedro/tictactoe/internal/types"

func CheckWin(board types.Board) (winner types.Mark, cells [][2]int, won bool) {
	for line := 0; line <= 2; line++ {
		a, b, c := board[line][0], board[line][1], board[line][2]
		if a != types.MarkEmpty && a == b && b == c {
			return a, [][2]int{{line,0},{line,1},{line,2}}, true
		}
	}

	for column := 0; column <= 2; column++ {
		a, b, c := board[0][column], board[1][column], board[2][column]
		if a != types.MarkEmpty && a == b  && b == c {
			return a, [][2]int{{0,column},{1,column},{2,column}}, true
		}
	}

	a, b, c := board[0][0], board[1][1], board[2][2]

	if a != types.MarkEmpty && a == b && b == c {
		return board[0][0], [][2]int{{0,0},{1,1},{2,2}}, true
	}

	a, b, c = board[0][2], board[1][1], board[2][0]

	if a != types.MarkEmpty && a == b && b == c {
		return a, [][2]int{{0,2},{1,1},{2,0}}, true
	}
	
	return types.MarkEmpty, nil, false
}

func CheckDraw(board types.Board) bool {
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if board[r][c] == types.MarkEmpty {
				return false
			}
		}
	}
	_, _, won := CheckWin(board)
	return !won
}
