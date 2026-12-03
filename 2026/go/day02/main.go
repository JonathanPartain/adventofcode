package main
import "fmt"
import "os"
import "log"
import "bufio"
import "time"

type Node struct  {
    data rune
    next *Node
    prev *Node
}

type LinkedList struct {
    head *Node
}

func main() {
    start := time.Now()
    list := LinkedList{head: &Node{data: 'r'}}
    current := list.head

    for _, value := range []rune{'o', 'y', 'g', 'b', 'v'} {
        current.next = &Node{data: value}
        current.next.prev = current
        current = current.next
    }
    current.next = list.head // Close the circle.
    part1(list)
    p1 := time.Now()
    part2(list)
    p2 := time.Now()
    fmt.Println("Part 1 Time:", p1.Sub(start))
    fmt.Println("Part 2 Time:", p2.Sub(p1))

}

func printResult(list LinkedList, instructions string) int {
    steps := 0
    for _, r := range instructions {
        // process each rune (character) in the instructions
        for {
            list.head = list.head.next
            steps++
            if list.head.data == r {
                break
            } 
        }
    }
    return steps
}

func part1(list LinkedList) {
    file, err := os.Open("input.txt")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)

    // create a map to store the counts of each string
    steps := 0
    for scanner.Scan() {
        var instructions string = scanner.Text()
        steps = printResult(list, instructions)

    }
    fmt.Println("Part 1:", steps)
}

func part2(list LinkedList) {
    file, err := os.Open("input.txt")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)

    prio_map := map[rune][]rune {
        'r': {'r', 'v', 'b', 'g', 'y', 'o'},
        'o': {'o', 'r', 'v', 'b', 'g', 'y'},
        'y': {'y', 'o', 'r', 'v', 'b', 'g'},
        'g': {'g', 'y', 'o', 'r', 'v', 'b'},
        'b': {'b', 'g', 'y', 'o', 'r', 'v'},
        'v': {'v', 'b', 'g', 'y', 'o', 'r'},
    }
    // create a map to store the counts of each string
    steps := 0
    for scanner.Scan() {
        var instructions string = scanner.Text()
        // create a map to store the counts of each string
        instruction_counts := make(map[rune]int)
        for _, r := range instructions {
            instruction_counts[r]++ 
        }
        // build new instruction string based on priority
        priorityKey := list.head.data // Initially 'r'
        newInstructions := ""
        for _, color := range prio_map[priorityKey] {
            for i := 0; i < instruction_counts[color]; i++ {
                newInstructions += string(color)
            }
        }
        steps = printResult(list, newInstructions)
    }
    
    fmt.Println("Part 2:", steps)
}
