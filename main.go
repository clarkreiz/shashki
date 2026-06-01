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

		// cannot move 1 step backward
		if vy == 1 {
			return [8][8]Color{}, false
		}
		// cannot move onto a piece
		if state[ppos.endY][ppos.endX] != None {
			return [8][8]Color{}, false
		}

		// simple move
		if vy == -1 && absInit(vx) < 2 {
			return simpleMove(state, ppos, c), true
		}

		if vy == -2 && absInit(vx) == 2 {
			if state[ppos.endY - (vy / 2)][ppos.endX - (vx / 2)] == White {
				return take(state, ppos, c, vx, vy), true
			}
		}
	case Black:
		fmt.Println("Black turn")

		// Valid start position
		if c != state[ppos.startY][ppos.startX] {
			return [8][8]Color{}, false
		}

		// Validate end position
		//----------------------
		vx := ppos.endX - ppos.startX
		vy := ppos.endY - ppos.startY

		// cannot move 1 step backward
		if vy == -1 {
			return [8][8]Color{}, false
		}
		// cannot move onto a piece
		if state[ppos.endY][ppos.endX] != None {
			return [8][8]Color{}, false
		}

		// simple move
		if vy == 1 && absInit(vx) < 2 {
			return simpleMove(state, ppos, c), true
		}

		// taking
		if vy == 2 && absInit(vx) == 2 {
			if state[ppos.endY - (vy / 2)][ppos.endX - (vx / 2)] == White {
				return take(state, ppos, c, vx, vy), true
			}
		}

	}
	return state, false
}

func take(state [8][8]Color, ppos PiecePos, c Color, vx, vy int) [8][8]Color {
	state[ppos.startY][ppos.startX] = None
	state[ppos.endY][ppos.endX] = c
	state[ppos.endY - (vy / 2)][ppos.endX - (vx / 2)] = None
	return state
}

func simpleMove(state [8][8]Color, ppos PiecePos, c Color) [8][8]Color {
	state[ppos.startY][ppos.startX] = None
	state[ppos.endY][ppos.endX] = c
	return state
}

func main() {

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
	whomovesnext := White

	for {
		fmt.Println("  ", "A", "B", "C", "D", "E", "F", "G", "H")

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
				if nextBoard, ok := turn(whomovesnext, v, board); ok {
					board = nextBoard
					if whomovesnext == White {
						whomovesnext = Black
						fmt.Println("Next Black")
					} else {
						whomovesnext = White
						fmt.Println("Next White")
					}
				} else {
					fmt.Println(err)
				}

			}

		}
	}
}

func absInit(vx int) int {
	if vx < 0 {
		return -vx
	} else {
		return vx
	}
}

