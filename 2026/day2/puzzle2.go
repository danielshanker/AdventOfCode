package main

import (
	"flag"
	"strings"
	. "utils"
)

var test *bool

func main() {
	test = flag.Bool("t", false, "use sample")
	flag.Parse()

	Start(test, 2, part1, part2, 30, 55)

}

func part1(lines []string) int {
	return travel(lines[0])
}

func part2(lines []string) int {
	counts := make(map[string]int)
	for _, c := range lines[0] {
		counts[string(c)]++
	}

	line := strings.Repeat("r", counts["r"])
	line += strings.Repeat("v", counts["v"])
	line += strings.Repeat("b", counts["b"])
	line += strings.Repeat("g", counts["g"])
	line += strings.Repeat("y", counts["y"])
	line += strings.Repeat("o", counts["o"])
	return travel(line)
}

func travel(line string) int {
	answer := 0
	cur := 0
	colours := "roygbv"
	for _, c := range line {
		for {
			cur = (cur + 1) % 6
			answer++
			if string(c) == string(colours[cur]) {
				break
			}
		}
	}
	return answer
}
