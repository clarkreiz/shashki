package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Color = uint8

const (
	None Color = iota
	White
	Black
)

type PiecePos struct {
	startX, startY int
	endX, endY     int
}

func parseMove(input string) (PiecePos, error) {
	cleaned := strings.ReplaceAll(input, " ", "")

	parts := strings.Split(cleaned, "->")
	if len(parts) != 2 {
		return PiecePos{}, fmt.Errorf("error, this is not a piece like 'D3 -> C4'")
	}

	startStr := parts[0]
	endStr := parts[1]

	startX := int(strings.ToUpper(startStr)[0] - 'A')
	startY := int(startStr[1] - '1')

	endX := int(strings.ToUpper(endStr)[0] - 'A')
	endY := int(endStr[1] - '1')

	return PiecePos{
		startX: startX,
		startY: startY,
		endX:   endX,
		endY:   endY,
	}, nil
}

func turn(c Color, ppos PiecePos, state [8][8]Color) ([8][8]Color, bool) {
	switch c {
	case None:
		return [8][8]Color{}, false
	case White:
		fmt.Println("White turn")

		// Validate start position
		// -----------------------
		if c != state[ppos.startY][ppos.startX] {
			return [8][8]Color{}, false
		}

		// Validate end position
		//----------------------
		vx := ppos.endX - ppos.startX
		vy := ppos.endY - ppos.startY

		// cannot move to 1 step back
		if vy == 1 {
			return [8][8]Color{}, false
		}
		if vy == -1 {
			if state[ppos.endY][ppos.endX] != None {
				return [8][8]Color{}, false
			} else {
				return newState(state, ppos, c), true
			}
		}

		fmt.Printf("vx :%d\n", vx)
		fmt.Printf("vy :%d\n", vy)
	case Black:
		fmt.Println("Black turn")

		// Valid start position
		if c != state[ppos.startY][ppos.startX] {
			return [8][8]Color{}, false
		}
	}

	return state, false
}

func newState(state [8][8]Color, ppos PiecePos, c Color) [8][8]Color {
	state[ppos.startY][ppos.startX] = None
	state[ppos.endY][ppos.endX] = c
	return state
}

func main() {

	for {
		fmt.Println("  ", "A", "B", "C", "D", "E", "F", "G", "H")
		board := [8][8]Color{
			{0, 2, 0, 2, 0, 2, 0, 2},
			{2, 0, 2, 0, 2, 0, 2, 0},
			{0, 2, 0, 2, 0, 2, 0, 2},
			{0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0},
			{1, 0, 1, 0, 1, 0, 1, 0},
			{0, 1, 0, 1, 0, 1, 0, 1},
			{1, 0, 1, 0, 1, 0, 1, 0},
		}

		for i, k := range board {
			fmt.Println(i+1, k)
		}
		scanner := bufio.NewScanner(os.Stdin)

		fmt.Print("Select your turn, example: D3 -> C4\n")

		if scanner.Scan() {
			text := scanner.Text()

			fmt.Println("your turn:", text)

			if v, err := parseMove(text); err != nil {
				fmt.Println(err)
			} else {
				if _, ok := turn(White, v, board); ok {
					fmt.Println(" Ok good")
				} else {
					fmt.Println("no turn")
				}

			}

		}
	}
}
