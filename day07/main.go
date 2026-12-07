package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

type instruction struct {
	id       string
	from, to string
	x, y     int
}

func main() {
	locationInstructions := strings.Split(strings.TrimSpace(input), "\n")
	x, y := part1(locationInstructions)
	fmt.Println("Part 1:", x, y)
	x, y = part2(locationInstructions)
	fmt.Println("Part 2:", x, y)
}

func buildInstructionMap(locationInstructions []string) map[string]instruction {
	instructionMap := map[string]instruction{}

	for _, locationInstruction := range locationInstructions {
		tokens := strings.Split(locationInstruction, " ")
		switch {
		case strings.Contains(locationInstruction, "between"):
			instructionMap[tokens[0]] = instruction{"between", tokens[3], tokens[5], 0, 0}
			fmt.Printf("Sucessfully parsed %s:\n\t between %s %s %d %d\n", locationInstruction, tokens[3], tokens[5], 0, 0)
		case strings.Contains(locationInstruction, "at"):
			var x, y int
			fmt.Sscanf(tokens[3], "%d,%d", &x, &y)
			instructionMap[tokens[0]] = instruction{"at", "", "", x, y}
			fmt.Printf("Sucessfully parsed %s:\n\t at %s %s %d %d\n", locationInstruction, "", "", x, y)
		case strings.Contains(locationInstruction, "from"):
			var x, y int
			fmt.Sscanf(tokens[2], "%d,%d", &x, &y)
			instructionMap[tokens[0]] = instruction{"from", tokens[4], "", x, y}
			fmt.Printf("Sucessfully parsed %s:\n\t from %s %s %d %d\n", locationInstruction, tokens[4], "", x, y)
		default:
			//should not happen - proper error management usually
			panic(fmt.Sprintf("error parsing instruction %s", locationInstruction))
		}
	}

	return instructionMap
}

func findKeyWordLocation(keyword string, instructionMap map[string]instruction) (int, int) {
	target := instructionMap[keyword]

	switch target.id {
	case "between":
		x1, y1 := findKeyWordLocation(target.from, instructionMap)
		x2, y2 := findKeyWordLocation(target.to, instructionMap)
		return (x1 + x2) / 2, (y1 + y2) / 2
	case "from":
		x, y := findKeyWordLocation(target.from, instructionMap)
		return x + target.x, y + target.y
	case "at":
		return target.x, target.y
	default:
		panic(fmt.Sprintf("error parsing id: %s", target.id))
	}
}

func part1(locationInstructions []string) (int, int) {
	instructionMap := buildInstructionMap(locationInstructions)

	return findKeyWordLocation("SHOVEL", instructionMap)
}

func part2(locationInstructions []string) (int, int) {
	return 0, 0
}
