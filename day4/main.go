package main

import (
	"fmt"
	"os"
	"strings"
)

type vec2d struct {
	x int
	y int
}

var neighborOffsets []vec2d = []vec2d{{-1, -1}, {-1, 0}, {-1, 1}, {0, -1}, {0, 1}, {1, -1}, {1, 0}, {1, 1}}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	var rolls [][]bool
	var moveableRolls int = 0
	var rollsToRemove []vec2d

	rows := strings.Split(string(file), "\r\n")
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		var rollRow []bool

		for _, char := range row {
			rollRow = append(rollRow, char == '@')
		}

		rolls = append(rolls, rollRow)

	}

	for {
		for _, pos := range rollsToRemove {
			rolls[pos.y][pos.x] = false
		}

		rollsToRemove = rollsToRemove[:0]

		for y := range rolls {
			for x := range rolls[y] {
				if hasRoll(rolls, x, y) {
					var numNeighbors int = 0
					for _, d := range neighborOffsets {
						if hasRoll(rolls, x+d.x, y+d.y) {
							numNeighbors += 1
						}
					}
					if numNeighbors < 4 {
						moveableRolls += 1
						rollsToRemove = append(rollsToRemove, vec2d{x, y})
					}
				}
			}
		}
		if len(rollsToRemove) == 0 {
			break
		}
	}

	fmt.Println(moveableRolls)

}

func hasRoll(grid [][]bool, x, y int) bool {
	if y < 0 || y >= len(grid) {
		return false
	}
	if x < 0 || x >= len(grid[y]) {
		return false
	}
	return grid[y][x]
}
