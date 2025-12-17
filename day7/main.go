package main

import (
	"fmt"
	"os"
	"strings"
)

const splitter int = -2
const openSpace int = 0

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.Trim(string(file), "\r\n"), "\r\n")
	spaces := [][]int{}
	for i := range lines {
		spaces = append(spaces, []int{})
		for j := range lines[i] {
			element := 0
			if lines[i][j] == '^' {
				element = splitter
			}
			if lines[i][j] == 'S' {
				element = 1
			}
			spaces[i] = append(spaces[i], element)

		}
	}

	var timesSplit int

	for lineIndex := range spaces {
		for spaceIndex := range spaces[lineIndex] {

			if lineIndex == 0 {
				continue
			} else {

				if spaces[lineIndex][spaceIndex] >= 0 && spaces[lineIndex-1][spaceIndex] > 0 {
					spaces[lineIndex][spaceIndex] += spaces[lineIndex-1][spaceIndex]
				}

				if spaces[lineIndex][spaceIndex] == splitter && spaces[lineIndex-1][spaceIndex] > 0 {
					timesSplit += 1
					spaces[lineIndex][spaceIndex-1] += spaces[lineIndex-1][spaceIndex]
					spaces[lineIndex][spaceIndex+1] += spaces[lineIndex-1][spaceIndex]
				}

			}
		}
		//p(spaces)
	}

	var beamCount int
	var timelines int

	for _, pos := range spaces[len(spaces)-1] {
		if pos > 0 {
			beamCount += 1
			timelines += pos
		}
	}
	fmt.Println("Times Split:", timesSplit)
	fmt.Println("Beams At End:", beamCount)
	fmt.Println("Timelines:", timelines)

}

func p(spaces [][]int) {
	for lineIndex := range spaces {
		for spaceIndex := range spaces[lineIndex] {
			if spaces[lineIndex][spaceIndex] >= 0 {
				fmt.Printf("%2d", spaces[lineIndex][spaceIndex])
			} else {
				fmt.Printf(" ^")
			}
		}
		fmt.Println()
	}
	fmt.Println()
}
