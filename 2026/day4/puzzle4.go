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

	Start(test, 4, part1, part2, 16, 0)

}

func part1(lines []string) int {
	answer := 0
	for _, barCode := range lines {
		answer += solve(barCode)
	}

	return answer
}

func part2(lines []string) int {
	barCode := strings.Join(lines, "")

	return solve(barCode)
}

func solve(barCode string) int {
	answer := 0
	usedColours := map[string]bool{}
	for _, c := range barCode {
		if c != '?' {
			usedColours[string(c)] = true
		}
	}
	colourCount := len(usedColours)
	count := 0

	inst := ""
	for len(inst) < len(barCode) {
		inst = barCode[:colourCount+count]
		count++
		if colourCount == 0 {
			answer += 1
			break
		}
		cols := make([]string, 0, len(barCode)/len(inst))
		i := 0
		for i < len(barCode) {
			next := ""
			if i+len(inst) > len(barCode) {
				next = barCode[i:]
			} else {
				next = barCode[i : i+len(inst)]
			}
			cols = append(cols, next)
			i += len(inst)
		}
		nope := false
		updatableInst := []rune(inst)
		for _, col := range cols {
			for j, char := range col {
				if char == '?' {
					continue
				}
				if updatableInst[j] == '?' {
					updatableInst[j] = char
				}
				if char != updatableInst[j] {
					nope = true
					break
				}
			}
			if nope {
				break
			}
		}
		if !nope {
			answer += len(inst)
			break
		}
	}
	return answer
}
