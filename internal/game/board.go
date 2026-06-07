package game

import (
	"errors"

	"github.com/pedro/tictactoe/internal/types"
)

var ErrCellOccupied = errors.New("cell is already occupied")

func NewBoard() types.Board {
	return types.Board{}
}

func ApplyMove(board types.Board, row, col int, mark types.Mark) (types.Board, error) {
	if row < 0 || row > 2 || col < 0 || col > 2 {
		return board, errors.New("cell out of bounds")
	}
	if board[row][col] != types.MarkEmpty {
		return board, ErrCellOccupied
	}
	board[row][col] = mark
	return board, nil
}

func EmptyCells(board types.Board) [][2]int {
	var cells [][2]int
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if board[r][c] == types.MarkEmpty {
				cells = append(cells, [2]int{r, c})
			}
		}
	}
	return cells
}
