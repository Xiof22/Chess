package domain

type Rook struct {
	board *Board
	position Coords
	team Team
}

func (r *Rook) Team() Team {
	return r.team
}

func (r *Rook) String() string {
	if r.team == White {
		return "♜"
	}

	return "♖"

}

func (r *Rook) IsEnemy(team Team) bool {
	return r.team != team
}

func (r *Rook) IsAlly(team Team) bool {
	return !r.IsEnemy(team)
}

func(r *Rook) Position() Coords {
	return r.position
}

func (r *Rook) SetPosition(coords Coords) {
	r.position = coords
}

func (r *Rook) noObstacles(offset Coords) bool {
	if abs(offset.X) == 1 || abs(offset.Y) == 1 {
		return true
	}

	var x, y int

	if offset.X < 0 {
		x = -1
	} else if x > 0 {
		x = 1
	}

	if offset.Y < 0 {
		y = -1
	} else if offset.Y > 0 {
		y = 1
	}

	for x != offset.X || y != offset.Y {
		var coords Coords
		coords.X = x
		coords.Y = y

		if r.board.IsOccupied(coords) {
			return false
		}

		incrementAbs(&x)
		incrementAbs(&y)
	}

	return true
}

func (r *Rook) CanMoveTo(destination Coords) bool {
	var offset Coords
	offset.X = destination.X - r.position.X
	offset.Y = destination.Y - r.position.Y

	if (abs(offset.X) == 0) != (abs(offset.Y) == 0) && r.noObstacles(offset) {
		return true
	}

	return false
}
