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
	inputStr := strings.Trim(string(input), "\r\n")

	var agg int = 0

	for _, l := range strings.Split(inputStr, ",") {
		r := strings.Split(l, "-")
		start, err := strconv.ParseInt(r[0], 10, 0)
		if err != nil {
			panic(err)
		}
		end, err := strconv.ParseInt(r[1], 10, 0)
		if err != nil {
			panic(err)
		}
		for i := start; i <= end; i++ {
			if isInvalid(int(i)) {
				fmt.Println("invalid", i)
				agg += int(i)
			} else {
				//fmt.Println("valid  ", i)
			}
		}
	}

	fmt.Println(agg)

}

func isInvalid(id int) bool {
	idStr := fmt.Sprint(id)
	for i := 1; i <= len(idStr)/2; i++ {
		pattern := idStr[0:i]
		searchStr := idStr
		matches := true
		for len(searchStr) > 0 && matches {
			if len(searchStr) >= len(pattern) && searchStr[0:len(pattern)] == pattern {
				searchStr = searchStr[len(pattern):]
			} else {
				matches = false
			}
		}
		if matches {
			return true
		}
	}
	return false
}
