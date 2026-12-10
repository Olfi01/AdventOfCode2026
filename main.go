package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"crazypokemondev.de/aoc2026/common"
	"github.com/atotto/clipboard"
)

var days = map[int]common.Day{
	1: Day01{},
	2: Day02{},
	3: Day03{},
	4: Day04{},
	5: Day05{},
	6: Day06{},
	7: Day07{},
	8: Day08{},
}

func main() {
	r := bufio.NewReader(os.Stdin)

	currentDay := time.Now().Day()
	fmt.Printf("Which day to run? [%d]\n", currentDay)
	s, err := r.ReadString('\n')
	if err != nil {
		fmt.Println(err)
		return
	}
	var day int
	if strings.TrimSpace(s) == "" {
		day = currentDay
	} else {
		day, err = strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	fmt.Println("Which part to run? [1]")
	s1, err := r.ReadString('\n')
	if err != nil {
		fmt.Println(err)
		return
	}
	var part int
	if strings.TrimSpace(s1) == "" {
		part = 1
	} else {
		part, err = strconv.Atoi(strings.TrimSpace(s1))
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	input, err := common.GetInput(day)
	if err != nil {
		fmt.Println(err)
		return
	}
	var solution string
	switch part {
	case 1:
		solution, err = days[day].Part1(input)
	case 2:
		solution, err = days[day].Part2(input)
	default:
		fmt.Println("Invalid part.")
		return
	}
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(solution)
	clipboard.WriteAll(solution)
}
