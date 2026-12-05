package main

import (
	"strings"
	"testing"
)

const example = `#.#.#
.....
#.#.#
.....
#.#.#`
const expected1 = 5
const expected2 = 6

func TestPart1(t *testing.T) {
	prog := strings.Split(strings.TrimSpace(example), "\n")
	if got := part1(prog); got != expected1 {
		t.Errorf("part1 = %d, want %d", got, expected1)
	}
}

func TestPart2(t *testing.T) {
	prog := strings.Split(strings.TrimSpace(example), "\n")
	if got := part2(prog); got != expected2 {
		t.Errorf("part2 = %d, want %d", got, expected2)
	}
}
