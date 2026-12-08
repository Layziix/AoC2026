package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func parseInput(lines []string) (string, int, int) {
	var seed string
	var pwdArgs []int
	for _, line := range lines {
		arg := strings.Split(line, ": ")[1]
		if convertedArg, ok := strconv.Atoi(arg); ok == nil {
			pwdArgs = append(pwdArgs, convertedArg)
		} else {
			seed = arg
		}
	}
	return seed, pwdArgs[0], pwdArgs[1]
}

func generateNewSeed(sb *strings.Builder, n int) {
	s := []rune(sb.String()[n : 2*n+1])
	slices.Reverse(s)
	sb.WriteString(string(s))
}

func part1(seed string, pwdStart, pwdLen int) string {
	var sb strings.Builder
	sb.Grow(pwdStart + pwdLen)
	sb.WriteString(seed)

	processCompleted := false
	n := 0
	for !processCompleted {
		generateNewSeed(&sb, n)
		if sb.Len() >= pwdStart+pwdLen {
			processCompleted = true
		} else {
			n += 1
		}
	}

	return sb.String()[pwdStart-1 : pwdStart+pwdLen-1]
}

func part2(seed string, pwdStart, pwdLen int) string {
	return ""
}

func main() {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	seed, pwdStart, pwdLen := parseInput(lines)
	fmt.Println("Part 1:", part1(seed, pwdStart, pwdLen))
}
