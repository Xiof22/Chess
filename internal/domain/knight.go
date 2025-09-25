package domain

type Knight struct {
	board *Board
	position Coords
	team Team
}

func (k *Knight) Team() Team {
	return k.team
}

func (k *Knight) String() string {
	if k.team == White {
		return "♞"
	}

	return "♘"
}

func (k *Knight) IsEnemy(team Team) bool {
	return k.team != team
}

func (k *Knight) IsAlly(team Team) bool {
	return !k.IsEnemy(team)
}

func(k *Knight) Position() Coords {
	return k.position
}

func (k *Knight) SetPosition(coords Coords) {
	k.position = coords
}

func (k *Knight) CanMoveTo(destination Coords) bool {
	var offset Coords
	offset.X = destination.X - k.position.X
	offset.Y = destination.Y - k.position.Y

	if abs(offset.X) == 2 && abs(offset.Y) == 1 {
		return true
	}

	if abs(offset.X) == 1 && abs(offset.Y) == 2 {
		return true
	}

	return false
}
