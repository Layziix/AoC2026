package main

import (
	_ "embed"
	"fmt"
	"slices"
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
	current := 'r'
	rest := []rune(waypoints[1:])
	slices.Reverse(rest)
	longestWaypointOrder := waypoints[:1] + string(rest)
	waypointCount := map[rune]int{}

	for _, waypoint := range program {
		waypointCount[waypoint]++
	}

	var distance int
	for _, waypoint := range longestWaypointOrder {
		if waypoint == current { // init case
			distance += 6 * waypointCount[waypoint]
		} else {
			step := strings.IndexRune(waypoints, waypoint) - strings.IndexRune(waypoints, current)
			if step < 0 {
				step += 6
			}
			if waypointCount[waypoint] != 0 {
				distance += step + 6*(waypointCount[waypoint]-1)
				current = waypoint
			}
		}
	}

	return distance
}
