package main

import (
	"math"
	"regexp"
	"slices"
	"strconv"
)

type Day08 struct{}

var rSeed, _ = regexp.Compile(`Seed: (\w+)`)
var rStart, _ = regexp.Compile(`Password start: (\d+)`)
var rLength, _ = regexp.Compile(`Password length: (\d+)`)

func extend(input string, n int) string {
	snippet := input[n-1 : n-1+n]
	runes := []rune(snippet)
	slices.Reverse(runes)
	return input + string(runes)
}

func (Day08) Part1(input string) (string, error) {
	matches := rSeed.FindAllStringSubmatch(input, 1)
	seed := matches[0][1]
	matches = rStart.FindAllStringSubmatch(input, 1)
	start, _ := strconv.Atoi(matches[0][1])
	matches = rLength.FindAllStringSubmatch(input, 1)
	length, _ := strconv.Atoi(matches[0][1])
	sequence := seed
	n := 1
	for len(sequence) < start+length {
		sequence = extend(sequence, n)
		n++
	}
	return sequence[start-1 : start-1+length], nil
}

// warning: one-based indices!
func findRuneAt(seed string, index int) rune {
	if index <= len(seed) {
		return []rune(seed)[index-1]
	}
	indexInExpansion := index - len(seed)
	// fancy inverse triangle number formula that I definitely didn't just look up
	n := int(math.Ceil((math.Sqrt(float64(8*indexInExpansion+1)) - 1) / 2))
	lastIndexInExpansion := (n * (n + 1)) / 2
	wantedIndex := lastIndexInExpansion - indexInExpansion + n
	return findRuneAt(seed, wantedIndex)
}

func (Day08) Part2(input string) (string, error) {
	matches := rSeed.FindAllStringSubmatch(input, 1)
	seed := matches[0][1]
	matches = rStart.FindAllStringSubmatch(input, 1)
	start, _ := strconv.Atoi(matches[0][1])
	start += 100000000000000
	matches = rLength.FindAllStringSubmatch(input, 1)
	length, _ := strconv.Atoi(matches[0][1])
	result := []rune{}
	for i := start; i-start < length; i++ {
		result = append(result, findRuneAt(seed, i))
	}
	return string(result), nil
}
