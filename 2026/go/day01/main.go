package main
import "fmt"
import "os"
import "log"
import "bufio"
import "sort"
import "strconv"
import "time"

type entry struct 
{
    str_id string
    count int
}

func main() {
    part1_part2()
}

func part1_part2() {
    start := time.Now()
    file, err := os.Open("input.txt")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)

    var id_map = make(map[string]int)

    // create a map to store the counts of each string
    for scanner.Scan() {
        var str_id string = scanner.Text()
        id_map[str_id] += 1
    }
    var entries []entry
    for id, count := range id_map {
        entries = append(entries, entry{id, count})
    }
    sort.Slice(entries, func(i, j int) bool {
        if entries[i].count == entries[j].count {
            return entries[i].str_id < entries[j].str_id
        }
        return entries[i].count < entries[j].count
    })

    n := min(3, len(entries))
    var bot_n, top_n []string

    for _, e := range entries[:n] {
        bot_n = append(bot_n, e.str_id)
    }

    for _, e := range entries[len(entries)-n:] {
        top_n = append(top_n, e.str_id)
    }

    part1_total := 1
    for _, e := range top_n {
        i, err := strconv.Atoi(e)
        if err != nil {
            // ... handle error
            panic(err)
        }
        part1_total *= i
    }
    fmt.Printf("part 1: %v\n", part1_total)
    p1 := time.Now()
    fmt.Println("Part 1 Time:", p1.Sub(start))

    part2_total := 1
    for _, e := range bot_n{
        i, err := strconv.Atoi(e)
        if err != nil {
            // ... handle error
            panic(err)
        }
        part2_total *= i
    }
    
    fmt.Printf("part 2: %v\n", part2_total)
    p2 := time.Now()
    fmt.Println("Part 2 Time:", p2.Sub(p1))
}

