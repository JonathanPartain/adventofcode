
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
	pt1 := time.Now()

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	seed := ""
	pwStartPos := 0
	pwLength := 0
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "Seed:") {
			seed = strings.Split(line, ": ")[1]
		}
		if strings.HasPrefix(line, "Password start:") {
			strStart := strings.Split(line, ": ")[1]
			pwStartPos, _ = strconv.Atoi(strStart)
		}
		if strings.HasPrefix(line, "Password length:") {
			strLength := strings.Split(line, ": ")[1]
			pwLength, _ = strconv.Atoi(strLength)
		}
	}
	
	password := part1(seed, pwStartPos, pwLength)
	fmt.Println("Part 1:", password)
	fmt.Println("Pt1 Time:", pt1.Sub(start))

	pt2 := time.Now()
	pwStartPos += 100000000000000
	password2 := part2(seed, pwStartPos, pwLength)
	fmt.Println("Part 2:", password2)
	fmt.Println("Pt2 Time:", pt2.Sub(pt1))
}

func part1(seed string, pwStartPos int, pwLength int) string {
	// Generate the password based on the seed, start position, and length
	password := seed
	step := 1
	for {
		if len(password) >= pwStartPos + pwLength {
			break
		}
		subStrLen := step
		index := step - 1
		toAppend := password[index:index+subStrLen]
		toAppend = reverse(toAppend)
		password += toAppend
		step++
	}
	
	return password[pwStartPos-1:pwStartPos+pwLength-1]
}
// helper function to find the number of steps needed to reach a given position
func stepsToReachPosition(seed string, position int) int {
	lower := 0
	k := 1
	// quick upper bound for k
	for {
		if len(seed) + k * (k + 1)/2 < position {
			k *= 2
		} else {
			break
		}
	}
	for {
		if lower != k {
			mid := (lower + k) / 2
			reachableLen := len(seed) + mid * (mid + 1) / 2
			// cant reach position with mid steps, need more steps
			if reachableLen < position{
				lower = mid + 1
			} else {
				// can reach at least position, lower upper bound
				k = mid
			}
		} else {
			// equal
			break
		}
	}
	return k
}

// Helped by AI to walk through the logic and how to work backwards to find
// the correct character.
// Other solutions i've seen are triangle number which I know nothing about.
func part2(seed string, pwStartPos int, pwLength int) string {
	// steps needed to find position of the password
	maxLen := pwStartPos + pwLength -1
	k := stepsToReachPosition(seed, maxLen)
	password := ""
	// for each position in the password, find the character
	for i := pwStartPos; i <= maxLen; i++ {
		// position
		p := i
		for {
			// p can be found in the seed
			if p <= len(seed) {
				password += string(seed[p-1])
				break
			} 
			// find step containing position p
			k = stepsToReachPosition(seed, p)
			// L is the length of the string before step k
			// 1 + 2 + … + (k − 1) = (k − 1)k / 2
			// therefore, L = n + (k − 1)k / 2.
			L := len(seed) + (k -1) * k / 2
			// this tells us where p is in the appended block
			j := p - L - 1
			// its here
			p = 2 * k - 1 - j
				
		}
	}
	return password
}

func reverse(s string) string {
	newStr := ""
	for _, s := range s {
		newStr = string(s) + newStr
	}
		
	return newStr
}
