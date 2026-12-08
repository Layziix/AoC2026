package main

import (
	_ "embed"
	"fmt"
	"math"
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

func stepContaining(i, seedLen int) int {
	d := i - seedLen
	k := int((math.Sqrt(float64(1+8*d))-1)/2) + 1 // +1 because of float rounding down instead of up
	return k
}

func computeSeedIndex(seed string, i int) byte {
	for i >= len(seed) {
		k := stepContaining(i, len(seed)) // in which step did the index felt
		start := len(seed) + k*(k-1)/2    // string length just before step k
		offset := i - start               // position inside block k: 0..k-1
		i = 2*k - 2 - offset              // block k = last k chars before it, reversed
	}
	return seed[i]
}

func part1(seed string, pwdStart, pwdLen int) string {
	var passPasswordWord = make([]byte, 0, pwdLen)

	for i := range pwdLen {
		passPasswordWord = append(passPasswordWord, computeSeedIndex(seed, pwdStart+i-1))
	}

	return string(passPasswordWord)
}

func part2(seed string, pwdStart, pwdLen int) string {
	const adjustment = 100000000000000
	return part1(seed, pwdStart+adjustment, pwdLen)
}

func HasDuplicates[T comparable](slice []T) bool {
	seen := make(map[T]struct{}, len(slice))
	for _, item := range slice {
		if _, exists := seen[item]; exists {
			return true
		}
		seen[item] = struct{}{}
	}
	return false
}

func main() {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	seed, pwdStart, pwdLen := parseInput(lines)
	fmt.Println("Part 1:", part1(seed, pwdStart, pwdLen))
	fmt.Println("Part 2:", part2(seed, pwdStart, pwdLen))
}

/*
at step k: k chars are added, so the length is l_s + 1 + 2 + ... + k = l_s + k(k+1)/2
-> before step k the length is L_k = l_s + k(k-1)/2
-> block k occupies indices (0-based) L_k ... L_k + k - 1

we want from index p_s to p_e = p_s + l_p - 1 (inclusive)
-> for an index i >= l_s, find the minimum step k such that l_s + k(k+1)/2 > i
<=> k^2 + k - 2(i - l_s) > 0
<=> k > (-1 + sqrt(1 + 8(i - l_s))) / 2
we choose k = upper((-1 + sqrt(1 + 8(i - l_s))) / 2)), the positive root,
because of the upward parabola and positive root

now i is located in block k
-> i.e. between index L_k = l_s + k(k-1)/2 and L_k + k - 1
-> This range can be reindexed as 0...k-1 by using o = i - L_k
-> Because it was reversed, block[o] was in fact source[k-1-o]
-> And because the source starts at index k-1 (s_(k-1) ... s_(2k-2)), source[j] was in fact s_(k-1+j)
-> So s_i = s_(2k-2-o) = s_(2k - 2 - i + l_s + k(k-1)/2)

=> We can iteratively find p_j = s_(p_s + j) for all j between 0 and l_p - 1 until reaching the basic seed
*/
