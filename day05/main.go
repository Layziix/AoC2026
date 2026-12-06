package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	buttons := strings.Split(strings.TrimSpace(input), " ")
	fmt.Println("Part 1:", part1(buttons))
	fmt.Println("Part 2:", part2(buttons))
}

func parseInput(buttons []string) []func(int) int {
	var availableButtons []func(int) int

	for _, button := range buttons {
		switch button[1 : len(button)-1] {
		case "bksp":
			availableButtons = append(availableButtons, func(s int) int { return s / 10 })
		case "oct":
			var toOctal func(int) int
			toOctal = func(x int) int {
				if x < 8 {
					return x
				}
				return toOctal(x/8)*10 + x%8
			}
			availableButtons = append(availableButtons, toOctal)
		default:
			if strings.ContainsRune(button, '*') {
				digit := int(button[2] - '0')
				availableButtons = append(availableButtons, func(s int) int { return s * digit })
			} else if strings.ContainsRune(button, '/') {
				digit := int(button[2] - '0')
				if digit != 0 {
					availableButtons = append(availableButtons, func(s int) int { return s / digit })
				}
			} else if strings.ContainsRune(button, '-') {
				from, to := string(button[1]), string(button[4])
				availableButtons = append(availableButtons, func(s int) int {
					n, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(s), from, to))
					return n
				})
			} else {
				digit := int(button[1] - '0')
				availableButtons = append(availableButtons, func(s int) int { return s*10 + digit })
			}
		}
	}

	return availableButtons
}

func part1(buttons []string) int {
	availableButtons := parseInput(buttons)
	reachedNumbers := map[int]int{}

	var aux func(int, []func(int) int, int)
	aux = func(counter int, functions []func(int) int, score int) {
		if counter == 0 {
			reachedNumbers[score] = 1
		} else {
			for _, f := range functions {
				aux(counter-1, functions, f(score))
			}
		}
	}
	aux(3, availableButtons, 0)

	var total int
	for k := range reachedNumbers {
		total += k
	}
	return total
}

func part2(buttons []string) int {
	return 0
}
