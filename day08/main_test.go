package main

import (
	"strings"
	"testing"
)

const example = `Seed: abcde
Password start: 60
Password length: 8`

const expected1 = "dceacbed"
const expected2 = "edebcaac"

func TestPart1(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(example), "\n")
	a, b, c := parseInput(lines)
	if pwd := part1(a, b, c); pwd != expected1 {
		t.Errorf("part1 = %s, want %s", pwd, expected1)
	}
}

func TestPart2(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(example), "\n")
	a, b, c := parseInput(lines)
	if pwd := part2(a, b, c); pwd != expected2 {
		t.Errorf("part2 = %s, want %s", pwd, expected2)
	}
}
