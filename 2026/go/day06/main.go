package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	"slices"
)

type Light struct {
	id int
	neighbors []int
}


func main() {
	start := time.Now()

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	lights := make(map[int]Light)
	for scanner.Scan() {
		line := scanner.Text()
		items := strings.Split(line, "-")
		id, err := strconv.Atoi(items[0])
		if err != nil {
			log.Fatal(err)
		}
		tmpLight := Light{id: id}
		for _, neighbor := range strings.Split(items[1], ",") {
			neightborId, err := strconv.Atoi(neighbor)
			if err != nil {
				log.Fatal(err)
			}
			tmpLight.neighbors = append(tmpLight.neighbors, neightborId)
		}
		lights[id] = tmpLight
	}
	// go through each light and add each lights id to the list of neighbors for each light 
	for _, light := range lights {
		for _, neighborId := range light.neighbors {
			neighborLight := lights[neighborId]
			if slices.Contains(neighborLight.neighbors, light.id) {
				continue
			}
			neighborLight.neighbors = append(neighborLight.neighbors, light.id)
			neighborLight.id = neighborId
			lights[neighborId] = neighborLight
		}
	}
	pt1 := time.Now()
	pt1_res, allDistances := part1(lights)
	fmt.Println("Part 1 Result: ", pt1_res)
	fmt.Println("Pt1 Time:", pt1.Sub(start))
	pt2 := time.Now()
	pt2_res := part2(lights, allDistances)
	fmt.Println("Part 2 Result: ", pt2_res)
	fmt.Println("Pt2 Time:", pt2.Sub(pt1))
}

func part1(lights map[int]Light) (int, map[int]map[int]int) {
	corners := []Light{}
	for _, light := range lights {
		if len(light.neighbors) == 2 {
			corners = append(corners, light)
		}
	}
	// for each corner (4) do bfs to find the shortest path to everywhere
	// the node that is equal length from all corners is the center node
	recordedDistances := make(map[int]map[int]int)
	for _, corner := range corners {
		// do bfs to find the shortest path to all other nodes, while recording the distance from the corner to each node
		steps := 1
		visited := make(map[int]int)
		queue := []int{corner.id}
		visited[corner.id] = steps
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			steps = visited[current] + 1
			for _, neighbor := range lights[current].neighbors {
				if _, ok := visited[neighbor]; !ok {
					visited[neighbor] = steps
					queue = append(queue, neighbor)
				}
			}
		}
		recordedDistances[corner.id] = visited
	}
	for cornerId, distances := range recordedDistances {
		// find the item in distances that is equal to all other corners distances
		for nodeId, distance := range distances {
			equal := true
			for otherCornerId, otherDistances := range recordedDistances {
				if otherCornerId == cornerId {
					continue
				}
				if otherDistance, ok := otherDistances[nodeId]; !ok || otherDistance != distance {
					equal = false
					break
				}
			}
			if equal {
				return nodeId, recordedDistances
			}
		}
	}
	return -1, recordedDistances
}

type Pos struct {
	id int
	x int
	y int
}
func part2(lights map[int]Light, allDistances map[int]map[int]int) string {
	// between each known position we move 18 left and 29 up
	// this can be used to figure out where each corner is
	pos1 := Pos{id: 1, x: 47, y: 30}
	pos2 := Pos{id: 2, x: 29, y: 59}

	//targetId := 2026

	topLeft := Light{}
	botLeft:= Light{}
	// opposite corners dont give more info
	// topRight:= Light{}
	// botRight:= Light{}

	dx := pos2.x - pos1.x
	dy := pos2.y - pos1.y

	// Corner       | left       | up        | Distance change
	// Bottom-left  | 18 closer  |29 farther | +11
	// Top-left     | 18 closer  |29 closer  | -47
	// Bottom-right | 18 farther |29 farther | +47
	// Top-right    | 18 farther | 29 closer | −11

	for cornerid, distances := range allDistances {
		// distance from corner to pos1 and pos2
		distanceToP1 := distances[pos1.id]
		distanceToP2 := distances[pos2.id]

		change := distanceToP2 - distanceToP1
		 
		// fmt.Println("Change: ", change )

		switch change { // using the logic from the table above:
		case dx + dy:
			botLeft = lights[cornerid]
		case dx - dy:
			topLeft = lights[cornerid]
		case -dx + dy:
			continue
			// botRight = lights[cornerid]
		case -dx - dy:
			continue
			// topRight = lights[cornerid]
		default:
			continue
		}
		
	}
	
	targetId := 2026
	// from corner to pos1 and target
	bottomLeftTo1, okBL1 := allDistances[botLeft.id][pos1.id]
	bottomLeftToTarget, okBLTarget := allDistances[botLeft.id][targetId]

	// from corner to post1 and target
	topLeftTo1, okTL1 := allDistances[topLeft.id][pos1.id]
	topLeftToTarget, okTLTarget := allDistances[topLeft.id][targetId]

	if !okBL1 || !okBLTarget || !okTL1 || !okTLTarget {
		log.Fatal("Could not find distances for corners")
	}

	sum := pos1.x + pos1.y + (bottomLeftToTarget - bottomLeftTo1) // x + y
	diff := pos1.x - pos1.y + (topLeftToTarget - topLeftTo1) // x - y
	// sum + diff = 2x
	// y = sum - x
	
	x := (sum + diff) / 2
	y := sum - x

	return fmt.Sprintf("%d,%d", x, y)
}
