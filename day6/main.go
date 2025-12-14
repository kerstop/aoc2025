package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.Trim(string(file), "\r\n "), "\r\n")

	var nums [][]int64
	var ops []rune

	for linesI := range lines {
		line := lines[linesI]

		if linesI < len(lines)-1 {
			nums = append(nums, []int64{})
			var s string = ""

			for i := 0; i < len(line); i++ {

				for i < len(line) && line[i] == ' ' {
					i++
				}

				for i < len(line) && line[i] != ' ' {
					s = s + string(line[i])
					i++
				}

				n, err := strconv.ParseInt(s, 10, 0)
				if err != nil {
					panic(err)
				}
				s = ""

				nums[linesI] = append(nums[linesI], n)

			}

		} else {

			for i := 0; i < len(line); i++ {
				for line[i] == ' ' {
					i++
				}

				ops = append(ops, rune(line[i]))

			}
		}

	}

	var runningTotal int64

	for i := range ops {
		n := nums[0][i]
		for j := 1; j < len(nums); j++ {
			if ops[i] == '*' {
				n *= nums[j][i]
			}
			if ops[i] == '+' {
				n += nums[j][i]
			}
			if ops[i] == '-' {
				n -= nums[j][i]
			}
			if ops[i] == '/' {
				n /= nums[j][i]
			}
		}
		runningTotal += n
	}

	fmt.Println(runningTotal)

}
