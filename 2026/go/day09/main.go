
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
	"strings"
	"slices"
)

func main() {
	start := time.Now()
	pt1 := time.Now()

	file, err := os.Open("example.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	traceMap := [][]string{{}}
	// line,column - not x, y
	lineIndex := 0
	for scanner.Scan() {
		line := scanner.Text()
		columns := strings.Split(line, "")
		traceMap[lineIndex] = columns
		traceMap = append(traceMap, []string{})
		lineIndex++
	}
	// remove last empty line
	traceMap = traceMap[:len(traceMap)-1]
	
	
	p1 := part1(traceMap)
	fmt.Println("Part 1:", p1)

	
	fmt.Println("Pt1 Time:", pt1.Sub(start))
	p2, err := part2(traceMap)
	if err != nil {
		fmt.Println("Error in part 2:", err)
		return
	}
	pt2 := time.Now()
	fmt.Println("Part 2:", p2)
	fmt.Println("Pt2 Time:", pt2.Sub(pt1))
}

func part1(traceMap [][]string) int {
	// We can deduce shapes to fit in corners.
	// We are looking for indexes with something blocking two sides, and have two
	// open sides
	gridHeight := len(traceMap)
	gridWidth := len(traceMap[0])

	// iterate through the map until there are no changes
	emtpyCountMax := 3
	currentCount := 0
	for currentCount != emtpyCountMax {
		for l := 0; l < gridHeight; l++ {
			for c := 0; c < gridWidth; c++ {

				isCorner, shape := isCorner(traceMap, l, c)
				if isCorner {
					traceMap[l][c] = shape
					currentCount = 0
				}
				
				canPlace, shape := canPlaceTrace(traceMap, l, c)
				if canPlace {
					traceMap[l][c] = shape
					currentCount = 0
				} 
			}
		}
		currentCount++
	}
	// fmt.Println("Final Map:")
	// printMap(traceMap)
	return calcPrintTime(traceMap)
}
func hasOpeningTowardsLocation(trace string, direction [2]int) bool {
	openings := map[string][][2]int {
		"|": {{-1, 0}, {1, 0}},
		"-": {{0, -1}, {0, 1}},
		"F": {{1, 0}, {0, 1}},
		"7": {{0, -1}, {1, 0}},
		"L": {{-1, 0}, {0, 1}},
		"J": {{-1, 0}, {0, -1}},
	}
	currOpenings, ok := openings[trace]
	if !ok {
		return false
	}
	for _, opening := range currOpenings {
		if opening[0] == direction[0] && opening[1] == direction[1] {
			return true
		}
	}
	return false
}

type Cell struct {
	line int
	column int
	right int
	bottom int
}

const unknown = 0
const absent = -1
const present = 1

func checkRightObstruction(cell Cell, traceMap [][]string) int {
	obstructsRight := []string{"#", "F", "L", "|"}
	if cell.right == unknown {
		if cell.column == len(traceMap[0])-1 {
			cell.right = absent
		} else {
			if slices.Contains(obstructsRight, traceMap[cell.line][cell.column+1]) {
				cell.right = absent
			}
		}
	}
	return cell.right
}

func checkBottomObstruction(cell Cell, traceMap [][]string) int {
	obstructsDown := []string{"#", "F", "-", "7"}
	if cell.bottom == unknown {
		if cell.line == len(traceMap)-1 {
			cell.bottom = absent
		} else {
			if slices.Contains(obstructsDown, traceMap[cell.line+1][cell.column]) {
				cell.bottom = absent
			}
		}
	}
	return cell.bottom
}

func directionState(cell Cell, direction [2]int, traceMap [][]string) int {
	currentTrace := traceMap[cell.line][cell.column]
	if currentTrace == "." {
		return unknown
	} else if currentTrace == "#" {
		return absent
	}
	// check if the current trace has an opening towards the direction
	if hasOpeningTowardsLocation(currentTrace, direction) {
		return present
	} else {
		return absent
	}
}

func checkEndpointStates(stateOne int, stateTwo int) (int, error) {
	if stateOne == present {
		if stateTwo == present {
			return present, nil
		} else if stateTwo == absent {
			return present, fmt.Errorf("Invalid state: one endpoint is present, the other is absent")
		} else if stateTwo == unknown {
			return present, nil
		}

	} else if stateOne == absent {
		if stateTwo == present {
			return present, fmt.Errorf("Invalid state: one endpoint is present, the other is absent")
		} else if stateTwo == absent {
			return absent, nil
		} else if stateTwo == unknown {
			return absent, nil
		}
		
	} else if stateOne == unknown {
		if stateTwo == present {
			return present, nil
		} else if stateTwo == absent {
			return absent, nil
		} else if stateTwo == unknown {
			return unknown, nil
		}
	}
	return 0, fmt.Errorf("Invalid state for stateOne: %d, stateTwo: %d", stateOne, stateTwo)
}


// leftState, rightState, topState, bottomState, nil
func checkCellDirections(cell *Cell, cellMap [][]Cell) (int, int, int, int, error) {

	rightState := cell.right
	bottomState := cell.bottom
	var leftState, topState int

	if cell.column > 0 {
		leftCell := cellMap[cell.line][cell.column-1]
		leftState = leftCell.right
	} else {
		leftState = absent
	}
	if cell.line > 0 {
		topCell := cellMap[cell.line-1][cell.column]
		topState = topCell.bottom
	} else {
		topState = absent
	}
	return leftState, rightState, topState, bottomState, nil
}

func createCellMap(traceMap [][]string) ([][]Cell, error) {
	cellMap := make([][]Cell, len(traceMap))
	for l, line := range traceMap {
		cellMap[l] = make([]Cell, len(line))
		for c, _:= range line {
			cell := Cell{
				line: l,
				column: c,
			}
			if c == len(line)-1 || checkRightObstruction(cell, traceMap) == absent {
				cell.right = absent
			} 
			if l == len(traceMap)-1 || checkBottomObstruction(cell, traceMap) == absent {
				cell.bottom = absent
			}
			if traceMap[l][c] == "#" {
				cell.right = absent
				cell.bottom = absent
			}
			if c == 0 {
				// check left
				ds:= directionState(cell, [2]int{0, -1}, traceMap)
				if ds == present {
					return nil, fmt.Errorf("Inconsistent state: cell (%d,%d) has an opening to the left, but there is no left neighbor", l, c)
				}
			} 
			if c == len(line)-1 {
				// check right
				ds:= directionState(cell, [2]int{0, 1}, traceMap)
				if ds == present {
					return nil, fmt.Errorf("Inconsistent state: cell (%d,%d) has an opening to the right, but there is no right neighbor", l, c)
				}
			}
			if l == 0 {
				// check above
				ds:= directionState(cell, [2]int{-1, 0}, traceMap)
				if ds == present {
					return nil, fmt.Errorf("Inconsistent state: cell (%d,%d) has an opening above, but there is no above neighbor", l, c)
				}
			} 
			if l == len(traceMap)-1 {
				// check below
				ds:= directionState(cell, [2]int{1, 0}, traceMap)
				if ds == present {
					return nil, fmt.Errorf("Inconsistent state: cell (%d,%d) has an opening below, but there is no below neighbor", l, c)
				}
			}
			cellMap[l][c] = cell
		}
	}
	// second pass to check cells and their right and bottom neighbors for consistency
	for l, line := range traceMap {
		for c, _ := range line {
			cell := cellMap[l][c]
			if c < len(line)-1 {
				rightCell := cellMap[l][c+1]
				state, err := checkEndpointStates(directionState(cell, [2]int{0, 1}, traceMap), directionState(rightCell, [2]int{0, -1}, traceMap))
				if err != nil {
					return nil, fmt.Errorf("Inconsistent state between cell (%d,%d) and right neighbor (%d,%d): %v", l, c, l, c+1, err)
				}
				if state == absent {
					cell.right = absent
					cellMap[l][c] = cell
				} else if state == present {
					cell.right = present
					cellMap[l][c] = cell
				}
			}
			if l < len(traceMap)-1 {
				bottomCell := cellMap[l+1][c]
				state, err := checkEndpointStates(directionState(cell, [2]int{1, 0}, traceMap), directionState(bottomCell, [2]int{-1, 0}, traceMap))
				if err != nil {
					return nil, fmt.Errorf("Inconsistent state between cell (%d,%d) and bottom neighbor (%d,%d): %v", l, c, l+1, c, err)
				}
				if state == absent {
					cell.bottom = absent
					cellMap[l][c] = cell
				} else if state == present {
					cell.bottom = present
					cellMap[l][c] = cell
				}
			}
		}
	}
	return cellMap, nil
}

type recordedEdge struct {
	column int
	line int
	direction [2]int
	state int
}
func setState(cell *Cell, direction [2]int, state int, cellMap [][]Cell, edges *[]recordedEdge) error {
	if state != present && state != absent {
		return fmt.Errorf("Invalid state: %d", state) 
	}
	if direction == [2]int{0, 1} {
		if (cell.right == absent && state != absent) || (cell.right == present && state != present) {
			return fmt.Errorf("Cannot set right state as its already set")
		}
		if cell.right == unknown {
			edge := recordedEdge{
				column: cell.column,
				line: cell.line,
				direction: direction,
				state: unknown,
			}
			*edges = append(*edges, edge)
		}
		rightCell := &cellMap[cell.line][cell.column]
		rightCell.right = state

		
	} else if direction == [2]int{1, 0} {
		if (cell.bottom == absent && state != absent ) || (cell.bottom == present && state != present) {
			return fmt.Errorf("Cannot set bottom state as its already set")
		}
		bottomCell:= &cellMap[cell.line][cell.column]
		if cell.bottom == unknown {
			edge := recordedEdge{
				column: cell.column,
				line: cell.line,
				direction: direction,
				state: unknown,
			}
			*edges = append(*edges, edge)
		}
		bottomCell.bottom = state
		
	} else if direction == [2]int{0, -1} {
		if cell.column == 0 {
			return fmt.Errorf("Cannot set left state for cell at column 0")
		}
		leftCell := &cellMap[cell.line][cell.column-1]
		if (leftCell.right == absent && state != absent) || (leftCell.right == present && state != present) {
			return fmt.Errorf("Cannot set left state as its already set")
		}
		if leftCell.right == unknown {
			edge := recordedEdge{
				column: leftCell.column,
				line: leftCell.line,
				direction: [2]int{0, 1},
				state: unknown,
			}
			*edges = append(*edges, edge)
		}
		leftCell.right = state

	} else if direction == [2]int{-1, 0} {
		if cell.line == 0 {
			return fmt.Errorf("Cannot set top state for cell at line 0")
		}
		topCell := &cellMap[cell.line-1][cell.column]
		if (topCell.bottom == absent && state != absent) || (topCell.bottom == present && state != present) {
			return fmt.Errorf("Cannot set top state asits already set")
		}
		if topCell.bottom == unknown {
			edge := recordedEdge{
				column: topCell.column,
				line: topCell.line,
				direction: [2]int{1, 0},
				state: unknown,
			}
			*edges = append(*edges, edge)
		}
		topCell.bottom = state

	} else {
		return fmt.Errorf("Invalid direction: %v", direction)
	}
	return nil
}

func propagateStates(cellMap [][]Cell, traceMap [][]string, edges *[]recordedEdge, queue [][2]int) (bool, error) {
	if queue == nil {
		for l, line := range traceMap {
			for c, trace:= range line {
				if trace != "#" {
					pos := [2]int{l, c}
					queue = append(queue, pos)
				}
			}
		}
	}
	for len(queue) > 0 {
		pos := queue[0]
		queue = queue[1:]
		cell := &cellMap[pos[0]][pos[1]]
		changed, valid, err := forceStates(cell, cellMap, edges)
		if err != nil {
			return false, err
		}
		if !valid {
			return false, nil
		}
		if changed {
			if cell.column > 0 {
				// ensure neighbor is not "#"
				if traceMap[cell.line][cell.column-1] != "#" {
					queue = append(queue, [2]int{cell.line, cell.column-1})
				}
			}
			if cell.column < len(traceMap[0])-1 {
				if traceMap[cell.line][cell.column+1] != "#" {
					queue = append(queue, [2]int{cell.line, cell.column+1})
				}
			}
			if cell.line > 0 {
				if traceMap[cell.line-1][cell.column] != "#" {
					queue = append(queue, [2]int{cell.line-1, cell.column})
				}
			}
			if cell.line < len(traceMap)-1 {
				if traceMap[cell.line+1][cell.column] != "#" {
					queue = append(queue, [2]int{cell.line+1, cell.column})
				}
			}
		}
	}
	return true, nil
}

func forceStates(cell *Cell, cellMap [][]Cell, edges *[]recordedEdge) (bool, bool, error) {
	presentCount, absentCount, err := countStates(cell, cellMap)
	changed := false
	if err != nil {
		return changed, false, err
	}
	if presentCount >= 3 || absentCount >= 3 {
		return changed, false, nil
	}
	if presentCount == 2 {
		// we can force the other two to be absent
		leftState, rightState, topState, bottomState, err := checkCellDirections(cell, cellMap)
		if err != nil {
			return changed, false, err
		}
		if leftState == unknown {
			err := setState(cell, [2]int{0, -1}, absent, cellMap, edges)
			if err != nil {
				return changed, false, err
			}
			changed = true
		}
		if rightState == unknown {
			err := setState(cell, [2]int{0, 1}, absent, cellMap, edges)
			if err != nil {
				return changed, false, err
			}
			changed = true
		}
		if topState == unknown {
			err := setState(cell, [2]int{-1, 0}, absent, cellMap, edges)
			if err != nil {
				return changed, false, err
			}
			changed = true
		}
		if bottomState == unknown {
			err := setState(cell, [2]int{1, 0}, absent, cellMap, edges)
			if err != nil {
				return changed, false, err
			}
			changed = true
		}
	} else if absentCount == 2 {
		// we can force the other two to be present
		leftState, rightState, topState, bottomState, err := checkCellDirections(cell, cellMap)
		if err != nil {
			return changed, false, err
		}
		if leftState == unknown {
			err := setState(cell, [2]int{0, -1}, present, cellMap, edges)
			if err != nil {
				return changed, false, err
			}
			changed = true
		}
		if rightState == unknown {
			err := setState(cell, [2]int{0, 1}, present, cellMap, edges)
			if err != nil {
				return changed, false, err
			}
			changed = true
		}
		if topState == unknown {
			err := setState(cell, [2]int{-1, 0}, present, cellMap, edges)
			if err != nil {
				return changed, false, err
			}
			changed = true
		}
		if bottomState == unknown {
			err := setState(cell, [2]int{1, 0}, present, cellMap, edges)
			if err != nil {
				return changed, false, err
			}
			changed = true
		}
	}
	return changed, true, nil
}	
// returns presentCount, absentCount
func countStates(cell *Cell, cellMap [][]Cell) (int, int, error){
	presentCount := 0
	absentCount := 0
	leftState, rightState, topState, bottomState, err := checkCellDirections(cell, cellMap)
	if err != nil {
		return -1, -1, err
	}
	states := []int{leftState, rightState, topState, bottomState}
	for _, state := range states {
		if state == present {
			presentCount++
		} else if state == absent {
			absentCount++
		}
	}
	return presentCount, absentCount, nil
}
func undo(edges *[]recordedEdge, cellMap [][]Cell, checkpoint int) {
	for i := len(*edges)-1; i >= checkpoint; i-- {
		edge := (*edges)[i]
		cell := &cellMap[edge.line][edge.column]
		if edge.direction == [2]int{0, 1} {
			cell.right = unknown
		} else if edge.direction == [2]int{1, 0} {
			cell.bottom = unknown
		} 	
	}
	*edges = (*edges)[:checkpoint]
}
// we need to replace each "." with a trace to create one continuous path
// built walking through steps with AI, but the speed of the solution is too slow, so we need to optimize it
func part2(traceMap [][]string) (int, error) {
	cellMap, err := createCellMap(traceMap)
	if err != nil {
		return -1, err
	}
	traceCount := 0
	for l, line := range traceMap {
		for c, _ := range line {
			if traceMap[l][c] != "#" {
				traceCount++
			}
		}
	}

	egdes := []recordedEdge{}
	vaild, pErr := propagateStates(cellMap, traceMap, &egdes, nil)
	if pErr != nil {
		return -1, pErr
	}
	if !vaild {
		return -1, fmt.Errorf("Invalid state after initial propagation")
	}
	walkCounter := 0
	canWalk, wErr := walk(cellMap, traceMap, &egdes, &walkCounter, traceCount)
	if wErr != nil {
		return -1, wErr
	}
	if !canWalk {
		return -1, fmt.Errorf("Could not find a valid path")
	}
	fillTraceErr := fillTraceMap(cellMap, traceMap)
	if fillTraceErr != nil {
		return -1, fillTraceErr
	} else {
		return calcPrintTime(traceMap), nil
	}

}

func fillTraceMap(cellMap [][]Cell, traceMap [][]string) error {
	shapeMap := map[[4]int]string{
		// left, right, top, bottom
		{present, present, absent, absent}: "-",
		{absent, absent, present, present}: "|",
		{present, absent, present, absent}: "J",
		{absent, present, present, absent}: "L",
		{absent, present, absent, present}: "F",
		{present, absent, absent, present}: "7",
	}
	for l, line := range cellMap {
		for c, cell := range line {
			if traceMap[l][c] != "#" {
				leftState, rightState, topState, bottomState, err := checkCellDirections(&cell, cellMap)
				if err != nil {
					return err
				}
				if shape, ok := shapeMap[[4]int{leftState, rightState, topState, bottomState}]; ok {	
					traceMap[l][c] = shape
				} else {
					return fmt.Errorf("Invalid state for cell (%d,%d): left=%d, right=%d, top=%d, bottom=%d", l, c, leftState, rightState, topState, bottomState)
				}
			}
		}
	}
	return nil
}

func findEdge(cellMap [][]Cell) (bool, [2]int, [2]int) {
	for l, line := range cellMap {
		for c, cell := range line {
			if cell.right == unknown {
				return true, [2]int{l, c}, [2]int{0, 1}
			} else if cell.bottom == unknown {
				return true, [2]int{l, c}, [2]int{1, 0}
			}
		}
	}
	return false, [2]int{-1, -1}, [2]int{-1, -1}
	
}
	
func mapIsComplete(cellMap [][]Cell, traceMap [][]string, traceCount int) bool {
	startLine, startColumn := -1, -1
	for l, line := range cellMap {
		for c, _ := range line {
			if traceMap[l][c] != "#" && startLine == -1 && startColumn == -1 {
				startLine = l
				startColumn = c
				break
					
			}
		}
	}
	if startLine == -1 || startColumn == -1 {
		return false
	}
	startPos := [2]int{startLine, startColumn}
	visited := make(map[[2]int]bool)
	currentPos := [2]int{startLine, startColumn}
	previousPos := [2]int{-1, -1}
	nextPos := [2]int{-1, -1}
	
	for {
		if visited[currentPos] { 
			if len(visited) == traceCount && currentPos == startPos {
				return true
			} else {
				return false
			}
		}
		visited[currentPos] = true
		currentCell := &cellMap[currentPos[0]][currentPos[1]]
		leftEdge, rightEdge, topEdge, bottomEdge, err := checkCellDirections(currentCell, cellMap)
		if err != nil {
			return false
		}
		presentCount, absentCount, countErr:= countStates(currentCell, cellMap)
		if countErr != nil {
			return false
		}
		if presentCount != 2 || absentCount != 2 {
			return false
		}
		if leftEdge == present && previousPos != [2]int{currentPos[0], currentPos[1]-1} {
			nextPos = [2]int{currentPos[0], currentPos[1]-1}
		} else if rightEdge == present && previousPos != [2]int{currentPos[0], currentPos[1]+1} {
			nextPos = [2]int{currentPos[0], currentPos[1]+1}
		} else if topEdge == present && previousPos != [2]int{currentPos[0]-1, currentPos[1]} {
			nextPos = [2]int{currentPos[0]-1, currentPos[1]}
		} else if bottomEdge == present && previousPos != [2]int{currentPos[0]+1, currentPos[1]} {
			nextPos = [2]int{currentPos[0]+1, currentPos[1]}
		} else {
			return false
		}
		previousPos = currentPos
		currentPos = nextPos
	}
	
}
	

func walk(cellMap [][]Cell, traceMap [][]string, edges *[]recordedEdge, counter *int, traceCount int) (bool, error) {
	*counter++
	if *counter % 1000 == 0 {
		fmt.Println("Walk counter:", *counter)
	}
	edgeFound, pos, direction := findEdge(cellMap)
	checkPoint := len(*edges)
	if !edgeFound {
		// check if the traceMap is complete
		mapIsComplete := mapIsComplete(cellMap, traceMap, traceCount)
		if mapIsComplete {
			return true, nil
		} else {
			return false, nil
		}
	}
	for _, state := range []int{present, absent} {
		err := setState(&cellMap[pos[0]][pos[1]], direction, state, cellMap, edges)
		if err != nil {
			return false, err
		}
		valid, err := propagateStates(cellMap, traceMap, edges, queue)
		if err != nil {
			undo(edges, cellMap, checkPoint)
			return false, err
		}
		if !valid {
			undo(edges, cellMap, checkPoint)
			continue
		}
		walkSuccess, err := walk(cellMap, traceMap, edges, counter, traceCount)
		if err != nil {
			undo(edges, cellMap, checkPoint)
			return false, err
		}
		if walkSuccess {
			return true, nil
		} else {
			undo(edges, cellMap, checkPoint)
			continue
		}
	}
	return false, nil
}

func calcPrintTime(traceMap [][]string) int {
	printTime := 0

	baseprintTime := 0
	for l := 0; l < len(traceMap); l++ {
		for c := 0; c < len(traceMap[0]); c++ {
			if traceMap[l][c] == "|" {
				baseprintTime = 2
			} else if traceMap[l][c] == "-" {
				baseprintTime = 3
			} else if traceMap[l][c] == "F" {
				baseprintTime = 5
			} else if traceMap[l][c] == "7" {
				baseprintTime = 7
			} else if traceMap[l][c] == "L" {
				baseprintTime = 11
			} else if traceMap[l][c] == "J" {
				baseprintTime = 13
			} else {
				continue // skip "."
			}
			distToLeft := 1000 * c
			distToTop := l+1
			printTime += baseprintTime * ( distToLeft + distToTop )
		}
	}
	return printTime
}

func printMap(traceMap [][]string) {
	for l := 0; l < len(traceMap); l++ {
		fmt.Println(traceMap[l])
	}
}
// checks if the current position is a corner and returns the shape that fits in that corner
func isCorner(traceMap [][]string, l int, c int) (bool, string) {
	if traceMap[l][c] != "." {
		return false, ""
	}
	// check if the current position is a corner
	// a corner is defined as having two adjacent sides blocked and two adjacent sides open
	blockedAbove := false
	blockedBelow := false
	blockedLeft := false
	blockedRight := false
	blocksUp:= []string{"#", "-", "J", "L"}
	blocksDown:= []string{"#", "-", "F", "7"}
	blocksLeft:= []string{"#", "|", "J", "7"}
	blocksRight:= []string{"#", "|", "F" , "L"}

	// Check top
	if l == 0  || ( l > 0 && slices.Contains(blocksUp, traceMap[l-1][c])) {
		blockedAbove = true
	}
	// Check bottom
	if l == len(traceMap)-1 || (l < len(traceMap)-1 && slices.Contains(blocksDown, traceMap[l+1][c])) {
		blockedBelow = true
	}
	// Check left
	if c == 0 || (c > 0 && slices.Contains(blocksLeft, traceMap[l][c-1])) {
		blockedLeft = true
	}
	// Check right
	if c == len(traceMap[0])-1 || (c < len(traceMap[0])-1 && slices.Contains(blocksRight, traceMap[l][c+1])) {
		blockedRight = true
	}
	
	if blockedAbove && blockedLeft && !blockedBelow && !blockedRight {
		return true, "F"
	} else if blockedAbove && blockedRight && !blockedBelow && !blockedLeft {
		return true, "7"
	} else if blockedBelow && blockedLeft && !blockedAbove && !blockedRight {
		return true, "L"
	} else if blockedBelow && blockedRight && !blockedAbove && !blockedLeft {
		return true, "J"
	} else {
		return false, ""
	}
}

func canPlaceTrace(traceMap [][]string, l int, c int) (bool, string) {
	// if current position is not a broker trace, we cant
	if traceMap[l][c] != "." {
		return false, ""
	}
	// lists of traces that you can connect from current position
	connectFromRight:= []string{"-", "F", "L"} // current position is right of this
	connectFromLeft := []string{"-", "7", "J"} // current position is left of this
	connectFromAbove := []string{"|", "J", "L"} // current position is above this
	connectFromBelow := []string{"|", "F", "7"} // current position is below this
	
	blockedLeft := false
	blockedRight := false
	blockedAbove := false
	blockedBelow := false
	
	if c == 0 || (c > 0 && !slices.Contains(connectFromRight, traceMap[l][c-1]) && traceMap[l][c-1] != ".") {
		blockedLeft = true
	}
	if c == len(traceMap[0])-1 || (c < len(traceMap[0])-1 && !slices.Contains(connectFromLeft, traceMap[l][c+1]) && traceMap[l][c+1] != ".") {
		blockedRight = true
	}
	if l == 0 || (l > 0 && !slices.Contains(connectFromBelow, traceMap[l-1][c]) && traceMap[l-1][c] != ".") {
		blockedAbove = true
	}
	if l == len(traceMap)-1 || (l < len(traceMap)-1 && !slices.Contains(connectFromAbove, traceMap[l+1][c]) && traceMap[l+1][c] != ".") {
		blockedBelow = true
	}
	
	// check left and right first
	if c > 0 && c < len(traceMap[0])-1 {
		if slices.Contains(connectFromRight, traceMap[l][c-1]) && slices.Contains(connectFromLeft, traceMap[l][c+1]) {
			// we can connect to the left and right.
			return true, "-"
		}
		if blockedAbove && blockedBelow && !blockedLeft && !blockedRight {
			// we can connect to the left and right, but not up or down.
			return true, "-"
		}
	}
	// check left and up
	if c > 0 && l > 0 {
		if slices.Contains(connectFromRight, traceMap[l][c-1]) && slices.Contains(connectFromBelow, traceMap[l-1][c]) {
			// we can connect to the left and top.
			return true, "J"
		}
	}
	// check left and down
	if c > 0 && l < len(traceMap)-1 {
		if slices.Contains(connectFromRight, traceMap[l][c-1]) && slices.Contains(connectFromAbove, traceMap[l+1][c]) {
			// we can connect to the left and bottom.
			return true, "7"
		}
	}
	// check up and down
	if l > 0 && l < len(traceMap)-1 {
		if slices.Contains(connectFromBelow, traceMap[l-1][c]) && slices.Contains(connectFromAbove, traceMap[l+1][c]) {
			// we can connect to the top and bottom.
			return true, "|"
		}
		if blockedLeft && blockedRight && !blockedBelow && !blockedAbove {
			// we can connect to the top and bottom, but not left or right.
			return true, "|"
		}
	}
	// check up and right
	if l > 0 && c < len(traceMap[0])-1 {
		if slices.Contains(connectFromBelow, traceMap[l-1][c]) && slices.Contains(connectFromLeft, traceMap[l][c+1]) {
			// we can connect to the top and right.
			return true, "L"
		}
	}
	// check down and right
	if l < len(traceMap)-1 && c < len(traceMap[0])-1 {
		if slices.Contains(connectFromAbove, traceMap[l+1][c]) && slices.Contains(connectFromLeft, traceMap[l][c+1]) {
			// we can connect to the bottom and right.
			return true, "F"
		}
	}

	return false, ""
}

