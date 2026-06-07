package game

import (
	"testing"

	"github.com/pedro/tictactoe/internal/types"
	"pgregory.net/rapid"
)

func TestCheckWin(t *testing.T) {
	tests := []struct {
		name   string
		board  types.Board
		winner types.Mark
		won    bool
	}{
		{
			name: "top row X",
			board: types.Board{
				{types.MarkX, types.MarkX, types.MarkX},
				{types.MarkEmpty, types.MarkO, types.MarkEmpty},
				{types.MarkO, types.MarkEmpty, types.MarkEmpty},
			},
			winner: types.MarkX,
			won:    true,
		},
		{
			name: "middle row O",
			board: types.Board{
				{types.MarkX, types.MarkEmpty, types.MarkX},
				{types.MarkO, types.MarkO, types.MarkO},
				{types.MarkEmpty, types.MarkX, types.MarkEmpty},
			},
			winner: types.MarkO,
			won:    true,
		},
		{
			name: "bottom row X",
			board: types.Board{
				{types.MarkO, types.MarkO, types.MarkEmpty},
				{types.MarkEmpty, types.MarkEmpty, types.MarkEmpty},
				{types.MarkX, types.MarkX, types.MarkX},
			},
			winner: types.MarkX,
			won:    true,
		},
		{
			name: "left col X",
			board: types.Board{
				{types.MarkX, types.MarkO, types.MarkEmpty},
				{types.MarkX, types.MarkO, types.MarkEmpty},
				{types.MarkX, types.MarkEmpty, types.MarkEmpty},
			},
			winner: types.MarkX,
			won:    true,
		},
		{
			name: "middle col O",
			board: types.Board{
				{types.MarkX, types.MarkO, types.MarkX},
				{types.MarkEmpty, types.MarkO, types.MarkEmpty},
				{types.MarkEmpty, types.MarkO, types.MarkX},
			},
			winner: types.MarkO,
			won:    true,
		},
		{
			name: "right col X",
			board: types.Board{
				{types.MarkO, types.MarkEmpty, types.MarkX},
				{types.MarkO, types.MarkEmpty, types.MarkX},
				{types.MarkEmpty, types.MarkO, types.MarkX},
			},
			winner: types.MarkX,
			won:    true,
		},
		{
			name: "diagonal X",
			board: types.Board{
				{types.MarkX, types.MarkO, types.MarkEmpty},
				{types.MarkO, types.MarkX, types.MarkEmpty},
				{types.MarkEmpty, types.MarkEmpty, types.MarkX},
			},
			winner: types.MarkX,
			won:    true,
		},
		{
			name: "anti-diagonal O",
			board: types.Board{
				{types.MarkX, types.MarkX, types.MarkO},
				{types.MarkEmpty, types.MarkO, types.MarkEmpty},
				{types.MarkO, types.MarkX, types.MarkX},
			},
			winner: types.MarkO,
			won:    true,
		},
		{
			name: "no winner partial",
			board: types.Board{
				{types.MarkX, types.MarkO, types.MarkEmpty},
				{types.MarkEmpty, types.MarkX, types.MarkEmpty},
				{types.MarkEmpty, types.MarkEmpty, types.MarkO},
			},
			winner: types.MarkEmpty,
			won:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			winner, _, won := CheckWin(tt.board)
			if won != tt.won {
				t.Errorf("CheckWin won = %v, want %v", won, tt.won)
			}
			if winner != tt.winner {
				t.Errorf("CheckWin winner = %v, want %v", winner, tt.winner)
			}
		})
	}
}

func TestCheckWinReturnsCells(t *testing.T) {
	board := types.Board{
		{types.MarkX, types.MarkX, types.MarkX},
		{types.MarkEmpty, types.MarkO, types.MarkEmpty},
		{types.MarkO, types.MarkEmpty, types.MarkEmpty},
	}

	_, cells, won := CheckWin(board)
	if !won {
		t.Fatal("expected win")
	}
	if len(cells) != 3 {
		t.Fatalf("expected 3 winning cells, got %d", len(cells))
	}
	expected := [][2]int{{0, 0}, {0, 1}, {0, 2}}
	for i, c := range cells {
		if c != expected[i] {
			t.Errorf("cell %d: got (%d,%d), want (%d,%d)", i, c[0], c[1], expected[i][0], expected[i][1])
		}
	}
}

func TestCheckDraw(t *testing.T) {
	t.Run("full board no winner", func(t *testing.T) {
		board := types.Board{
			{types.MarkX, types.MarkO, types.MarkX},
			{types.MarkO, types.MarkX, types.MarkO},
			{types.MarkO, types.MarkX, types.MarkO},
		}
		if !CheckDraw(board) {
			t.Error("expected draw")
		}
	})

	t.Run("full board with winner", func(t *testing.T) {
		board := types.Board{
			{types.MarkX, types.MarkO, types.MarkX},
			{types.MarkO, types.MarkX, types.MarkO},
			{types.MarkX, types.MarkO, types.MarkX},
		}
		if CheckDraw(board) {
			t.Error("expected no draw (X wins)")
		}
	})

	t.Run("partial board no winner", func(t *testing.T) {
		board := types.Board{
			{types.MarkX, types.MarkEmpty, types.MarkO},
			{types.MarkEmpty, types.MarkX, types.MarkEmpty},
			{types.MarkO, types.MarkEmpty, types.MarkEmpty},
		}
		if CheckDraw(board) {
			t.Error("expected no draw")
		}
	})
}

var winLines = [][][2]int{
	{{0, 0}, {0, 1}, {0, 2}},
	{{1, 0}, {1, 1}, {1, 2}},
	{{2, 0}, {2, 1}, {2, 2}},
	{{0, 0}, {1, 0}, {2, 0}},
	{{0, 1}, {1, 1}, {2, 1}},
	{{0, 2}, {1, 2}, {2, 2}},
	{{0, 0}, {1, 1}, {2, 2}},
	{{0, 2}, {1, 1}, {2, 0}},
}

func TestProperty_WinDetection(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		b := generateBoard(t)

		winner, cells, won := CheckWin(b)

		if won {
			if winner != types.MarkX && winner != types.MarkO {
				t.Errorf("winner must be X or O, got %q", winner)
			}

			if len(cells) != 3 {
				t.Errorf("expected 3 winning cells, got %d", len(cells))
			}

			for _, c := range cells {
				if b[c[0]][c[1]] != winner {
					t.Errorf("winning cell (%d,%d) has mark %q, expected %q", c[0], c[1], b[c[0]][c[1]], winner)
				}
			}

			marks := make([]types.Mark, 3)
			for i, c := range cells {
				marks[i] = b[c[0]][c[1]]
			}
			if marks[0] != marks[1] || marks[1] != marks[2] {
				t.Errorf("winning cells don't all have the same mark: %v", marks)
			}

			sameRow := cells[0][0] == cells[1][0] && cells[1][0] == cells[2][0]
			sameCol := cells[0][1] == cells[1][1] && cells[1][1] == cells[2][1]
			isDiag := (cells[0][0] == 0 && cells[0][1] == 0 && cells[1][0] == 1 && cells[1][1] == 1 && cells[2][0] == 2 && cells[2][1] == 2) ||
				(cells[0][0] == 0 && cells[0][1] == 2 && cells[1][0] == 1 && cells[1][1] == 1 && cells[2][0] == 2 && cells[2][1] == 0)

			if !sameRow && !sameCol && !isDiag {
				t.Errorf("winning cells don't form a straight line: %v", cells)
			}
		} else {
			for _, line := range winLines {
				p1, p2, p3 := line[0], line[1], line[2]
				if b[p1[0]][p1[1]] != types.MarkEmpty &&
					b[p1[0]][p1[1]] == b[p2[0]][p2[1]] &&
					b[p2[0]][p2[1]] == b[p3[0]][p3[1]] {
					t.Errorf("board has a winning line at %v but CheckWin returned false", line)
				}
			}
		}
	})
}
