package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	banks := strings.Split(string(input), "\r\n")

	var joltage int = 0

	for _, bank := range banks {
		if len(bank) == 0 {
			continue
		}
		largestJoltage, _ := search_bank(bank, 12)
		fmt.Println(bank, "->", largestJoltage)
		j, err := strconv.ParseInt(largestJoltage, 10, 0)
		if err != nil {
			panic(err)
		}
		joltage += int(j)
	}
	fmt.Println("total:", joltage)
}

func search_bank(bank string, joltageLength int) (string, bool) {
	if joltageLength == 0 {
		return "", true
	}

	for first := 9; first >= 0; first -= 1 {
		_, restOfBank, found := strings.Cut(bank, strconv.Itoa(first))
		if found {
			joltageFound, valid := search_bank(restOfBank, joltageLength-1)
			if valid {
				return strconv.Itoa(first) + joltageFound, true
			}
		}
	}
	return "", false
}
