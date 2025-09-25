package domain

type King struct {
	board *Board
	position Coords
	team Team
}

func (k *King) Team() Team {
	return k.team
}

func (k *King) String() string {
	if k.team == White {
		return "♚"
	}

	return "♔"
}

func (k *King) IsEnemy(team Team) bool {
	return k.team != team
}

func (k *King) IsAlly(team Team) bool {
	return !k.IsEnemy(team)
}

func(k *King) Position() Coords {
	return k.position
}

func (k *King) SetPosition(coords Coords) {
	k.position = coords
}

func (k *King) CanMoveTo(destination Coords) bool {
	var offset Coords
	offset.X = destination.X - k.position.X
	offset.Y = destination.Y - k.position.Y

	if abs(offset.X) <= 1 || abs(offset.Y) <= 1 {
		return true
	}

	return false
}
