package domain

type Cell struct {
	Piece Piece
}

func (c Cell) IsEmpty() bool {
	return c.Piece == nil
}

func (c Cell) IsOccupied() bool {
	return !c.IsEmpty()
}

func (c Cell) HasEnemy(team Team) bool {
	if c.IsEmpty() {
		return false
	}

	return c.Piece.IsEnemy(team)
}

func (c Cell) HasAlly(team Team) bool {
	if c.IsEmpty() {
		return false
	}

	return c.Piece.IsAlly(team)
}

func (c *Cell) PutPiece(piece Piece) {
	c.Piece = piece
}

func (c *Cell) RemovePiece() bool {
	if c.IsEmpty() {
		return false
	}

	c.Piece = nil
	return true
}
