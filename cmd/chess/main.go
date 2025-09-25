package main

import (
	"fmt"
	"errors"
	"strconv"
	"chess/internal/domain"
	"chess/internal/engine"
)

func emptyLine() {
	fmt.Println()
}

func strToCoords(str string) (domain.Coords, error) {
	var coords domain.Coords
//	if len(str) != 2 {
//		return coords, errors.New("Unexpected coords format")
//	}

	row, column := string(str[1]), string(str[0])

	switch column {

		case "A", "a" :
			coords.X = 0

		case "B", "b" :
			coords.X = 1

		case "C", "c" :
			coords.X = 2

		case "D", "d" :
			coords.X = 3

		case "E", "e" :
			coords.X = 4

		case "F", "f" :
			coords.X = 5

		case "G", "g" :
			coords.X = 6

		case "H", "h" :
			coords.X = 7

		default :
			return coords, errors.New("Unexpected column")
	}

	y, err := strconv.Atoi(row)
	coords.Y = y - 1
	return coords, err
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

		position, err := strToCoords(positionStr)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		destination, err := strToCoords(destinationStr)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

//		fmt.Println("Input destination :")
//		fmt.Print("\tX, Y : ")
//		_, err = fmt.Scanf("%d, %d", &destination.X, &destination.Y)
//		emptyLine()
//		if err != nil {
//			fmt.Println("Error:", err)
//			emptyLine()
//			continue
//		}


		err = g.Move(position, destination)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		printBoard(g.Board)
	}
}




