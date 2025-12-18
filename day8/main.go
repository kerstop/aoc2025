package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type position struct {
	x float64
	y float64
	z float64
}

type junctionBox struct {
	position
	connections []*junctionBox
	circuit     int
}

var junctionBoxes []*junctionBox
var lastConnected1 *junctionBox
var lastConnected2 *junctionBox

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.Trim(string(file), "\r\n"), "\r\n")

	for i, line := range lines {
		newBox := new(junctionBox)
		pos := strings.Split(line, ",")
		x, err := strconv.ParseFloat(pos[0], 64)
		if err != nil {
			panic(err)
		}
		y, err := strconv.ParseFloat(pos[1], 64)
		if err != nil {
			panic(err)
		}
		z, err := strconv.ParseFloat(pos[2], 64)
		if err != nil {
			panic(err)
		}

		newBox.circuit = i
		newBox.x = x
		newBox.y = y
		newBox.z = z
		newBox.connections = []*junctionBox{}

		junctionBoxes = append(junctionBoxes, newBox)
	}

	for i := 0; true; i++ {
		if i%100 == 0 {
			fmt.Println(i, len(countCircuits()))
		}
		b1, b2 := findShortestConnection()
		b1.connect(b2)

		if len(countCircuits()) == 1 {
			break
		}
	}

	fmt.Printf("%f\r\n", lastConnected1.x*lastConnected2.x)

}

func countCircuits() map[int]int {
	junctionBoxesInCircuit := map[int]int{}

	for _, j := range junctionBoxes {
		junctionBoxesInCircuit[j.circuit] += 1
	}
	return junctionBoxesInCircuit
}

func (b1 *junctionBox) connect(b2 *junctionBox) {
	lastConnected1 = b1
	lastConnected2 = b2
	b1.connections = append(b1.connections, b2)
	b2.connections = append(b2.connections, b1)
	var oldCircuit = b2.circuit

	for _, c := range junctionBoxes {
		if c.circuit == oldCircuit {
			c.circuit = b1.circuit
		}
	}
}

func findShortestConnection() (*junctionBox, *junctionBox) {

	var b1 *junctionBox
	var b2 *junctionBox
	var smallestDistance float64 = math.Inf(1)

	for i := 0; i < len(junctionBoxes); i++ {
		for j := i + 1; j < len(junctionBoxes); j++ {
			if junctionBoxes[i].isConnected(junctionBoxes[j]) {
				continue
			}

			distance := junctionBoxes[i].distanceTo(junctionBoxes[j])

			if distance < smallestDistance {
				smallestDistance = distance
				b1 = junctionBoxes[i]
				b2 = junctionBoxes[j]
			}

		}
	}
	return b1, b2
}

func (b1 *junctionBox) distanceTo(b2 *junctionBox) float64 {
	return math.Sqrt(math.Pow(b1.x-b2.x, 2) + math.Pow(b1.y-b2.y, 2) + math.Pow(b1.z-b2.z, 2))
}

func (b1 *junctionBox) isConnected(b2 *junctionBox) bool {
	for _, connection := range b1.connections {
		if connection == b2 {
			return true
		}
	}
	return false
}
