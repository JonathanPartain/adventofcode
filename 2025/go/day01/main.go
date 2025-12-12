
package main
import "fmt"
import "os"
import "log"
import "bufio"
import "strconv"

func main() {
    part1()
    part2()
}

func mod(a, b int) int {
    return (a % b + b) % b
}

func part1() {
    var dial_pos int = 50
    var zero_counter = 0
    file, err := os.Open("input.txt")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)

    for scanner.Scan() {
        // get first char
        var line string = scanner.Text()
        first_char := line[0]
        intval := line[1:]
        moveval, err := strconv.Atoi(intval)
        if err != nil {
            panic(err)
        }
        // plus
        if string(first_char) == "R" {
            dial_pos = mod(dial_pos + moveval, 100)
        // minus
        } else if string(first_char) == "L" {
            if dial_pos - moveval < 0 {
                zero_counter += 1
            }
            dial_pos = mod(dial_pos - moveval, 100)
        }
        if dial_pos == 0 {
            zero_counter += 1
        }
    }
    fmt.Printf("Number of 0s: %v\n", zero_counter)
}

func part2() {
    //var dial = make([]int, 100)
    //fmt.Println(len(dial))
    var dial_pos int = 50
    var zero_counter = 0
    // dial_pos +/- line % len(dial)
    file, err := os.Open("input.txt")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)

    for scanner.Scan() {
        // get first char
        var line string = scanner.Text()
        first_char := line[0]
        intval := line[1:]
        moveval, err := strconv.Atoi(intval)
        if err != nil {
            panic(err)
        }
        // number of spins
        rottimes := moveval / 100
        zero_counter += rottimes
        moveval = moveval % 100
        // plus
        if string(first_char) == "R" {
            if dial_pos + moveval > 100 {
                if dial_pos == 0 {
                    zero_counter -= 1
                }
                zero_counter += 1
            }
            dial_pos = mod(dial_pos + moveval, 100)
            //fmt.Println(dial_pos)
        // minus
        } else if string(first_char) == "L" {
            if dial_pos - moveval < 0 {
                if dial_pos == 0 {
                    zero_counter -= 1
                }
                zero_counter += 1
            }
            dial_pos = mod(dial_pos - moveval, 100)
            //fmt.Println(dial_pos)
        }
        if dial_pos == 0 {
            zero_counter += 1
        }
    }
    fmt.Printf("Crosses and 0s: %v\n", zero_counter)
}
