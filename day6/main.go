package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type columnStart struct {
	position int
	op       rune
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.Trim(string(file), "\r\n"), "\r\n")

	var columns []columnStart

	for i, c := range lines[len(lines)-1] {
		if c != ' ' {
			columns = append(columns, columnStart{i, c})
		}
	}

	var runningTotal int64

	for columnIndex, column := range columns {
		startOfColumn := column.position

		var endOfColumn int
		if columnIndex == len(columns)-1 {
			endOfColumn = len(lines[len(lines)-1])
		} else {
			endOfColumn = columns[columnIndex+1].position - 1
		}

		var columnTotal int64
		if column.op == '*' {
			columnTotal = 1
		}

		for numToParse := endOfColumn - 1; numToParse >= startOfColumn; numToParse-- {
			var s string
			for i := 0; i < len(lines)-1; i++ {
				if c := lines[i][numToParse]; c != ' ' {
					s += string(c)
				}
			}

			n, err := strconv.ParseInt(s, 10, 0)
			if err != nil {
				panic(err)
			}

			if column.op == '+' {
				columnTotal += n
			}
			if column.op == '*' {
				columnTotal *= n
			}

		}

		runningTotal += columnTotal

		fmt.Printf("Column %d value %d\r\n", columnIndex, columnTotal)

	}

	fmt.Println(runningTotal)
}
