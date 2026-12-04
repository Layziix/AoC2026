package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type idCount struct {
	id, count int
}

func main() {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	fmt.Println("Part 1:", part1(lines))
}

func part1(lines []string) int {
	ids := map[int]int{}
	for _, line := range lines {
		id, _ := strconv.Atoi(line)
		ids[id]++
	}

	var mostCommon [3]idCount //ids always positive
	for k, v := range ids {
		switch {
		case v > mostCommon[0].count:
			mostCommon[1], mostCommon[2] = mostCommon[0], mostCommon[1]
			mostCommon[0] = idCount{k, v}
		case v > mostCommon[1].count:
			mostCommon[2] = mostCommon[1]
			mostCommon[1] = idCount{k, v}
		case v > mostCommon[2].count:
			mostCommon[2] = idCount{k, v}
		}
	}

	return mostCommon[0].id * mostCommon[1].id * mostCommon[2].id
}
