package domain

type Board struct {
	Cells [BoardSize][BoardSize]Cell
}

func fillBoard(board *Board) {
	cells := &board.Cells
	topRow, bottomRow := 7, 0
	whitePawnsRow, blackPawnsRow := 1, 6


	for x := 0 ; x < BoardSize ; x++ {
		var pieceId int
		if x <= 4 {
			pieceId = x
		} else {
			pieceId = 7 - x
		}

		cells[x][bottomRow].Piece = NewPiece(pieceId, White)
		cells[x][whitePawnsRow].Piece = NewPiece("pawn", White)

		cells[x][topRow].Piece = NewPiece(pieceId, Black)
		cells[x][blackPawnsRow].Piece = NewPiece("pawn", Black)
	}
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

const BoardSize = 8
