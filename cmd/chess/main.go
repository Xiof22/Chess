package main

import (
	"fmt"
	"chess/internal/domain"
	"chess/internal/engine"
)

func emptyLine() {
	fmt.Println()
}

func printBoard(board *domain.Board) {
	fmt.Println()

	for y := domain.BoardSize-1 ; y >= 0 ; y-- {
		for x := 0 ; x < domain.BoardSize ; x++ {
			piece := board.Cells[x][y].Piece
			if piece != nil {
				fmt.Printf("%s ", piece)
			} else {
				fmt.Print("□ ")
			}
		}

		fmt.Println()
	}
}

func main() {
	g := game.NewGame()
	printBoard(g.Board)

	for {
		var positionStr, destinationStr string
		fmt.Print("Input position and destination :")

		_, err := fmt.Scanf("%s %s", &positionStr, &destinationStr)
		emptyLine()
		if err != nil {
			fmt.Println("Error:", err)
			emptyLine()
			continue
		}

		position, err := domain.NewCoordsFromString(positionStr)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		destination, err := domain.NewCoordsFromString(destinationStr)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		err = g.Move(position, destination)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		printBoard(g.Board)
	}
}




