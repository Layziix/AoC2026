package main

import (
	"strings"
	"testing"
)

const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

var expected1 = [2]int{10185, 13797}
var expected2 = [2]int{0, 0} // no expl

func TestPart1(t *testing.T) {
	locationInstructions := strings.Split(strings.TrimSpace(example), "\n")
	if x, y := part1(locationInstructions); [2]int{x, y} != expected1 {
		t.Errorf("part1 = %d,%d, want %d", x, y, expected1)
	}
}

func TestPart2(t *testing.T) {
	locationInstructions := strings.Split(strings.TrimSpace(example), "\n")
	if x, y := part2(locationInstructions); [2]int{x, y} != expected2 {
		t.Errorf("part2 = %d,%d, want %d", x, y, expected2)
	}
}
