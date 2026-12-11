package main

import (
	"fmt"
	"os"
)

var colorMap = map[byte]int{
	'r': 6,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func day2(part int) int {
	input, err := os.ReadFile("day2.in")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return 0
	}

	sol := 0
	if part == 1 {
		for _, b := range input {
			color, ok := colorMap[b]
			if !ok {
				// Only happens when new line/EOF
				continue
			}

			if sol%6 < color {
				sol += color - sol%6
			} else {
				sol += color - sol%6 + 6
			}

		}
	} else if part == 2 {
		fMap := [7]int{}

		for _, b := range input {
			color, ok := colorMap[b]
			if !ok {
				continue
			}

			fMap[color]++
		}

		lastCol := 6
		for color := 6; color >= 1; color-- {
			if fMap[color] > 0 {
				sol += (color - lastCol + 6) + 6*(fMap[color]-1)
				lastCol = color
			}
		}
	}
	return sol
}
