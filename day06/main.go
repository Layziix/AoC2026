package main

import (
	_ "embed"
	"fmt"

	//"slices"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	entangledLightConnections := strings.Split(strings.TrimSpace(input), "\n")
	fmt.Println("Part 1:", part1(entangledLightConnections))
	fmt.Println("Part 2:", part2(entangledLightConnections))
}

func buildLightConnections(entangledLightConnections []string) map[string][]string {
	lightConnections := map[string][]string{}

	for _, manualLine := range entangledLightConnections {
		splittedManualLine := strings.Split(manualLine, "-")
		startingLight := splittedManualLine[0]
		for connectedLight := range strings.SplitSeq(splittedManualLine[1], ",") {
			lightConnections[startingLight] = append(lightConnections[startingLight], connectedLight)
			lightConnections[connectedLight] = append(lightConnections[connectedLight], startingLight)
		}
	}

	return lightConnections
}

func bfsDistances(lightConnections map[string][]string, start string) map[string]int {
	dist := map[string]int{start: 0} // used as seen from alg
	queue := []string{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, next := range lightConnections[current] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[current] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}

func part1(lines []string) string {
	lightConnections := buildLightConnections(lines)

	var corners []string // only 4 - checked
	for light, neighbours := range lightConnections {
		if len(neighbours) == 2 {
			corners = append(corners, light)
		}
	}
	d1 := bfsDistances(lightConnections, corners[0])

	nearestCorner := corners[1]
	for _, c := range corners[2:] {
		if d1[c] < d1[nearestCorner] {
			nearestCorner = c
		}
	}
	d2 := bfsDistances(lightConnections, nearestCorner)
	widthMinus1 := d1[nearestCorner]

	for light := range lightConnections {
		x := (d1[light] - d2[light] + widthMinus1) / 2
		y := (d1[light] + d2[light] - widthMinus1) / 2
		if x == y && y == widthMinus1/2 {
			return light
		}
	}
	return ""
}

func part2(lightConnections []string) int {
	return 0
}
