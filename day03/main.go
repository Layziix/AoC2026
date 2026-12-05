package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

type Point struct {
	x, y int
}

func main() {
	forestMap := strings.Split(strings.TrimSpace(input), "\n")
	fmt.Println("Part 1:", part1(forestMap))
	fmt.Println("Part 2:", part2(forestMap))
}

func getTrees(forestMap []string) []Point {
	treePositions := []Point{}

	for x, line := range forestMap {
		for y, element := range line {
			if element == '#' {
				treePositions = append(treePositions, Point{x, y})
			}
		}
	}

	return treePositions
}

func part1(forestMap []string) int {
	var forestCount int

	bound := min(len(forestMap), len(forestMap[0]))
	for step := 1; step < bound; step++ {
		for x, line := range forestMap {
			for y, element := range line {
				if x+step >= bound || y+step >= bound {
					break
				}
				if element == '#' && forestMap[x][y+step] == '#' && forestMap[x+step][y] == '#' && forestMap[x+step][y+step] == '#' {
					forestCount++
				}
			}
		}
	}

	return forestCount
}

func part2(forestMap []string) int {
	var forestCount int

	bound := min(len(forestMap), len(forestMap[0]))
	for step := 1; step < bound; step++ {
		for x, line := range forestMap {
			for y := range line {
				if x+step >= bound || y+step >= bound {
					break
				}
				for delta := range step {
					if forestMap[x][y+delta] == '#' && forestMap[x+delta][y+step] == '#' && forestMap[x+step-delta][y] == '#' && forestMap[x+step][y+step-delta] == '#' {
						forestCount++
					}
				}
			}
		}
	}

	return forestCount
}
