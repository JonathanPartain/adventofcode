package main
import "fmt"
import "os"
import "log"
import "bufio"
import "slices"
import "time"

type corner struct {
    x int
    y int
} 

type box struct {
    topLeft corner
    topRight corner
    bottomLeft corner
    bottomRight corner
    size int
}

func main() {
    start := time.Now()
    file, err := os.Open("input.txt")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)

    corners := []corner{}
    line := 0
    width := 0
    for scanner.Scan() {
        width = len(scanner.Text()) +1
        for index, char := range scanner.Text() {
            if char == '#' {
                corners = append(corners, corner{x: index, y: line})
            }
        }
        line++
    }
    part1_boxes := part1(corners, width)
    p1 := time.Now()
    part2_boxes := part2(corners, width)
    p2 := time.Now()
    fmt.Println("Part 1:", part1_boxes, "Time:", p1.Sub(start))
    fmt.Println("Part 2:", part2_boxes + part1_boxes, "Time:", p2.Sub(start))
}
func part1(corners []corner, width int) int {
    boxes := []box{}
    //fmt.Println("Width:", width)
    //fmt.Println("Corners found:", corners)
    for _, c := range corners {
        // temp box
        tmpBox := box{topLeft: c}
        for index := range width {
            if index == 0 {
                continue
            }
            // check x and y at width index for boxes
            new_x := c.x + index
            new_y := c.y + index
            right_corner:= corner{x: new_x, y: c.y}
            bottom_corner := corner{x: c.x, y: new_y}
            bottom_right_corner := corner{x: new_x, y: new_y}
            
            if slices.Contains(corners, right_corner) && slices.Contains(corners, bottom_corner) && slices.Contains(corners, bottom_right_corner) {
                tmpBox.topRight = right_corner
                tmpBox.bottomLeft = bottom_corner
                tmpBox.bottomRight = bottom_right_corner
                tmpBox.size = index
                boxes = append(boxes, tmpBox)
                // fmt.Println("Found box:", tmpBox)
            }
        }
    }
    return len(boxes)
}

func part2(corners []corner, width int) int {
    // find all squares, including rotated boxes
    boxes := []box{}
    for _, c := range corners {
        // temp box
        tmpBox := box{topLeft: c}
        for index := range width {
            for offset := range width {
                if index == 0 || offset == 0 {
                    continue
                }
                // early exit to save time if the box is too big to fit in the grid
                if c.x + index >= width || c.y + index >= width || c.x - offset < 0 || c.y + offset + index >= width {
                    continue
                }
                topRight := corner{x: c.x + index, y: c.y + offset}
                bottomLeft := corner{x: c.x - offset, y: c.y + index }
                bottomRight := corner{x: c.x + index - offset, y: c.y + offset + index }

                if slices.Contains(corners, topRight) && slices.Contains(corners, bottomLeft) && slices.Contains(corners, bottomRight) {
                    tmpBox.topRight = topRight
                    tmpBox.bottomLeft = bottomLeft
                    tmpBox.bottomRight = bottomRight
                    tmpBox.size = index
                    boxes = append(boxes, tmpBox)
                }
            }
        }

    }
    return len(boxes)
}
