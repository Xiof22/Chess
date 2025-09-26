package domain

import (
	"fmt"
	"errors"
	"strconv"
)

type Coords struct {
	X int
	Y int
}

func NewCoordsFromString(str string) (Coords, error) {
	var coords Coords
        if len(str) != 2 {
                return coords, errors.New("Invalid coordinates")
        }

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


func (c Coords) String() string {
	var x string

	switch c.X {

		case 0 :
			x = "a"

		case 1 :
			x = "b"

		case 2 :
			x = "c"

		case 3 :
			x = "d"

		case 4 :
			x = "e"

		case 5 :
			x = "f"

		case 6 :
			x = "g"

		case 7 :
			x = "h"

	}

	return fmt.Sprintf("%s%d", x, c.Y+1)
}

func (c Coords) IsValid() bool {
	if c.X < 0 || c.X >= BoardSize {
		return false
	}

	if c.Y < 0 || c.Y >= BoardSize {
		return false
	}

	return true
}
