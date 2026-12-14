
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
	"strconv"
	"strings"
)

func main() {
	start := time.Now()

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	instructions := [][]string{}
	for scanner.Scan() {
		line := scanner.Text()
		i := strings.Split(line, " ")
		instructions = append(instructions, i)
	}
	p1Result := part1(instructions)
	fmt.Println("Part 1 Result:", p1Result)
	fmt.Println("Pt1 Time:", time.Since(start))
}

func runInstruction(n1 int, n2 int, op string) int {
	if op == "+" {
		return n1 + n2
	}
	if op == "-" {
		return n1 - n2
	}
	fmt.Println("Unknown operation:", op)
	return -1
}

func part1(instructions [][]string) int {
	acc := 2026	
	for _, instruction := range instructions {
		// Process each instruction
		// skip first two elements, we know them
		instruction = instruction[2:]
		i0 := 0
		i1 := 0
		op := ""
		if instruction[0] == "acc" {
			i0 = acc
		} else {
			tmpi0, err := strconv.Atoi(instruction[0])
			if err != nil {
				log.Fatal(err)
			}
			i0 = tmpi0
		}
		if instruction[2] == "acc" {
			i1 = acc
		} else {
			tmpi1, err := strconv.Atoi(instruction[2])
			if err != nil {
				log.Fatal(err)
			}
			i1 = tmpi1
		}
		op = instruction[1]
			
		if len(instruction) > 3 {
			cmp := instruction[5]
			cmpTo := instruction[6]
			cmpInt := 0
			if cmpTo == "acc" {
				cmpInt = acc
			} else {
				tmpCmpTo, err := strconv.Atoi(cmpTo)
				if err != nil {
					log.Fatal(err)
				}
				cmpInt = tmpCmpTo
			}
			if cmp == ">" {
				if acc > cmpInt{
					acc = runInstruction(i0, i1, op)
				} else {
					continue
				}
				
			} else if cmp == "<" {
				// do something else
				if acc < cmpInt {
					// do something
					acc = runInstruction(i0, i1, op)
				} else {
					continue
				}
			}
		} else {
			acc = runInstruction(i0, i1, op)
		}
	}
	return acc
}
