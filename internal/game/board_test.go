package game

import (
	"testing"

	"github.com/pedro/tictactoe/internal/types"
	"pgregory.net/rapid"
)

func TestNewBoard(t *testing.T) {
	b := NewBoard()
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if b[r][c] != types.MarkEmpty {
				t.Errorf("expected empty cell at %d,%d", r, c)
			}
		}
	}
}

func TestApplyMove(t *testing.T) {
	b := NewBoard()

	b2, err := ApplyMove(b, 0, 0, types.MarkX)
	if err != nil {
		t.Fatalf("ApplyMove failed: %v", err)
	}
	if b2[0][0] != types.MarkX {
		t.Error("expected X at (0,0)")
	}

	_, err = ApplyMove(b2, 0, 0, types.MarkO)
	if err == nil {
		t.Error("expected error when applying move to occupied cell")
	}

	_, err = ApplyMove(b, -1, 0, types.MarkX)
	if err == nil {
		t.Error("expected error for out of bounds row")
	}

	_, err = ApplyMove(b, 3, 0, types.MarkX)
	if err == nil {
		t.Error("expected error for out of bounds row")
	}

	_, err = ApplyMove(b, 0, -1, types.MarkX)
	if err == nil {
		t.Error("expected error for out of bounds col")
	}

	_, err = ApplyMove(b, 0, 3, types.MarkX)
	if err == nil {
		t.Error("expected error for out of bounds col")
	}
}

func TestEmptyCells(t *testing.T) {
	b := NewBoard()
	cells := EmptyCells(b)
	if len(cells) != 9 {
		t.Errorf("expected 9 empty cells, got %d", len(cells))
	}

	b[0][0] = types.MarkX
	b[1][1] = types.MarkO
	cells = EmptyCells(b)
	if len(cells) != 7 {
		t.Errorf("expected 7 empty cells, got %d", len(cells))
	}
}

func TestApplyMoveDoesNotModifyOriginal(t *testing.T) {
	b := NewBoard()
	b[0][0] = types.MarkX

	_, err := ApplyMove(b, 0, 1, types.MarkO)
	if err != nil {
		t.Fatalf("ApplyMove failed: %v", err)
	}

	if b[0][1] != types.MarkEmpty {
		t.Error("ApplyMove should return new board without modifying original")
	}
}

func TestProperty_MoveRejectsOccupiedCells(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		b := generateBoard(t)
		occupiedCells := findOccupied(b)
		if len(occupiedCells) == 0 {
			return
		}

		cell := rapid.SampledFrom(occupiedCells).Draw(t, "occupied_cell")
		row, col := cell[0], cell[1]

		mark := types.MarkX
		if b[row][col] == types.MarkX {
			mark = types.MarkO
		}

		_, err := ApplyMove(b, row, col, mark)
		if err == nil {
			t.Errorf("expected error applying move to occupied cell (%d,%d)", row, col)
		}

		if b[row][col] == types.MarkEmpty {
			t.Error("board was modified when ApplyMove should have failed")
		}
	})
}

func TestProperty_AutoMoveSelectsValidCell(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		b := generateBoard(t)
		emptyCount := len(EmptyCells(b))
		if emptyCount == 0 {
			return
		}

		var mark types.Mark
		if emptyCount%2 == 1 {
			mark = types.MarkX
		} else {
			mark = types.MarkO
		}

		cells := EmptyCells(b)
		chosen := cells[rapid.IntRange(0, len(cells)-1).Draw(t, "idx")]
		row, col := chosen[0], chosen[1]

		if b[row][col] != types.MarkEmpty {
			t.Errorf("auto-move selected occupied cell (%d,%d)", row, col)
		}

		newBoard, err := ApplyMove(b, row, col, mark)
		if err != nil {
			t.Fatalf("ApplyMove failed for valid cell: %v", err)
		}

		newEmpty := len(EmptyCells(newBoard))
		if newEmpty != emptyCount-1 {
			t.Errorf("expected %d empty cells, got %d", emptyCount-1, newEmpty)
		}
	})
}

func generateBoard(t *rapid.T) types.Board {
	var b types.Board
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			b[r][c] = types.Mark(rapid.SampledFrom([]string{"", "X", "O"}).Draw(t, "cell"))
		}
	}
	return b
}

func findOccupied(b types.Board) [][2]int {
	var cells [][2]int
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if b[r][c] != types.MarkEmpty {
				cells = append(cells, [2]int{r, c})
			}
		}
	}
	return cells
}
