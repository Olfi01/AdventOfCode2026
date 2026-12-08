package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Day06 struct{}

var connections = map[int]map[int]bool{}

func calcMinStepsToEdge(conns map[int]map[int]bool, minStepsToEdge map[int]int) map[int]int {
	somethingChanged := false
	for key, value := range conns {
		if len(value) < 4 {
			minStepsToEdge[key] = 0
			continue
		}
		var min int
		val, ok := minStepsToEdge[key]
		if ok {
			min = val
		} else {
			min = 10000000000
		}
		for key1 := range value {
			val, ok := minStepsToEdge[key1]
			if ok && val+1 < min {
				min = val + 1
				somethingChanged = true
			}
		}
		if min < 10000000000 {
			minStepsToEdge[key] = min
		}
	}
	if somethingChanged {
		return calcMinStepsToEdge(conns, minStepsToEdge)
	} else {
		return minStepsToEdge
	}
}

func sanityCheck(conns map[int]map[int]bool) {
	twoConnCount := 0
	for key, value := range conns {
		if len(value) > 4 {
			panic(fmt.Sprintf("too many connections on key %d", key))
		}
		if len(value) < 2 {
			panic(fmt.Sprintf("too few connections on key %d", key))
		}
		if len(value) == 2 {
			twoConnCount++
			if twoConnCount > 4 {
				panic("Too many corners!")
			}
		}
	}
}

func (Day06) Part1(input string) (string, error) {
	for row := range strings.SplitSeq(input, "\n") {
		if strings.TrimSpace(row) == "" {
			continue
		}
		split := strings.Split(row, "-")
		left, err := strconv.Atoi(split[0])
		if err != nil {
			panic("Unexpected noninteger!")
		}
		for conn := range strings.SplitSeq(split[1], ",") {
			right, err := strconv.Atoi(conn)
			if err != nil {
				panic("Unexpected noninteger!")
			}
			_, ok := connections[left]
			if !ok {
				connections[left] = map[int]bool{}
			}
			connections[left][right] = true
			_, ok = connections[right]
			if !ok {
				connections[right] = map[int]bool{}
			}
			connections[right][left] = true
		}
	}
	sanityCheck(connections)
	minStepsToEdge := calcMinStepsToEdge(connections, map[int]int{})
	id := -1
	maxSteps := -1
	for key, value := range minStepsToEdge {
		if value > maxSteps {
			id = key
			maxSteps = value
		}
	}
	for key, value := range minStepsToEdge {
		if value == maxSteps && key != id {
			panic(fmt.Sprintf("Id %d had same number of min steps as center id %d!", key, id))
		}
	}
	return strconv.Itoa(id), nil
}

func calcMinStepsTo(conns map[int]map[int]bool, goal int, minStepsToGoal map[int]int) map[int]int {
	somethingChanged := false
	for key, value := range conns {
		if key == goal {
			_, ok := minStepsToGoal[key]
			if !ok {
				minStepsToGoal[key] = 0
				somethingChanged = true
			}
			continue
		}
		var min int
		val, ok := minStepsToGoal[key]
		if ok {
			min = val
		} else {
			min = 10000000000
		}
		for key1 := range value {
			val, ok := minStepsToGoal[key1]
			if ok && val+1 < min {
				min = val + 1
				somethingChanged = true
			}
		}
		if min < 10000000000 {
			minStepsToGoal[key] = min
		}
	}
	if somethingChanged {
		return calcMinStepsTo(conns, goal, minStepsToGoal)
	} else {
		return minStepsToGoal
	}
}

type coords struct {
	x int
	y int
}

var light1 = coords{x: 47, y: 30}
var light2 = coords{x: 29, y: 59}
var light3 = coords{x: 56, y: 35}
var target = 2026

/*func (Day06) Part2(input string) (string, error) {
	//	input = `7-8
	//6-9,8
	//1-4,6
	//5-7,6,2
	//9-2,4
	//3-1
	//8-3
	//`
	//	light1 = coords{x: 11, y: 20}
	//	light2 = coords{x: 10, y: 22}
	//	light3 = coords{x: 12, y: 20}
	//	goal = 7
	for row := range strings.SplitSeq(input, "\n") {
		if strings.TrimSpace(row) == "" {
			continue
		}
		split := strings.Split(row, "-")
		left, err := strconv.Atoi(split[0])
		if err != nil {
			panic("Unexpected noninteger!")
		}
		for conn := range strings.SplitSeq(split[1], ",") {
			right, err := strconv.Atoi(conn)
			if err != nil {
				panic("Unexpected noninteger!")
			}
			_, ok := connections[left]
			if !ok {
				connections[left] = map[int]bool{}
			}
			connections[left][right] = true
			_, ok = connections[right]
			if !ok {
				connections[right] = map[int]bool{}
			}
			connections[right][left] = true
		}
	}
	sanityCheck(connections)
	// yes this is unnecessary overkill idc
	minStepsTo1 := calcMinStepsTo(connections, 1, map[int]int{})
	minStepsTo2 := calcMinStepsTo(connections, 2, map[int]int{})
	minStepsTo3 := calcMinStepsTo(connections, 3, map[int]int{})
	stepsFrom1To2 := minStepsTo2[1]
	coordStepsFrom1To2 := int(math.Abs(float64(light1.x-light2.x)) + math.Abs(float64(light1.y-light2.y)))
	coordScaleF := float64(coordStepsFrom1To2) / float64(stepsFrom1To2)
	// scale = cSteps / steps
	// scale * steps = cSteps
	stepsTo1 := minStepsTo1[goal]
	stepsTo2 := minStepsTo2[goal]
	stepsTo3 := minStepsTo3[goal]
	var results = []coords{}
	for dx := 0.0; dx <= float64(stepsTo1)*coordScaleF; dx += coordScaleF {
		dy := float64(stepsTo1)*coordScaleF - dx
		x1 := light1.x + dx
		x2 := light1.x - dx
		y1 := light1.y + dy
		y2 := light1.y - dy
		possibleCoords := map[coords]bool{
			{x: x1, y: y1}: true,
			{x: x1, y: y2}: true,
			{x: x2, y: y1}: true,
			{x: x2, y: y2}: true,
		}
		for coord := range possibleCoords {
			distance2 := math.Abs(float64(light2.x-coord.x)) + math.Abs(float64(light2.y-coord.y))
			distance3 := math.Abs(float64(light3.x-coord.x)) + math.Abs(float64(light3.y-coord.y))
			if distance2/coordScaleF == float64(stepsTo2) && distance3/coordScaleF == float64(stepsTo3) {
				results = append(results, coord)
			}
		}
	}
	fmt.Printf("%v plausible results found!", len(results))
	return fmt.Sprintf("%d,%d", int(results[0].x), int(results[0].y)), nil
}*/

func hasKey(coordinates map[int]coords, key int) bool {
	_, ok := coordinates[key]
	return ok
}

func fillGrid(grid [][]int, connections map[int]map[int]bool) map[int]coords {
	coordinates := map[int]coords{grid[0][0]: {0, 0}}
	for n := range len(grid) * 2 {
		if n == 0 {
			conns := []int{}
			for key := range connections[grid[0][0]] {
				conns = append(conns, key)
			}
			grid[0][1] = conns[0]
			coordinates[conns[0]] = coords{0, 1}
			grid[1][0] = conns[1]
			coordinates[conns[1]] = coords{1, 0}
		} else {
			connected := map[int][]coords{}
			for key, value := range connections {
				if hasKey(coordinates, key) {
					continue
				}
				for conn := range value {
					val, ok := coordinates[conn]
					if ok {
						_, ok := connected[key]
						if !ok {
							connected[key] = []coords{}
						}
						connected[key] = append(connected[key], val)
					}
				}
			}
			for connectedNode, nodeConnections := range connected {
				var x, y int
				if len(nodeConnections) == 1 {
					if nodeConnections[0].x == 0 {
						x = 0
						y = nodeConnections[0].y + 1
					} else if nodeConnections[0].y == 0 {
						x = nodeConnections[0].x + 1
						y = 0
					} else {
						panic("Found a node with only one known connection but not on an edge!")
					}
				} else if len(nodeConnections) == 2 {
					x = max(nodeConnections[0].x, nodeConnections[1].x)
					y = max(nodeConnections[0].y, nodeConnections[1].y)
				} else {
					panic("Found a node with more than two known connections!")
				}
				grid[x][y] = connectedNode
				coordinates[connectedNode] = coords{x: x, y: y}
			}
		}
	}
	return coordinates
}

func (Day06) Part2(input string) (string, error) {
	// 	input = `7-8
	// 6-9,8
	// 1-4,6
	// 5-7,6,2
	// 9-2,4
	// 3-1
	// 8-3
	// `
	// 	light1 = coords{x: 11, y: 20}
	// 	light2 = coords{x: 10, y: 22}
	// 	light3 = coords{x: 12, y: 20}
	// 	target = 7
	for row := range strings.SplitSeq(input, "\n") {
		if strings.TrimSpace(row) == "" {
			continue
		}
		split := strings.Split(row, "-")
		left, err := strconv.Atoi(split[0])
		if err != nil {
			panic("Unexpected noninteger!")
		}
		for conn := range strings.SplitSeq(split[1], ",") {
			right, err := strconv.Atoi(conn)
			if err != nil {
				panic("Unexpected noninteger!")
			}
			_, ok := connections[left]
			if !ok {
				connections[left] = map[int]bool{}
			}
			connections[left][right] = true
			_, ok = connections[right]
			if !ok {
				connections[right] = map[int]bool{}
			}
			connections[right][left] = true
		}
	}
	sanityCheck(connections)
	squareSideLength := int(math.Sqrt(float64(len(connections))))
	corners := []int{}
	for key, value := range connections {
		if len(value) == 2 {
			corners = append(corners, key)
		}
	}
	for _, topLeftCorner := range corners {
		grid := make([][]int, squareSideLength)
		for i := range grid {
			grid[i] = make([]int, squareSideLength)
		}
		grid[0][0] = topLeftCorner
		coordinates := fillGrid(grid, connections)
		dx := light1.x - coordinates[1].x
		dy := light1.y - coordinates[1].y
		if coordinates[2].x+dx == light2.x && coordinates[2].y+dy == light2.y && coordinates[3].x+dx == light3.x && coordinates[3].y+dy == light3.y {
			resX := coordinates[target].x + dx
			resY := coordinates[target].y + dy
			return fmt.Sprintf("%d,%d", resX, resY), nil
		}
		// now flipped
		dx = light1.x - coordinates[1].y
		dy = light1.y - coordinates[1].x
		if coordinates[2].y+dx == light2.x && coordinates[2].x+dy == light2.y && coordinates[3].y+dx == light3.x && coordinates[3].x+dy == light3.y {
			resX := coordinates[target].y + dx
			resY := coordinates[target].x + dy
			return fmt.Sprintf("%d,%d", resX, resY), nil
		}
	}
	return "", errors.New("Did not find any correct orientation.")
}
