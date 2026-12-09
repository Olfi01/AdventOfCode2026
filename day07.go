package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	z3 "github.com/Z3Prover/z3/src/api/go"
)

type Day07 struct{}

type instruction struct {
	kind string
	op1  string
	op2  string
	op3  string
}

var rCoords, _ = regexp.Compile(`([A-Z]+) is at (\d+),(\d+)`)
var rRelative, _ = regexp.Compile(`([A-Z]+) is ([+-]\d+),([+-]\d+) from ([A-Z]+)`)
var rBetween, _ = regexp.Compile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)

var cache = map[string]coords{}

func evaluateInstruction(instructions map[string]instruction, instructionKey string) (int, int) {
	val, ok := cache[instructionKey]
	if ok {
		return val.x, val.y
	}
	instruction := instructions[instructionKey]
	switch instruction.kind {
	case "coords":
		x, err := strconv.Atoi(instruction.op1)
		if err != nil {
			panic("Invalid coordinates found!")
		}
		y, err := strconv.Atoi(instruction.op2)
		if err != nil {
			panic("Invalid coordinates found!")
		}
		cache[instructionKey] = coords{x: x, y: y}
		return x, y
	case "relative":
		dx, err := strconv.Atoi(instruction.op1)
		if err != nil {
			panic("Invalid coordinates found!")
		}
		dy, err := strconv.Atoi(instruction.op2)
		if err != nil {
			panic("Invalid coordinates found!")
		}
		x, y := evaluateInstruction(instructions, instruction.op3)
		cache[instructionKey] = coords{x: x + dx, y: y + dy}
		return cache[instructionKey].x, cache[instructionKey].y
	case "between":
		x1, y1 := evaluateInstruction(instructions, instruction.op1)
		x2, y2 := evaluateInstruction(instructions, instruction.op2)
		x := (x1 + x2) / 2
		y := (y1 + y2) / 2
		cache[instructionKey] = coords{x: x, y: y}
		return x, y
	}
	panic("Unknown instruction kind: " + instruction.kind)
}

func (Day07) Part1(input string) (string, error) {
	instructions := map[string]instruction{}
	for row := range strings.SplitSeq(input, "\n") {
		if strings.TrimSpace(row) == "" {
			continue
		}
		matches := rCoords.FindAllStringSubmatch(row, 1)
		if len(matches) > 0 {
			instructions[matches[0][1]] = instruction{kind: "coords", op1: matches[0][2], op2: matches[0][3]}
		}
		matches = rRelative.FindAllStringSubmatch(row, 1)
		if len(matches) > 0 {
			instructions[matches[0][1]] = instruction{kind: "relative", op1: matches[0][2], op2: matches[0][3], op3: matches[0][4]}
		}
		matches = rBetween.FindAllStringSubmatch(row, 1)
		if len(matches) > 0 {
			instructions[matches[0][1]] = instruction{kind: "between", op1: matches[0][2], op2: matches[0][3]}
		}
	}
	x, y := evaluateInstruction(instructions, "SHOVEL")
	return fmt.Sprintf("%d,%d", x, y), nil
}

func (Day07) Part2(input string) (string, error) {
	vectors := map[string]bool{}
	for row := range strings.SplitSeq(input, "\n") {
		if strings.TrimSpace(row) == "" {
			continue
		}
		matches := rCoords.FindAllStringSubmatch(row, 1)
		if len(matches) > 0 {
			vectors[matches[0][1]] = true
		}
		matches = rRelative.FindAllStringSubmatch(row, 1)
		if len(matches) > 0 {
			vectors[matches[0][1]] = true
			vectors[matches[0][4]] = true
		}
		matches = rBetween.FindAllStringSubmatch(row, 1)
		if len(matches) > 0 {
			vectors[matches[0][1]] = true
			vectors[matches[0][2]] = true
			vectors[matches[0][3]] = true
		}
	}
	h := []string{}
	for key := range vectors {
		h = append(h, key)
	}
	ctx := z3.NewContext()
	header := map[string]*z3.Expr{}
	for _, v := range h {
		header[v+"X"] = ctx.MkRealConst(v + "X")
		header[v+"Y"] = ctx.MkRealConst(v + "Y")
	}

	solver := ctx.NewSolver()
	for row := range strings.SplitSeq(input, "\n") {
		if strings.TrimSpace(row) == "" {
			continue
		}
		matches := rCoords.FindAllStringSubmatch(row, 1)
		if len(matches) > 0 {
			x, _ := strconv.Atoi(matches[0][2])
			y, _ := strconv.Atoi(matches[0][3])
			eqX := ctx.MkEq(header[matches[0][1]+"X"], ctx.MkReal(x, 1))
			eqY := ctx.MkEq(header[matches[0][1]+"Y"], ctx.MkReal(y, 1))
			solver.Assert(eqX)
			solver.Assert(eqY)
		}
		matches = rRelative.FindAllStringSubmatch(row, 1)
		if len(matches) > 0 {
			dx, _ := strconv.Atoi(matches[0][2])
			dy, _ := strconv.Atoi(matches[0][3])
			eqX := ctx.MkEq(header[matches[0][1]+"X"], ctx.MkAdd(ctx.MkReal(dx, 1), header[matches[0][4]+"X"]))
			eqY := ctx.MkEq(header[matches[0][1]+"Y"], ctx.MkAdd(ctx.MkReal(dy, 1), header[matches[0][4]+"Y"]))
			solver.Assert(eqX)
			solver.Assert(eqY)
		}
		matches = rBetween.FindAllStringSubmatch(row, 1)
		if len(matches) > 0 {
			eqX := ctx.MkEq(ctx.MkMul(ctx.MkReal(2, 1), header[matches[0][1]+"X"]), ctx.MkAdd(header[matches[0][2]+"X"], header[matches[0][3]+"X"]))
			eqY := ctx.MkEq(ctx.MkMul(ctx.MkReal(2, 1), header[matches[0][1]+"Y"]), ctx.MkAdd(header[matches[0][2]+"Y"], header[matches[0][3]+"Y"]))
			solver.Assert(eqX)
			solver.Assert(eqY)
		}
	}

	if solver.Check() == z3.Satisfiable {
		model := solver.Model()
		x, ok := model.Eval(header["XX"], true)
		if !ok {
			return "", errors.New("Could not determine x coordinate of X!")
		}
		y, ok := model.Eval(header["XY"], true)
		if !ok {
			return "", errors.New("Could not determine y coordinate of X!")
		}
		return fmt.Sprintf("%v,%v", x.String(), y.String()), nil
	} else {
		return "", errors.New("Z3 says its not satisfiable!")
	}
}
