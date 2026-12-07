package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
	"strconv"
	"strings"
	"sort"
)

type Position struct {
	name string
	x int
	y int
}

func main() {
	start := time.Now()

	pt1 := time.Now()
	positions, queue := part1()
	fmt.Println("Part 1: ", positions["SHOVEL"])
	fmt.Println("Pt1 Time:", pt1.Sub(start))
	pt2 := time.Now()
	posX := part2(positions, queue)
	fmt.Println("Pt2 Time:", pt2.Sub(pt1))
	fmt.Println("Part 2: ", posX)
}

func part1() (map[string]Position, [][]string) {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// map of known positions
	// queue for processing unknown positions after initial loop
	positions := make(map[string]Position)
	queue := [][]string{}
	for scanner.Scan() {
		line := scanner.Text()
		instructions := strings.Split(line, " ")

		posName := instructions[0]

		// fmt.Println("Instructions: ", instructions)
		if instructions[1] == "is" && instructions[2] == "at" {
			tmpPos := isAt(instructions)
			positions[posName] = tmpPos
			
		}
		if instructions[1] == "is" && instructions[2] == "between" {
			tmpPos, ok := isBetween(instructions, positions)
			if ok {
				positions[tmpPos.name] = tmpPos
			} else {
				queue = append(queue, instructions)
			}
		}
		if instructions[1] == "is" && instructions[3] == "from" {
			tmpPos, ok:= isFrom(instructions, positions)
			if !ok {
				queue = append(queue, instructions)
				continue
			}
			positions[tmpPos.name] = tmpPos
		} 
	}
	queueLength := len(queue)
	for queueLength > 0 {
		currPositions := len(positions)

		tmpQueue := [][]string{}
		for _, instructions := range queue {
			if instructions[1] == "is" && instructions[2] == "between" {
				tmpPos, ok := isBetween(instructions, positions)
				if ok {
					positions[tmpPos.name] = tmpPos
				} else {
					tmpQueue = append(tmpQueue, instructions)
				}
			}
			if instructions[1] == "is" && instructions[3] == "from" {
				tmpPos, ok := isFrom(instructions, positions)
				if !ok {
					tmpQueue = append(tmpQueue, instructions)
					continue
				}
				positions[tmpPos.name] = tmpPos
			} 
		}
		queue = tmpQueue
		queueLength = len(queue)
		newPositions := len(positions)
		if newPositions == currPositions {
			//fmt.Println("No new positions found, something is wrong")
			//fmt.Printf("Cannot resolve: %v\n", tmpQueue)
			break
		}
	}
	// part2 requires finding 2 positions that can be solved with each other
	return positions, queue

}

type Equation struct {
	coefficients map[string]float64
	x, y float64
}

// walking through each step with AI assistance, this 
// problem is tricky tricky
func part2(positions map[string]Position, queue [][]string) Position {
	// time to learn about gaussian elimination
	rows := []Equation{}
	
	for _, operation := range queue {
		row := Equation{coefficients: make(map[string]float64)}
		if operation[2] == "between" {
			// A is between B and C
			// A = (B + C) / 2
			// 2A - B - C = 0
			row.coefficients[operation[0]] += 2
			row.coefficients[operation[3]] -= 1
			row.coefficients[operation[5]] -= 1
			row.x = 0
			row.y = 0
		}
		if operation[3] == "from" {
			// A is +x,+y from B
			// A = B + (x,y)
			// A - B = (x,y)
			row.coefficients[operation[0]] += 1
			row.coefficients[operation[4]] -= 1
			offset := strings.Split(operation[2], ",")
			x, err := strconv.Atoi(offset[0])
			if err != nil {
				log.Fatal(err)
			}
			y, err := strconv.Atoi(offset[1])
			if err != nil {
				log.Fatal(err)
			}
			row.x = float64(x)
			row.y = float64(y)
		}
		// substitue known positions before appending
		for name, pos := range positions {
			if coeff, ok := row.coefficients[name]; ok {
				row.x -= coeff * float64(pos.x)
				row.y -= coeff * float64(pos.y)
				delete(row.coefficients, name)
			}
		}
		rows = append(rows, row)
	}
	names := map[string]bool{}
	for _, row := range rows {
		for name, coeff := range row.coefficients {
			if coeff != 0 {
				names[name] = true
			}
		}
	}
	variables := make([]string, 0, len(names))
	for name := range names {
		variables = append(variables, name)
	}
	sort.Strings(variables)
	
	usedPivots := map[int]bool{}
	pivotRows := map[string]int{}
	for _, variable := range variables {
		pivot := -1
		for i, row := range rows {
			if row.coefficients[variable] != 0 && !usedPivots[i] {
				pivot = i
				break
			}	
		}
		if pivot >= 0 {
			usedPivots[pivot] = true
			pivotRows[variable] = pivot
			// eliminate the variable from all other rows
			for i := range rows {
				if i == pivot {
					continue
				}
				factor := rows[i].coefficients[variable] / rows[pivot].coefficients[variable]
				if factor != 0 {
					for name, coefficient := range rows[pivot].coefficients {
    					rows[i].coefficients[name] -= factor * coefficient
					}
					rows[i].x -= factor * rows[pivot].x
					rows[i].y -= factor * rows[pivot].y
				}
				if i, ok := pivotRows["X"]; ok {
					row := rows[i]
					coeff := row.coefficients["X"]
					if coeff != 0 {
						x := row.x / coeff
						y := row.y / coeff
						positions["X"] = Position{name: "X", x: int(x), y: int(y)}
						return positions["X"]
					}
				}
			}
		}
	}
	return Position{}
}

func parseLine(line string) []string {
	instructions := strings.Split(line, " ")
	return instructions
}
func isAt(instructions []string) Position {
	posXY := strings.Split(instructions[3], ",")
	posX, err := strconv.Atoi(posXY[0])
	if err != nil {
		log.Fatal(err)
	}
	posY, err := strconv.Atoi(posXY[1])
	if err != nil {
		log.Fatal(err)
	}
	posName := instructions[0]
	tmpPos := Position{name: posName, x: posX, y: posY}
	return tmpPos
}
func isBetween(instructions []string, positions map[string]Position) (Position, bool) {
	posA, aKnown := positions[instructions[0]]
	posB, bKnown := positions[instructions[3]]
	posC, cKnown := positions[instructions[5]]

	tmpPos := Position{}
	// if B and C are known, we can find A
	if aKnown && bKnown && cKnown {
		return posA, true
	}
	if bKnown && cKnown && !aKnown {
		aX := (posB.x + posC.x) / 2
		aY := (posB.y + posC.y) / 2
		posName := instructions[0]
		tmpPos = Position{name: posName, x: aX, y: aY}
		return tmpPos, true
	}
	// if A and B are known, we can find C
	if aKnown && bKnown && !cKnown {
		cX := 2 * posA.x - posB.x 
		cY := 2 * posA.y - posB.y
		posName := instructions[5]
		tmpPos = Position{name: posName, x: cX, y: cY}
		return tmpPos, true
	}
	// if A and C are known, we can find B
	if aKnown && cKnown && !bKnown {
		bX := 2 * posA.x - posC.x
		bY := 2 * posA.y - posC.y
		posName := instructions[3]
		tmpPos = Position{name: posName, x: bX, y: bY}
		return tmpPos, true
	}

	return tmpPos, false
}
func isFrom(instructions []string, positions map[string]Position) (Position, bool) {
	posA, aKnown := positions[instructions[0]]
	posB, bKnown := positions[instructions[4]]
	if aKnown && bKnown {
		// both are known, nothing to do
		return posA, true
	}

	if !aKnown && !bKnown {
		// both are unknown, put in queue to process later
		return Position{}, false
	}
	offset := strings.Split(instructions[2], ",")

	offsetX, err := strconv.Atoi(offset[0])
	if err != nil {
		log.Fatal(err)
	}
	offsetY, err := strconv.Atoi(offset[1])
	if err != nil {
		log.Fatal(err)
	}
	tmpPos := Position{}
	if aKnown && !bKnown {
		// B = A - offset
		bName := instructions[4]
		bX:= posA.x - offsetX
		bY:= posA.y - offsetY
		tmpPos = Position{name: bName, x: bX, y: bY}
	}
	if !aKnown && bKnown {
		// A = B + offset
		aName := instructions[0]
		aX:= posB.x + offsetX
		aY:= posB.y + offsetY
		tmpPos = Position{name: aName, x: aX, y: aY}
	}

	return tmpPos, true
}
