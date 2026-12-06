package main

import (
	_ "embed"
	"fmt"
	"math"

	//"slices"
	"strings"
)

//go:embed input.txt
var input string

type point struct {
	x, y int
}

type lightCell struct {
	id                    string
	co                    point
	connectedNeighboursID []string
}

func main() {
	entangledLightConnections := strings.Split(strings.TrimSpace(input), "\n")
	fmt.Println("Part 1:", part1(entangledLightConnections))
	var requiredIDCoordinates = map[string]point{"1": {47, 30}, "2": {29, 59}, "3": {56, 35}}
	var targetID = "2026"
	x, y := part2(entangledLightConnections, requiredIDCoordinates, targetID)
	fmt.Printf("Part 2: %d, %d\n", x, y)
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

func buildLightMap(entangledLightConnections []string) map[string]lightCell {
	lightConnections := buildLightConnections(entangledLightConnections)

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

	lightMap := map[string]lightCell{}
	for light := range lightConnections {
		x := (d1[light] - d2[light] + widthMinus1) / 2
		y := (d1[light] + d2[light] - widthMinus1) / 2
		lightMap[light] = lightCell{light, point{x, y}, lightConnections[light]}
	}
	return lightMap
}

func part1(entangledLightConnections []string) string {
	lightMap := buildLightMap(entangledLightConnections)
	nSquared := len(lightMap)
	n := int(math.Sqrt(float64(nSquared)))

	for id, light := range lightMap {
		if light.co.x == light.co.y && light.co.x == n/2 {
			return id
		}
	}

	return ""
}

func copy(originalMap map[string]lightCell) map[string]lightCell {
	newMap := make(map[string]lightCell)
	for key, value := range originalMap {
		newMap[key] = value
	}
	return newMap
}

func part2(entangledLightConnections []string, requiredIDCoordinates map[string]point, targetID string) (int, int) {
	transformations := []func(point, int) point{
		func(p point, n int) point { return p },                               //identity
		func(p point, n int) point { return point{p.y, p.x} },                 //transpose
		func(p point, n int) point { return point{n - 1 - p.y, n - 1 - p.x} }, //anti-diag
		func(p point, n int) point { return point{p.x, n - 1 - p.y} },         //vertical flip
		func(p point, n int) point { return point{n - 1 - p.x, p.y} },         //horizontal flip
		func(p point, n int) point { return point{p.y, n - 1 - p.x} },         //270º clockwise
		func(p point, n int) point { return point{n - 1 - p.x, n - 1 - p.y} }, //180º clockwise
		func(p point, n int) point { return point{n - 1 - p.y, p.x} }}         //90º clockwise

	lightMap := buildLightMap(entangledLightConnections)
	nSquared := len(lightMap)
	n := int(math.Sqrt(float64(nSquared)))
	fmt.Println(n*n == len(lightMap))

	for _, transform := range transformations {
		var shift point
		first := true
		matches := true
		for id, want := range requiredIDCoordinates {
			got := transform(lightMap[id].co, n)
			if first {
				shift = point{want.x - got.x, want.y - got.y}
				first = false
			} else if (point{got.x + shift.x, got.y + shift.y}) != want {
				matches = false
				break
			}
		}
		if matches {
			p := transform(lightMap[targetID].co, n)
			return p.x + shift.x, p.y + shift.y
		}
	}

	return 0, 0
}
