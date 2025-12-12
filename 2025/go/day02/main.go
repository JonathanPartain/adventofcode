package main
import (
    "fmt"
    "bufio"
    "os"
    "strings"
    "strconv"
    "slices"
)

func main() {
    part1()
    part2()
}

func part1() {
    file, err := os.Open("input.txt")
    if err != nil {
        panic("no file")
    }
    defer file.Close()
    reader := bufio.NewReader(file)
    var line string
    for {
        l, err := reader.ReadString('\n')
        if err != nil {
            if err.Error() == "EOF" {
                break
            }
            panic("error reading file")
        }
        line = strings.TrimSpace(l)
    }
    ranges := strings.Split(line, ",")
    
    total_val := 0
    for _, v := range ranges {
        pos := strings.Split(v, "-")
        start_str := pos[0]
        end_str := pos[1]

        start_int, err := strconv.Atoi(start_str)
        if err != nil {
            panic(err)
        }
        end_int, err := strconv.Atoi(end_str)
        if err != nil {
            panic(err)
        }

        // count from start to (including) end
        for i := start_int; i <= end_int; i++ {
            i_str := strconv.Itoa(i)
            // split string in two if possible
            if len(i_str) % 2 == 0 {
                middle := len(i_str)/2
                left_str := i_str[0:middle]
                right_str := i_str[middle:]

                // if strings are equal, it is invalid
                if left_str == right_str {
                    // add value to number
                    total_val += i    
                }
            } else {
                continue
            }
        }
    }
    fmt.Println("Part 1: ", total_val)
    
}

func part2() {
    file, err := os.Open("input.txt")
    if err != nil {
        panic("no file")
    }
    defer file.Close()
    reader := bufio.NewReader(file)
    var line string
    for {
        l, err := reader.ReadString('\n')
        if err != nil {
            if err.Error() == "EOF" {
                break
            }
            panic("error reading file")
        }
        line = strings.TrimSpace(l)
    }
    ranges := strings.Split(line, ",")
    
    total_val := 0
    for _, v := range ranges {
        pos := strings.Split(v, "-")
        start_str := pos[0]
        end_str := pos[1]

        start_int, err := strconv.Atoi(start_str)
        if err != nil {
            panic(err)
        }
        end_int, err := strconv.Atoi(end_str)
        if err != nil {
            panic(err)
        }

        // count from start to (including) end
        for j := start_int; j <= end_int; j++ {
            i_str := strconv.Itoa(j)
            // split string in two if possible
            middle := len(i_str)/2
            strs := strings.Split(i_str, "")
            for i := range middle+1 {
                // chunks cant be size 0
                if i == 0 {
                    continue
                }
                
                prev_chunk := ""
                prev_matched := false
                for c := range slices.Chunk(strs, i) {
                    s := strings.Join(c, "")
                    if prev_chunk == "" {
                        prev_chunk = s
                        continue
                    }
                    if s != prev_chunk {
                        prev_matched = false
                        break
                    }
                    if s == prev_chunk {
                        prev_matched = true
                    }
                }
                if prev_matched {
                    prev_chunk = ""
                    prev_matched = false
                    total_val += j
                    break
                }
            }
        }
    }
    fmt.Println("Part 2: ", total_val)
}
