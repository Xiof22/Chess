package domain

type Pawn struct {
	board *Board
	position Coords
	team Team
}

func (p *Pawn) Team() Team {
	return p.team
}

func (p *Pawn) String() string {
	if p.team == White {
		return "♟"
	}

	return "♙"
}

func(p *Pawn) IsEnemy(team Team) bool {
	return p.team != team
}

func(p *Pawn) IsAlly(team Team) bool {
	return !p.IsEnemy(team)
}

func(p *Pawn) Position() Coords {
	return p.position
}

func (p *Pawn) SetPosition(coords Coords) {
	p.position = coords
}

func (p *Pawn) isFirstMove() bool {
	if p.team == White && p.position.Y == preBottomRow {
		return true
	}

	if p.team == Black && p.position.Y == preTopRow {
		return true
	}

	return false
}

func (p *Pawn) noObstacles(offset Coords) bool {
	var x, y int

	x = offset.X
	if offset.Y < 0 {
		y = -1
	} else if offset.Y > 0 {
		y = 1
	}

	for abs(y) <= abs(offset.Y) && abs(x) <= abs(offset.Y) {

		var coords Coords
		coords.X = p.position.X + x
		coords.Y = p.position.Y + y

		if p.board.IsOccupied(coords) {
			return false
		}

		incrementAbs(&y)
	}

	return true
}

func (p *Pawn) CanMoveTo(destination Coords) bool {
	var offset Coords
	offset.X = destination.X - p.position.X
	offset.Y = destination.Y - p.position.Y

	if abs(offset.X) > 1 {
		return false
	}

	switch p.team {

		case White :
			if offset.Y == 1 && abs(offset.X) == 1 && !p.noObstacles(offset) { return true }
			if offset.Y == 1 && offset.X == 0 && p.noObstacles(offset) { return true }
			if offset.Y == 2 && offset.X == 0 && p.isFirstMove() && p.noObstacles(offset) { return true }

		case Black :
			if offset.Y == -1 && abs(offset.X) == 1 && !p.noObstacles(offset) { return true }
			if offset.Y == -1 && offset.X == 0 && p.noObstacles(offset){ return true }
			if offset.Y == -2 && offset.X == 0 && p.isFirstMove() && p.noObstacles(offset) { return true }
	}

	return false
}
