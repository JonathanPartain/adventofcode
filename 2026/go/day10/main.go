package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
	"strings"
)

func main() {
	pt1 := time.Now()

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	puzzles := [][][]string{}
	puzzleIndex := 0
	lineIndex := 0
	
	for scanner.Scan() {
		line := scanner.Text()
		if puzzleIndex >= len(puzzles) {
			newPuzzle := make([][]string, len(line))
			puzzles = append(puzzles, newPuzzle)
		}
		if line == "" {
			puzzleIndex++
			lineIndex = 0
			continue
		}
		
		charList := strings.Split(line, "")
		puzzles[puzzleIndex][lineIndex] = append(puzzles[puzzleIndex][lineIndex], charList...)
		lineIndex++
	}
	p1Time := time.Now()
	// Part 1 logic here
	part1Result := part1(puzzles)
	fmt.Println("Part 1 Result:", part1Result)
	fmt.Println("Pt1 Time:", p1Time.Sub(pt1))

	pt2 := time.Now()
	// Part 2 logic here
	part2Result := part2(puzzles) // Assuming part2 uses the same logic for now
	p2Time := time.Now()
	fmt.Println("Pt2 Time:", p2Time.Sub(pt2))
	
}

func part1(puzzles [][][]string) int {
	// shelterPositions := [][2]int{}

	instructions := 1
	for _, puzzle := range puzzles {
		instructions *= solvePuzzle(puzzle)
	}
	return instructions
}

func solvePuzzle(puzzle [][]string) int {
	startPos := [][2]int{}
	// Find the starting position in the puzzle
	for i, row := range puzzle {
		for j, char := range row {
			if char == "@" {
				sp := [2]int{i, j}
				startPos = append(startPos, sp)

			}
		}
	}
	instructions := 0
	for _, pos := range startPos {
		steps, _ := bfs(puzzle, pos)
		instructions += steps
	}
	return instructions
}

func bfs(puzzle [][]string, start [2]int) (int, [2]int) {
	// BFS implementation to find the shortest path to the shelter
	queue := [][2]int{start}
	visited := make(map[[2]int]bool)
	visited[start] = true
	steps := 0

	// If queue is not empty, continue searching
	for len(queue) > 0 {
		nextQueue := [][2]int{}
		for _, pos := range queue {
			if puzzle[pos[0]][pos[1]] == "S" {
				return steps, pos
			}
			// all directions
			for _, dir := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				newPos := [2]int{pos[0] + dir[0], pos[1] + dir[1]}
				// verify in bounds and not visitd, and not a wall 
				if newPos[0] >= 0 && newPos[0] < len(puzzle) && newPos[1] >= 0 && newPos[1] < len(puzzle[0]) {
					if !visited[newPos] && puzzle[newPos[0]][newPos[1]] != "#" {
						visited[newPos] = true
						nextQueue = append(nextQueue, newPos)
					}
				}
			}
		}
		// Move to the next level of BFS
		queue = nextQueue
		steps++
	}
	return -1, [2]int{-1, -1} // No path found
}

func part2(puzzles [][][]string) int {
	for _, puzzle := range puzzles {
		// solve each puzzle with the same instructions for all positions
		// solveRegion(puzzle)
	}
	return 0
}

