package domain

import "fmt"

type Coords struct {
	X int
	Y int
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
