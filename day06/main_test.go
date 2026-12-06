package main

import (
	"strings"
	"testing"
)

const example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
const expected1 = "6"

var expected2 = point{12, 22}
var required = map[string]point{"1": {11, 20}, "2": {10, 22}, "3": {12, 20}}
var targetID = "7"

func TestPart1(t *testing.T) {
	entangledLightConnections := strings.Split(strings.TrimSpace(example), "\n")
	if got := part1(entangledLightConnections); got != expected1 {
		t.Errorf("part1 = %s, want %s", got, expected1)
	}
}

func TestPart2(t *testing.T) {
	entangledLightConnections := strings.Split(strings.TrimSpace(example), "\n")
	if x, y := part2(entangledLightConnections, required, targetID); (point{x, y}) != expected2 {
		t.Errorf("part2 = (%d,%d), want (%d,%d)", x, y, expected2.x, expected2.y)
	}
}
