package main

import (
	"fmt"
	"chess/internal/domain"
)

func main() {
	b := domain.NewBoard()
	printBoard(b)
}

func printBoard(board *domain.Board) {
	for y := domain.BoardSize-1 ; y >= 0 ; y-- {
		for x := 0 ; x < domain.BoardSize ; x++ {
			piece := board.Cells[x][y].Piece
			if piece != nil {
				fmt.Printf("%s ", piece)
			} else {
				if x % 2 == y % 2 {
					fmt.Print("□ ")
				} else {
					fmt.Print("■ ")
				}
			}
		}

		fmt.Println()
	}
}
