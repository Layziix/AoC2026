package main

import (
	"strings"
	"testing"
)

const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`
const expected1 = 4268
const expected2 = 35332647

func TestPart1(t *testing.T) {
	buttons := strings.Split(strings.TrimSpace(example), " ")
	if got := part1(buttons); got != expected1 {
		t.Errorf("part1 = %d, want %d", got, expected1)
	}
}

func TestPart2(t *testing.T) {
	buttons := strings.Split(strings.TrimSpace(example), " ")
	if got := part2(buttons); got != expected2 {
		t.Errorf("part2 = %d, want %d", got, expected2)
	}
}
