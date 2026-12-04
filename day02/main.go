package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

const waypoints string = "roygbv"

func main() {
	program := strings.TrimSpace(input)
	fmt.Println("Part 1:", part1(program))
	fmt.Println("Part 2:", part2(program))
}

func part1(program string) int {
	current := 'r'
	var distance int

	for _, waypoint := range program {
		if current == waypoint {
			distance += 6
		} else {
			step := strings.IndexRune(waypoints, waypoint) - strings.IndexRune(waypoints, current)
			if step < 0 {
				step += 6
			}
			distance += step
		}
		current = waypoint
	}

	return distance
}

func part2(program string) int {
	fmt.Println(program)
	return 0
}
