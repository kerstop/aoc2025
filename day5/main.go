package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type idRange struct {
	start int64
	end   int64
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	sections := strings.SplitN(string(file), "\r\n\r\n", 2)
	idRangesString := sections[0]
	ingredientsToCheck := sections[1]

	var idRanges []idRange
	var numFresh int
	var numFreshIds int64

	for _, r := range strings.Split(idRangesString, "\r\n") {
		if len(r) == 0 {
			continue
		}

		v := strings.Split(r, "-")

		n1, err := strconv.ParseInt(v[0], 10, 0)
		if err != nil {
			panic(err)
		}
		n2, err := strconv.ParseInt(v[1], 10, 0)
		if err != nil {
			panic(err)
		}

		idRanges = append(idRanges, idRange{n1, n2})
	}

	for {
		fmt.Println(idRanges)
		var didDedupe bool
		idRanges, didDedupe = deDupe(idRanges)
		if !didDedupe {
			break
		}
	}

	for _, r := range idRanges {
		numFreshIds += r.end - r.start + 1
	}

	fmt.Println("Total fresh ids:", numFreshIds)

	for _, ingredientStr := range strings.Split(ingredientsToCheck, "\r\n") {
		if len(ingredientStr) == 0 {
			continue
		}

		ingredient, err := strconv.ParseInt(ingredientStr, 10, 0)
		if err != nil {
			panic(err)
		}
		for _, r := range idRanges {
			if ingredient >= r.start && ingredient <= r.end {
				numFresh += 1
				break
			}
		}
	}

	fmt.Println("Fresh ingredients:", numFresh)

}

func deDupe(ranges []idRange) (outRanges []idRange, didDeDupe bool) {
	for i := 0; i < len(ranges); i++ {
		for j := i + 1; j < len(ranges); j++ {
			range1 := &ranges[i]
			range2 := &ranges[j]
			if range1.start <= range2.end && range2.start <= range1.end {
				ranges[i] = idRange{min(range1.start, range2.start), max(range2.end, range1.end)}
				return append(ranges[:j], ranges[j+1:]...), true
			}
		}
	}
	return ranges, false
}
