package main
import "fmt"
import "os"
import "log"
import "time"
import "bufio"
import "strings"
import "math"

func main() {
    start := time.Now()
    file, err := os.Open("input.txt")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    scanner:= bufio.NewScanner(file)

	total := 0
	longString := ""
    for scanner.Scan() {
		line := scanner.Text()
		longString += line
		characters := strings.Split(line, "")
		listOfSubstrs := createListOfSubstrs(characters)
		shortest := findShortestSubstrLen(listOfSubstrs)
		total += shortest
    }

	fmt.Println("Part 1:", total)
	pt1 := time.Now()
	fmt.Println("Time:", pt1.Sub(start))
	part2(longString)
	pt2 := time.Now()
	fmt.Println("Time:", pt2.Sub(pt1))
}

func part2(longString string) {
	total := 0
	characters := strings.Split(longString, "")
	listOfSubstrs := createListOfSubstrs(characters)
	shortest := findShortestSubstrLen(listOfSubstrs)
	total += shortest
	fmt.Println("Part 2:", total)
}

func createListOfSubstrs(chars []string) [][]string {

	smallest := len(chars)
	substrListOfLists := [][]string{}

	for i:= smallest; i > 0; i-- {
		// need x number of substrings of length i
		// if the string cannot be evenly divided, the remainder will be added to the end
		substrList := []string{}
		for j := 0; j < len(chars); j += i {
			end := j + i
			if end > len(chars) {
				end = len(chars)
			}
			substr := strings.Join(chars[j:end], "")
			substrList = append(substrList, substr)
		}
		substrListOfLists = append(substrListOfLists, substrList)
	
	}
	return substrListOfLists
}
func findShortestSubstrLen(substrListOfLists [][]string) int {
	// check if the last substring can fit into the first substring
	shortest := math.MaxInt
	for _, substrList := range substrListOfLists {

		length := len(substrList[0]) // first substring length is what we are comparing against, so it should be the length

		matches := true // default true
		charMap := make(map[int]string)

		for index := range length {
			for _, item := range substrList {
				if !matches {
					break
				}
				if index >= len(item) {
					break
				}
				currChar := string(item[index])
				// check if the character is already in the map
				if val, ok := charMap[index]; ok {
					if val != currChar {
						// val stored is wildcard, set to "real" char
						if val == "?" && currChar != "?" {
							charMap[index] = currChar
							continue
						}
						// current char is wildcard and stored char is not
						if val != "?" && currChar == "?" {
							continue
						}
						// value stored does not match, so this substr cannot
						// be repeated for the length of the pattern
						matches = false
					}
				} else {
					// nothing on index, store current char
					charMap[index] = currChar
				}
			}
			index++
		}
		if matches {
			if length < shortest {
				shortest = length
			}
		}
	}
	return shortest
}


