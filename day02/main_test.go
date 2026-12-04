package main

import (
	"strings"
	"testing"
)

const example = `roygbv`
const expected1 = 11
const expected2 = 0

func TestPart1(t *testing.T) {
	prog := strings.TrimSpace(example)
	if got := part1(prog); got != expected1 {
		t.Errorf("part1 = %d, want %d", got, expected1)
	}
}

func TestPart2(t *testing.T) {
	prog := strings.TrimSpace(example)
	if got := part2(prog); got != expected2 {
		t.Errorf("part1 = %d, want %d", got, expected2)
	}
}
