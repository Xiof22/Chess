package domain

type Queen struct {
	board *Board
	position Coords
	team Team
}

func (q *Queen) Team() Team {
	return q.team
}

func (q *Queen) String() string {
	if q.team == White {
		return "♛"
	}

	return "♕"
}

func (q *Queen) IsEnemy(team Team) bool {
	return q.team != team
}

func (q *Queen) IsAlly(team Team) bool {
	return !q.IsEnemy(team)
}

func(q *Queen) Position() Coords {
	return q.position
}

func (q *Queen) SetPosition(coords Coords) {
	q.position = coords
}

func (q *Queen) noObstacles(offset Coords) bool {
	if offset.X == 1 || offset.Y == 1 {
		return true
	}

	var x, y int

	if offset.X < 0 {
		x = -1
	} else if offset.X > 0 {
		x = 1
	}

	if offset.Y < 0 {
		y = -1
	} else if offset.Y > 0 {
		y = 1
	}

	for x != offset.X || y != offset.Y {
		var coords Coords
		coords.X = q.position.X + x
		coords.Y = q.position.Y + y

		if q.board.IsOccupied(coords) {
			return false
		}

		incrementAbs(&x)
		incrementAbs(&y)
	}

	return true
}

func (q *Queen) CanMoveTo(destination Coords) bool {
	var offset Coords
	offset.X = destination.X - q.position.X
	offset.Y = destination.Y - q.position.Y

	if abs(offset.X) == abs(offset.Y) && q.noObstacles(offset) {
		return true
	}

	if (abs(offset.X) == 0) != (abs(offset.Y) == 0) && q.noObstacles(offset) {
		return true
	}

	return false
}
