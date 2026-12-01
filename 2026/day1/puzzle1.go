package main

import (
	"flag"
	"math"
	. "utils"
)

var test *bool

func main() {
	test = flag.Bool("t", false, "use sample")
	flag.Parse()

	Start(test, 1, part1, part2, 186276, 193050)

}

func part1(lines []string) int {
	answer := 0

	counts := make(map[string]int)

	for _, line := range lines {
		counts[line]++
	}

	var a, b, c string

	for k, v := range counts {
		if v > counts[a] {
			c = b
			b = a
			a = k
		} else if v > counts[b] {
			c = b
			b = k
		} else if v > counts[c] {
			c = k
		}
	}

	answer = S2i(a) * S2i(b) * S2i(c)

	return answer
}

func part2(lines []string) int {
	answer := 0

	counts := make(map[string]int)

	for _, line := range lines {
		counts[line]++
	}

	counts[""] = math.MaxInt

	var a, b, c string

	for k, v := range counts {
		if v < counts[a] {
			c = b
			b = a
			a = k
		} else if v < counts[b] {
			c = b
			b = k
		} else if v < counts[c] {
			c = k
		}
	}

	answer = S2i(a) * S2i(b) * S2i(c)
	return answer
}
