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
}

func main() {
	r := bufio.NewReader(os.Stdin)
	currentDay := time.Now().Day()
	fmt.Printf("Which day to run? [%d]\n", currentDay)
	s, err := r.ReadString('\n')
	if (err != nil) {
		fmt.Println(err)
		return
	}
	day := 0
	if (strings.TrimSpace(s) == "") {
		day = currentDay
	} else {
		day, err = strconv.Atoi(s)
		if (err != nil) {
			fmt.Println(err)
			return
		}
	}
	input, err := common.GetInput(day)
	if (err != nil) {
		fmt.Println(err)
		return
	}
	solution := days[day].Solve(input)
	fmt.Println(solution)
	clipboard.WriteAll(solution)
}