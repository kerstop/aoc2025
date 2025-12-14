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
		panic("unable to read input")
	}

	code := 0
	position := 50

	for _, v := range strings.Split(string(input), "\r\n") {
		if len(v) == 0 {
			break
		}

		dir := -1
		if v[0:1] == "R" {
			dir = 1
		}

		delta, _ := strconv.ParseInt(v[1:], 10, 64)
		for i := 0; i < int(delta); i++ {
			position = position + dir

			if position == 100 {
				position = 0
			}
			if position == -1 {
				position = 99
			}
			if position == 0 {
				code += 1
			}
		}
	}

	fmt.Println("code", code)

}
