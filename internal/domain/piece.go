package domain

//import "errors"

type Team int

const (
	White Team = iota
	Black
)

// Получить модуль числа
func absInt(x int) int {
	if x < 0 {
		return -x
	}

	return x
}

type Piece interface {
	String() string
	ValidateMove(position, destination Coords) bool
}

func NewPiece(id interface{}, team Team) Piece {
	idNum, ok := id.(int)
	if ok {
		switch idNum {

			case 0 :
				return Rook{ Team : team }

			case 1 :
				return Knight{ Team : team }

			case 2 :
				return Bishop{ Team : team }

			case 3 :
				return Queen{ Team : team }

			case 4 :
				return King{ Team : team }

		}
	}

	idStr, ok := id.(string)
	if ok {
		switch idStr {

			case "pawn" :
				return Pawn{ Team : team }

			case "knight" :
				return Knight{ Team : team }

			case "bishop" :
				return Bishop{ Team : team }

			case "rook" :
				return Rook{ Team : team }

			case "queen" :
				return Queen{ Team : team }

			case "king" :
				return King{ Team : team }

		}
	}

	return nil
}

type Pawn struct {
	Team Team
}

func (p Pawn) String() string {
	if p.Team == White {
		return "♟"
	}

	return "♙"
}

func (p Pawn) ValidateMove(position, destination Coords) bool {
	moveX := destination.X - position.X
	moveY := destination.Y - position.Y
	isFirstMove := p.Team == White && position.Y == 1 || p.Team == Black && position.Y == 6

	if moveX != 0 {
		return false
	}

	switch p.Team {

		case White :
			if moveY == 1 { return true }
			if moveY == 2 && isFirstMove { return true }

		case Black :
			if moveY == -1 { return true }
			if moveY == -2 && isFirstMove { return true }
	}

	return false
}

type Knight struct {
	Team Team
}

func (k Knight) String() string {
	if k.Team == White {
		return "♞"
	}

	return "♘"
}
func (k Knight) ValidateMove(position, destination Coords) bool {
	moveX := destination.X - position.X
	moveY := destination.Y - position.Y

	if absInt(moveX) == 3 && absInt(moveY) == 1 {
		return true
	}

	if absInt(moveX) == 1 && absInt(moveY) == 3 {
		return true
	}

	return false
}

type Bishop struct {
	Team Team
}

func (b Bishop) String() string {
	if b.Team == White {
		return "♝"
	}

	return "♗"
}

func (b Bishop) ValidateMove(position, destination Coords) bool {
	moveX := destination.X - position.X
	moveY := destination.Y - position.Y

	if absInt(moveX) == absInt(moveY) {
		return true
	}

	return false
}

type Rook struct {
	Team Team
}

func (c Rook) String() string {
	if c.Team == White {
		return "♜"
	}

	return "♖"

}

func (c Rook) ValidateMove(position, destination Coords) bool {
	moveX := destination.X - position.X
	moveY := destination.Y - position.Y

	if (absInt(moveX) == 0) != (absInt(moveY) == 0) {
		return true
	}

	return false
}

type Queen struct {
	Team Team
}

func (q Queen) String() string {
	if q.Team == White {
		return "♛"
	}

	return "♕"
}
func (q Queen) ValidateMove(position, destination Coords) bool {
	moveX := destination.X - position.X
	moveY := destination.Y - position.Y

	if absInt(moveX) == absInt(moveY) {
		return true
	}

	if (absInt(moveX) == 0) != (absInt(moveY) == 0) {
		return true
	}

	return false
}

type King struct {
	Team Team
}

func (k King) String() string {
	if k.Team == White {
		return "♚"
	}

	return "♔"
}

func (k King) ValidateMove(position, destination Coords) bool {
	moveX := destination.X - position.X
	moveY := destination.Y - position.Y

	if absInt(moveX) <= 1 || absInt(moveY) <= 1 {
		return true
	}

	return false
}
