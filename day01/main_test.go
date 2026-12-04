package main

import (
	"strings"
	"testing"
)

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`
const expected1 = 186276
const expected2 = 193050

func TestPart1(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(example), "\n")
	if got := part1(buildCountMap(lines)); got != expected1 {
		t.Errorf("part1 = %d, want %d", got, expected1)
	}
}

func TestPart2(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(example), "\n")
	if got := part2(buildCountMap(lines)); got != expected2 {
		t.Errorf("part1 = %d, want %d", got, expected2)
	}
}
