package domain

type Bishop struct {
	board *Board
	position Coords
	team Team
}

func (b *Bishop) Team() Team {
	return b.team
}

func (b *Bishop) String() string {
	if b.team == White {
		return "♝"
	}

	return "♗"
}

func(b *Bishop) IsEnemy(team Team) bool {
	return b.team != team
}

func(b *Bishop) IsAlly(team Team) bool {
	return !b.IsEnemy(team)
}

func(b *Bishop) Position() Coords {
	return b.position
}

func (b *Bishop) SetPosition(coords Coords) {
	b.position = coords
}

func (b *Bishop) noObstacles(offset Coords) bool {
	if abs(offset.X) == 1 && abs(offset.Y) == 1 {
		return true
	}

	var x, y int
	if offset.X < 0 {
		x = -1
	} else {
		x = 1
	}

	if offset.Y < 0 {
		y = -1
	} else {
		y = 1
	}

	for x != offset.X && y != offset.Y {
		var coords Coords
		coords.X = b.position.X + x
		coords.Y = b.position.Y + y

		if b.board.IsOccupied(coords) {
			return false
		}

		incrementAbs(&x)
		incrementAbs(&y)
	}

	return true
}

func (b *Bishop) CanMoveTo(destination Coords) bool {
	var offset Coords
	offset.X = destination.X - b.position.X
	offset.Y = destination.Y - b.position.Y

	if abs(offset.X) == abs(offset.Y) && b.noObstacles(offset) {
		return true
	}

	return false
}
