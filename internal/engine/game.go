package game

import (
	"fmt"
	"errors"
	"chess/internal/domain"
)

func alert(agressor domain.Piece, coords domain.Coords) {
	fmt.Printf("Exposed for %s from (%s)\n", agressor, agressor.Position())
}

type Game struct {
	Board *domain.Board
	Turn domain.Team
}

func NewGame() *Game {
	board := domain.NewBoard()

	return &Game{
		Board : board,
		Turn : domain.White,
	}
}

func (g *Game) switchTurn() {
	switch g.Turn {

		case domain.White :
			g.Turn = domain.Black

		case domain.Black :
			g.Turn = domain.White

	}
}

func (g *Game) diagsAreSafe(diags ...[]domain.Coords) bool {
	for _, diag := range diags {
		for index, coords := range diag {
			if g.Board.IsEmpty(coords) {
				continue
			}

			cell := g.Board.Cell(coords)

			if cell.HasAlly(g.Turn) {
				break
			}

			switch p := cell.Piece.(type) {

				case *domain.Pawn, *domain.King :
					if index == 0 {
						alert(p, coords)
						return false
					}

				case *domain.Bishop :
					alert(p, coords)
					return false

				case *domain.Queen :
					alert(p, coords)
					return false

			}

			break
		}
	}

	return true
}

func (g *Game) linesAreSafe(lines ...[]domain.Coords) bool {
	for _, line := range lines {

		for index, coords := range line {
			if g.Board.IsEmpty(coords) {
				continue
			}

			cell := g.Board.Cell(coords)

			if cell.HasAlly(g.Turn) {
				break
			}

			switch p := cell.Piece.(type) {

				case *domain.King :
					if index == 0 {
						alert(p, coords)
						return false
					}

				case *domain.Rook :
					alert(p, coords)
					return false

				case *domain.Queen :
					alert(p, coords)
					return false

			}

			break
		}
	}

	return true
}

func (g *Game) noKnightThreat(knightRange []domain.Coords) bool {
	for _, coords := range knightRange {
		cell := g.Board.Cell(coords)
		if cell.IsEmpty() {
			continue
		}

		knight, ok := cell.Piece.(*domain.Knight)
		if ok && knight.IsEnemy(g.Turn) {
			alert(knight, coords)
			return false
		}
	}

	return true
}

func (g *Game) isExposed(position domain.Coords) bool {
	var coords domain.Coords
	var (
		up_left []domain.Coords
		up []domain.Coords
		up_right []domain.Coords
		left []domain.Coords
		right []domain.Coords
		down_left []domain.Coords
		down []domain.Coords
		down_right []domain.Coords
		knightRange []domain.Coords
	)

	for i := 1 ;; i++ {
		counter := 0
		coords.X = position.X - i
		coords.Y = position.Y + i

		if coords.IsValid() {
			up_left = append(up_left, coords)
			counter++
		}

		coords.X = position.X
		coords.Y = position.Y + i

		if coords.IsValid() {
			up = append(up, coords)
			counter++
		}

		coords.X = position.X + i
		coords.Y = position.Y + i

		if coords.IsValid() {
			up_right = append(up_right, coords)
			counter++
		}

		coords.X = position.X - i
		coords.Y = position.Y

		if coords.IsValid() {
			left = append(left, coords)
			counter++
		}

		coords.X = position.X + i
		coords.Y = position.Y

		if coords.IsValid() {
			right = append(right, coords)
			counter++
		}

		coords.X = position.X - i
		coords.Y = position.Y - i

		if coords.IsValid() {
			down_left = append(down_left, coords)
			counter++
		}

		coords.X = position.X
		coords.Y = position.Y - i

		if coords.IsValid() {
			down = append(down, coords)
			counter++
		}

		coords.X = position.X + i
		coords.Y = position.Y - i

		if coords.IsValid() {
			down_right = append(down_right, coords)
			counter++
		}

		if counter == 0 {
			break
		}
	}

	for i := -2 ; i <= 2 ; i++ {
		if i == 0 { continue }

		for j := -2 ; j <=2 ; j++ {
			if j == 0 || i == j || i == -j{ continue }

			coords.X = position.X + i
			coords.Y = position.Y + j

			if coords.IsValid() {
				knightRange = append(knightRange, coords)
			}
		}
	}

	diagExposed := !g.diagsAreSafe(up_left, up_right, down_left, down_right)
	lineExposed := !g.linesAreSafe(up, down, left, right)
	knightDanger := !g.noKnightThreat(knightRange)

	return diagExposed || lineExposed || knightDanger
}

func (g *Game) ValidateMove(position, destination domain.Coords) error {
	if !position.IsValid() || !destination.IsValid() {
		return errors.New("Invalid coordinates")
	}

	positionCell := g.Board.Cell(position)
	destinationCell := g.Board.Cell(destination)

	if positionCell.IsEmpty() || positionCell.HasEnemy(g.Turn) {
		return errors.New("There are no your pieces at this position")
	}

	if destinationCell.HasAlly(g.Turn) {
		return errors.New("Destination is already occupied with your piece")
	}

	if !positionCell.Piece.CanMoveTo(destination) {
		return errors.New("Piece can't move there")
	}

	return nil
}

func (g *Game) Move(position, destination domain.Coords) error {
	err := g.ValidateMove(position, destination)
	if err != nil {
		return err
	}

	positionCell := g.Board.Cell(position)
	destinationCell := g.Board.Cell(destination)

	destinationCell.PutPiece(positionCell.Piece)
	destinationCell.Piece.SetPosition(destination)
	ok := positionCell.RemovePiece()
	if !ok {
		return errors.New("Piece removing error")
	}

	if g.isExposed(destination) {
		fmt.Println(destination, "is under attack!")
	} else {
		fmt.Println(destination, "is safe")
	}

	g.switchTurn()
	return nil
}
