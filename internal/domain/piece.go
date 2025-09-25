package domain

type Team int

const (
	White Team = iota
	Black
)

func abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}

func incrementAbs(n *int) {
	if *n < 0 {
		*n--
	} else if *n > 0 {
		*n++
	}
}

type Piece interface {
	Team() Team
	String() string
	Position() Coords
	IsEnemy(team Team) bool
	IsAlly(team Team) bool
	SetPosition(coords Coords)
	CanMoveTo(destination Coords) bool
}

func NewPiece(id interface{}, board *Board, position Coords, team Team) Piece {
	idInt, ok := id.(int)
	if ok {
		switch idInt {

			case 0 :
				return &Rook{ board : board, position : position, team : team }

			case 1 :
				return &Knight{ board : board, position : position, team : team  }

			case 2 :
				return &Bishop{ board : board, position : position, team : team  }

			case 3 :
				return &Queen{ board : board, position : position, team : team  }

			case 4 :
				return &King{ board : board, position : position, team : team  }

		}
	}

	idStr, ok := id.(string)
	if ok {
		switch idStr {

			case "pawn" :
				return &Pawn{ board : board, position : position, team : team  }

			case "knight" :
				return &Knight{ board : board, position : position, team : team  }

			case "bishop" :
				return &Bishop{ board : board, position : position, team : team  }

			case "rook" :
				return &Rook{ board : board, position : position, team : team  }

			case "queen" :
				return &Queen{ board : board, position : position, team : team  }

			case "king" :
				return &King{ board : board, position : position, team : team  }

		}
	}

	return nil
}
