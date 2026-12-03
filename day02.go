package main

import (
	"maps"
	"strconv"
	"strings"
)

type Day02 struct{}

var waypoints = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func (Day02) Part1(input string) (string, error) {
	distance := 0
	currentWaypoint := "r"
	for char := range strings.SplitSeq(input, "") {
		if strings.TrimSpace(char) == "" {
			continue
		}
		step := waypoints[char] - waypoints[currentWaypoint]
		if step <= 0 {
			step += len(waypoints)
		}
		distance += step
		currentWaypoint = char
	}
	return strconv.Itoa(distance), nil
}

func (Day02) Part2(input string) (string, error) {
	distance := 0
	currentWaypoint := "r"
	instructionsCount := map[string]int{}
	for char := range strings.SplitSeq(input, "") {
		if strings.TrimSpace(char) == "" {
			continue
		}
		instructionsCount[char]++
	}
	for cont := true; cont; cont = (len(instructionsCount) > 0) {
		var bestInstruction string = ""
		biggestStep := 0
		for instruction := range maps.Keys(instructionsCount) {
			step := waypoints[instruction] - waypoints[currentWaypoint]
			if step <= 0 {
				step += len(waypoints)
			}
			if step > biggestStep {
				bestInstruction = instruction
				biggestStep = step
			}
		}
		distance += biggestStep + 6*(instructionsCount[bestInstruction]-1)
		delete(instructionsCount, bestInstruction)
		currentWaypoint = bestInstruction
	}
	return strconv.Itoa(distance), nil
}
