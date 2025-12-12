package main
import (
    "fmt"
    "bufio"
    "os"
    "strconv"
    "math/big"
)

func main() {
    //part1()
    part2()
}

func part1() {
    file, err := os.Open("input.txt")
    if err != nil {
        panic("Cant read file")
    }
    defer file.Close()
    scanner := bufio.NewScanner(file)

    joltage := 0
    for scanner.Scan() {
        line := scanner.Text()
        
        largest_num := -1
        //ind_one = 0
        //ind_two = 1
        for i := 0; i < len(line)-1; i++ {
            for j := i+1; j < len(line); j++ {
                f := string(line[i])
                s := string(line[j])
                numstr := f+s
                num, err := strconv.Atoi(numstr)
                if err != nil {
                    panic("strconv failed")
                }
                if num > largest_num {
                    largest_num = num
                }
            }
        }
        joltage += largest_num
    }
    fmt.Println("Part 1: ", joltage)
}
func digitsToInt(digits []int) int {
    n := 0
    for _, d := range digits {
        n = n*10 + d
    }
    return n
}

func part2() {
    file, err := os.Open("input.txt")
    if err != nil {
        panic("Cant read file")
    }
    defer file.Close()
    scanner := bufio.NewScanner(file)

    joltage := big.NewInt(0)
    
    for scanner.Scan() {
        line := scanner.Text()
        
        // Thanks AI, monotonic stack problems is what this is, never seen before
        k := 12
        nums := make([]int, len(line))
        for i, ch := range line {
            nums[i] = int(ch - '0')
        }
        stack := make([]int, 0, len(nums))
        toRemove := len(line) - k

        for _, num := range nums {
            for len(stack) > 0 && toRemove > 0 && stack[len(stack)-1] < num {
                stack = stack[:len(stack)-1] // pop
                toRemove--
            }
            stack = append(stack, num)
        }
        val := digitsToInt(stack[:k])
        joltage.Add(joltage, big.NewInt(int64(val)))
    }
    fmt.Println("Part 2: ", joltage)
}

