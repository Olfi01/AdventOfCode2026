package main

import (
	"fmt"
	"maps"
	"regexp"
	"strconv"
	"strings"
)

type Day05 struct{}

var rAppend, _ = regexp.Compile(`\[(\d+)\]`)

func _append(screen string, a string) string {
	if screen == "0" {
		return a
	} else {
		return screen + a
	}
}

var rMult, _ = regexp.Compile(`\[\*(\d+)\]`)

func mult(screen string, a string) string {
	num, err := strconv.Atoi(screen)
	if err != nil {
		panic("Invalid screen value!")
	}
	mult, err := strconv.Atoi(a)
	if err != nil {
		panic("Invalid a value!")
	}
	return strconv.Itoa(num * mult)
}

var rDiv, _ = regexp.Compile(`\[/(\d+)\]`)

func div(screen string, a string) string {
	num, err := strconv.Atoi(screen)
	if err != nil {
		panic("Invalid screen value!")
	}
	div, err := strconv.Atoi(a)
	if err != nil {
		panic("Invalid a value!")
	}
	return strconv.Itoa(num / div)
}

var rReplace, _ = regexp.Compile(`\[(\d+)->(\d+)\]`)

func replace(screen string, a string, b string) string {
	return strings.ReplaceAll(screen, a, b)
}

var rOct, _ = regexp.Compile(`\[oct\]`)

func oct(screen string) string {
	num, err := strconv.Atoi(screen)
	if err != nil {
		panic("Invalid screen value!")
	}
	return fmt.Sprintf("%o", num)
}

var rBksp, _ = regexp.Compile(`\[bksp\]`)

func bksp(screen string) string {
	result := screen[:len(screen)-1]
	if len(result) < 1 {
		return "0"
	} else {
		return result
	}
}

type opCacheKey struct {
	screen    string
	operation string
}

// I only realized after I coded this that this cache is pointless. I will keep it around regardless, because Fuck You.
var opCache = map[opCacheKey]string{}

func execute(screen string, operation string) string {
	val, ok := opCache[opCacheKey{screen: screen, operation: operation}]
	if ok {
		return val
	}
	matches := rAppend.FindAllStringSubmatch(operation, 1)
	if len(matches) > 0 {
		result := _append(screen, matches[0][1])
		opCache[opCacheKey{screen: screen, operation: operation}] = result
		return result
	}
	matches = rMult.FindAllStringSubmatch(operation, 1)
	if len(matches) > 0 {
		result := mult(screen, matches[0][1])
		opCache[opCacheKey{screen: screen, operation: operation}] = result
		return result
	}
	matches = rDiv.FindAllStringSubmatch(operation, 1)
	if len(matches) > 0 {
		result := div(screen, matches[0][1])
		opCache[opCacheKey{screen: screen, operation: operation}] = result
		return result
	}
	matches = rReplace.FindAllStringSubmatch(operation, 1)
	if len(matches) > 0 {
		result := replace(screen, matches[0][1], matches[0][2])
		opCache[opCacheKey{screen: screen, operation: operation}] = result
		return result
	}
	if rOct.MatchString(operation) {
		result := oct(screen)
		opCache[opCacheKey{screen: screen, operation: operation}] = result
		return result
	}
	if rBksp.MatchString(operation) {
		result := bksp(screen)
		opCache[opCacheKey{screen: screen, operation: operation}] = result
		return result
	}
	panic("No matching operation found!")
}

func calcButtonPresses(screens map[int]bool, buttons []string, pressesLeft int) map[int]bool {
	if pressesLeft == 0 {
		return screens
	}
	newScreens := map[int]bool{}
	maps.Copy(newScreens, screens)
	for s := range screens {
		screen := strconv.Itoa(s)
		for _, button := range buttons {
			result := execute(screen, button)
			if len(result) > 4 {
				continue
			}
			r, err := strconv.Atoi(result)
			if err != nil {
				panic("Unexpected noninteger!")
			}
			if newScreens[r] {
				continue
			}
			newScreens[r] = true
		}
	}
	if len(screens) == len(newScreens) {
		return newScreens
	}
	return calcButtonPresses(newScreens, buttons, pressesLeft-1)
}

func (Day05) Part1(input string) (string, error) {
	input = strings.Trim(input, "\n")
	buttons := strings.Split(input, " ")
	results := calcButtonPresses(map[int]bool{0: true}, buttons, 3)
	sum := 0
	for key := range results {
		if results[key] {
			sum += key
		}
	}
	return strconv.Itoa(sum), nil
}

func (Day05) Part2(input string) (string, error) {
	input = strings.Trim(input, "\n")
	buttons := strings.Split(input, " ")
	results := calcButtonPresses(map[int]bool{0: true}, buttons, -1)
	sum := 0
	for key := range results {
		if results[key] {
			sum += key
		}
	}
	return strconv.Itoa(sum), nil
}
