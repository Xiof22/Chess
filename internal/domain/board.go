package domain

type Board struct {
	Cells [BoardSize][BoardSize]Cell
}

func NewBoard() *Board {
	var cells [BoardSize][BoardSize]Cell

	for x := 0 ; x < BoardSize ; x++ {
		var row [BoardSize]Cell

		for y := 0 ; y < BoardSize ; y++ {
			row[y] = Cell{}
		}

		cells[x] = row
	}

	board := Board{ Cells : cells }
	fillBoard(&board)
	return &board
}

func (b *Board) IsEmpty(coords Coords) bool {
	return b.Cell(coords).IsEmpty()
}

func (b *Board) IsOccupied(coords Coords) bool {
	return b.Cell(coords).IsOccupied()
}

func (b *Board) Cell(coords Coords) *Cell {
	return &b.Cells[coords.X][coords.Y]
}

func fillBoard(board *Board) {
	cells := &board.Cells

	for x := 0 ; x < BoardSize ; x++ {
		var pieceId int
		if x <= 4 {
			pieceId = x
		} else {
			pieceId = 7 - x
		}

		position := Coords{ X : x, Y : bottomRow }
		cells[x][bottomRow].Piece = NewPiece(pieceId, board, position, White)

		position = Coords{ X : x, Y : preBottomRow }
		cells[x][preBottomRow].Piece = NewPiece("pawn", board, position, White)

		position = Coords{ X : x, Y : topRow }
		cells[x][topRow].Piece = NewPiece(pieceId, board, position, Black)

		position = Coords{ X : x, Y : preTopRow }
		cells[x][preTopRow].Piece = NewPiece("pawn", board, position, Black)
	}
}

const (
	BoardSize = 8
	topRow = 7
	bottomRow = 0
	preTopRow = 6
	preBottomRow = 1
)
