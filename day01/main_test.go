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
const expected = 186276

func TestPart1(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(example), "\n")
	if got := part1(lines); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}
