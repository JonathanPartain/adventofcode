package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	start := time.Now()

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	instructions := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		instructions = strings.Split(line, " ")
	}
	pt1_perms := generatePermutations(instructions, 3)
	pt1_total := part1(pt1_perms)
	pt1 := time.Now()
	fmt.Println("Part 1: ", pt1_total)
	fmt.Println("Time:", pt1.Sub(start))

	pt2_total := part2(instructions)
	pt2 := time.Now()
	fmt.Println("Part 2: ", pt2_total)
	fmt.Println("Time:", pt2.Sub(pt1))
}

func part1(permutations [][]string) int {

	total := 0
	foundValues := make(map[string]bool)
	for _, permutation := range permutations {
		initialValue := "0"
		for _, instruction := range permutation {
			initialValue = parseInstruction(initialValue, instruction)
		}
		foundValues[initialValue] = true
	}
	for k := range foundValues {
		c, err := strconv.Atoi(k)
		if err != nil {
			panic(err)
		}
		total += c
	}
	return total
}

func recurse(visited map[string]bool, initialVal string, instruction string, instructions []string) map[string]bool {
	newVal := parseInstruction(initialVal, instruction)
	if visited[newVal] {
		return visited
	}
	visited[newVal] = true
	for _, i := range instructions {
		visited = recurse(visited, newVal, i, instructions)

	}
	return visited
}

func part2(instructions []string) int {

	foundValues := make(map[string]bool)
	initialVal := "0"
	for _, instruction := range instructions {
		foundValues = recurse(foundValues, initialVal, instruction, instructions)

	}
	result := 0
	for k := range foundValues {
		c, err := strconv.Atoi(k)
		if err != nil {
			panic(err)
		}
		result += c

	}
	return result
	// for each instruction in the list, start.
	// if 0, return
	// else run each instrucion
}

func generatePermutations(instructions []string, length int) [][]string {
	// create outer
	outer := [][]string{{}}
	for _, i := range instructions {
		outer = append(outer, []string{i})
	}

	for range length - 1 {
		list := [][]string{{}}
		for _, item := range outer {
			for _, i := range instructions {
				list = append(list, append(item, i))
			}
		}
		outer = append(outer, list...)
	}
	return outer
}

func parseInstruction(value string, instruction string) string {
	// remove []
	trimmed := strings.Trim(instruction, "[]")

	if strings.Contains(trimmed, "*") {
		instrVal := strings.Trim(trimmed, "*")
		return mult(value, instrVal)
	}
	if strings.Contains(trimmed, "/") {
		instrVal := strings.Trim(trimmed, "/")
		return div(value, instrVal)
	}
	if strings.Contains(trimmed, "->") {
		instrList := strings.Split(trimmed, "->")
		return replace(value, instrList[0], instrList[1])
	}
	if strings.Contains(trimmed, "oct") {
		return oct(value)
	}
	if strings.Contains(trimmed, "bksp") {
		return bksp(value)
	}
	// no match, append
	return app(value, trimmed)
}

func app(value string, instruction string) string {
	if value == "0" {
		return instruction
	}
	newVal := value + instruction
	if len(newVal) > 4 {
		return value
	} else {
		return newVal
	}
}
func mult(value string, instruction string) string {
	intValue, err := strconv.Atoi(value)
	if err != nil {
		panic(err)
	}
	instrInt, err := strconv.Atoi(instruction)
	if err != nil {
		panic(err)
	}
	newValue := intValue * instrInt

	if len(strconv.Itoa(newValue)) > 4 {
		return strconv.Itoa(intValue)
	} else {
		return strconv.Itoa(newValue)
	}
}
func div(value string, instruction string) string {
	intValue, err := strconv.Atoi(value)
	if err != nil {
		panic(err)
	}
	instrInt, err := strconv.Atoi(instruction)
	if err != nil {
		panic(err)
	}
	newValue := intValue / instrInt
	if len(strconv.Itoa(newValue)) > 4 {
		return value
	} else {
		return strconv.Itoa(newValue)
	}
}
func replace(value string, toReplace string, replaceWith string) string {
	new_value := strings.ReplaceAll(value, toReplace, replaceWith)
	if len(new_value) > 4 {
		return value
	} else {
		return new_value
	}
}

func oct(value string) string {
	intValue, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		panic(err)
	}
	oct := strconv.FormatInt(intValue, 8)
	if len(oct) > 4 {
		return value
	} else {
		return oct
	}
}

func bksp(value string) string {
	if len(value) == 1 {
		return "0"
	} else {
		return value[:len(value)-1]
	}
}

// instructions:
// [A] appends A to the displayed value. A=2. 0 -> 2 . 1 -> 12
// [*A] multiplies value by A.
// [/A] divides by A, rounded down. 117 /  7 -> 16. 16 / 7 -> 2.
// [A->B] replaces all instances of A with B. 101 [1->8] -> 808
// [oct] replaces displayed value with its octal representation
// [bkspc] removes the rightmost digit. if one digit, make it 0
