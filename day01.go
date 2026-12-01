package main

import (
	"sort"
	"strconv"
	"strings"
)

type Day01 struct{}

func (Day01) Part1(input string) (string, error) {
	counts := map[int]int{}
	for row := range strings.SplitSeq(input, "\n") {
		if len(strings.TrimSpace(row)) == 0 {
			continue
		}
		id, err := strconv.Atoi(row)
		if err != nil {
			return "", err
		}
		counts[id]++
	}

	type kv struct {
		Id    int
		Count int
	}

	var pairs []kv
	for k, v := range counts {
		pairs = append(pairs, kv{k, v})
	}

	sort.Slice(pairs, func(left, right int) bool {
		return pairs[left].Count > pairs[right].Count
	})

	i := 0
	result := 1
	for _, pair := range pairs {
		if i > 2 {
			break
		}
		i++
		result *= pair.Id
	}

	return strconv.Itoa(result), nil
}

func (Day01) Part2(input string) (string, error) {
	counts := map[int]int{}
	for row := range strings.SplitSeq(input, "\n") {
		if len(strings.TrimSpace(row)) == 0 {
			continue
		}
		id, err := strconv.Atoi(row)
		if err != nil {
			return "", err
		}
		counts[id]++
	}

	type kv struct {
		Id    int
		Count int
	}

	var pairs []kv
	for k, v := range counts {
		pairs = append(pairs, kv{k, v})
	}

	sort.Slice(pairs, func(left, right int) bool {
		return pairs[left].Count < pairs[right].Count
	})

	i := 0
	result := 1
	for _, pair := range pairs {
		if i > 2 {
			break
		}
		i++
		result *= pair.Id
	}

	return strconv.Itoa(result), nil
}
