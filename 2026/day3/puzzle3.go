package main

import (
	"flag"
	"utils"
	. "utils"
)

var test *bool

func main() {
	test = flag.Bool("t", false, "use sample")
	flag.Parse()
	Start(test, 3, part1, part2, 5, 6)

}

func part1(lines []string) int {
	answer := 0
	grid := make(map[utils.Coord]bool)

	for y, line := range lines {
		for x, t := range line {
			if string(t) == "#" {
				grid[Coord{X: x, Y: y}] = true
			}
		}
	}

	for x := 0; x < len(lines[0]); x++ {
		for y := 0; y < len(lines); y++ {
			if grid[Coord{X: x, Y: y}] {
				y2 := y + 1
				for x2 := x + 1; x2 < len(lines[0]); x2++ {
					if y2 >= len(lines) {
						break
					}
					if grid[Coord{X: x2, Y: y2}] {
						if grid[Coord{X: x, Y: y2}] && grid[Coord{X: x2, Y: y}] {
							answer++
						}
					}
					y2++
				}
			}
		}
	}

	return answer
}

func part2(lines []string) int {
	answer := 0

	grid := make(map[utils.Coord]bool)
	for y, line := range lines {
		for x, t := range line {
			if string(t) == "#" {
				grid[Coord{X: x, Y: y}] = true
			}
		}
	}

	for y := 0; y < len(lines); y++ {
		for x := 0; x < len(lines[0]); x++ {
			if grid[Coord{X: x, Y: y}] {
				for y2 := y; y2 < len(lines); y2++ {
					for x2 := x + 1; x2 < len(lines[0]); x2++ {
						if x2 == x && y2 == y {
							continue
						}
						if grid[Coord{X: x2, Y: y2}] {
							xDist := x2 - x
							yDist := y2 - y
							x3 := x - yDist
							y3 := y + xDist
							x4 := x2 - yDist
							y4 := y2 + xDist
							if grid[Coord{X: x3, Y: y3}] && grid[Coord{X: x4, Y: y4}] {
								answer++
							}
						}
					}
				}
			}
		}
	}
	return answer
}
