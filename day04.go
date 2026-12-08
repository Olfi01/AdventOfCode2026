package main

import (
	"errors"
	"strconv"
	"strings"
)

type Day04 struct{}

var colors = []string{"r", "o", "y", "g", "b", "v"}

func CanPrintWithNInstructions(barcode string, n int) bool {
	if n < 1 {
		return false
	}
	instructionSequences := []string{""}
	for i := range n {
		if barcode[i] == '?' {
			newSequences := []string{}
			for _, seq := range instructionSequences {
				for _, color := range colors {
					newSequences = append(newSequences, seq+color)
				}
			}
			instructionSequences = newSequences
		} else {
			for index, seq := range instructionSequences {
				instructionSequences[index] = seq + string(barcode[i])
			}
		}
	}
	for _, seq := range instructionSequences {
		if CanPrintWithInstructions(barcode, seq) {
			return true
		}
	}
	return false
}

func CanPrintWithInstructions(barcode string, instructions string) bool {
	length := len(instructions)
	for i := range len(barcode) {
		if barcode[i] != '?' && instructions[i%length] != barcode[i] {
			return false
		}
	}
	return true
}

func (Day04) Part1(input string) (string, error) {
	instructions := 0
	for barcode := range strings.SplitSeq(input, "\n") {
		if strings.TrimSpace(barcode) == "" {
			continue
		}
		canPrint := false
		for length := range len(barcode) + 1 {
			if CanPrintWithNInstructions(barcode, length) {
				instructions += length
				canPrint = true
				break
			}
		}
		if !canPrint {
			return "", errors.New("Failed to print barcode " + barcode)
		}
	}
	return strconv.Itoa(instructions), nil
}

func CanPrintWithNInstructionsSmart(barcode string, length int) bool {
	if length == 0 {
		return false
	}
	instructions := ""
	for range length {
		instructions += "?"
	}
	for offset := 0; offset < len(barcode); offset += length {
		for i := range length {
			if offset+i >= len(barcode) {
				break
			}
			if barcode[offset+i] == '?' {
				continue
			}
			if instructions[i] == '?' {
				bytes := []byte(instructions)
				bytes[i] = barcode[offset+i]
				instructions = string(bytes)
				continue
			}
			if barcode[offset+i] != instructions[i] {
				return false
			}
		}
	}
	return true
}

func (day Day04) Part2(input string) (string, error) {
	input = strings.ReplaceAll(input, "\n", "")
	for length := range len(input) + 1 {
		if CanPrintWithNInstructionsSmart(input, length) {
			return strconv.Itoa(length), nil
		}
	}
	return "", errors.New("Could not find a way to print the barcode.")
}
