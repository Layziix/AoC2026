package main

import (
	_ "embed"
	"fmt"
	"math"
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
	ids := buildCountMap(lines)
	fmt.Println("Part 1:", part1(ids))
	fmt.Println("Part 2:", part2(ids))
}

func buildCountMap(lines []string) map[int]int {
	ids := map[int]int{}

	for _, line := range lines {
		id, _ := strconv.Atoi(line)
		ids[id]++
	}

	return ids
}

func compareAndUpdate(topthree *[3]idCount, comp func(a, b int) bool, id int, count int) {
	switch {
	case comp(count, topthree[0].count):
		topthree[1], topthree[2] = topthree[0], topthree[1]
		topthree[0] = idCount{id, count}
	case comp(count, topthree[1].count):
		topthree[2] = topthree[1]
		topthree[1] = idCount{id, count}
	case comp(count, topthree[2].count):
		topthree[2] = idCount{id, count}
	}
}

func part1(ids map[int]int) int {
	var mostCommon [3]idCount //ids always positive
	for key, value := range ids {
		compareAndUpdate(&mostCommon, func(a, b int) bool { return a > b }, key, value)
	}

	return mostCommon[0].id * mostCommon[1].id * mostCommon[2].id
}

func part2(ids map[int]int) int {
	lessCommon := [3]idCount{{0, math.MaxInt}, {0, math.MaxInt}, {0, math.MaxInt}}
	for key, value := range ids {
		compareAndUpdate(&lessCommon, func(a, b int) bool { return a < b }, key, value)
	}

	return lessCommon[0].id * lessCommon[1].id * lessCommon[2].id
}
