package main

import (
	"fmt"
	"github/krishnaindani/advent-of-code/utils"
	"log"
	"strconv"
	"strings"
)

type opKind int

const (
	opAddAcc opKind = iota
	opSubAcc
)

type condOp string

const (
	condNone condOp = ""
	condLT   condOp = "<"
	condGT   condOp = ">"
)

type instruction struct {
	op      opKind
	x       int
	condOp  condOp
	condVal int
}

func parseInput(input []string) ([]instruction, error) {

	instructions := make([]instruction, len(input))

	for i, line := range input {
		inst, err := parseInstruction(strings.TrimSpace(line))
		if err != nil {
			return nil, err
		}
		instructions[i] = inst
	}

	return instructions, nil
}

func parseInstruction(line string) (instruction, error) {

	actionPart, condPart, hasCond := strings.Cut(line, " if ")

	fields := strings.Fields(actionPart)
	if len(fields) != 5 || fields[0] != "acc" || fields[1] != "=" {
		return instruction{}, fmt.Errorf("invalid instruction %q", line)
	}

	var inst instruction

	switch {
	case fields[2] == "acc" && fields[3] == "+":
		val, err := strconv.Atoi(fields[4])
		if err != nil {
			return instruction{}, fmt.Errorf("invalid instruction %q: %v", line, err)
		}
		inst.op = opAddAcc
		inst.x = val
	case fields[3] == "-" && fields[4] == "acc":
		val, err := strconv.Atoi(fields[2])
		if err != nil {
			return instruction{}, fmt.Errorf("invalid instruction %q: %v", line, err)
		}
		inst.op = opSubAcc
		inst.x = val
	default:
		return instruction{}, fmt.Errorf("invalid instruction %q", line)
	}

	if hasCond {
		condFields := strings.Fields(condPart)
		if len(condFields) != 3 || condFields[0] != "acc" {
			return instruction{}, fmt.Errorf("invalid condition %q", condPart)
		}

		threshold, err := strconv.Atoi(condFields[2])
		if err != nil {
			return instruction{}, fmt.Errorf("invalid condition %q: %v", condPart, err)
		}

		inst.condVal = threshold

		switch condFields[1] {
		case "<":
			inst.condOp = condLT
		case ">":
			inst.condOp = condGT
		default:
			return instruction{}, fmt.Errorf("invalid condition operator %q", condFields[1])
		}
	}

	return inst, nil
}

func partOne(input []instruction) int {
	return execute(input, 2026)
}

func execute(instruction []instruction, startAcc int) int {

	acc := startAcc

	for _, inst := range instruction {

		switch inst.condOp {
		case condLT:
			if !(acc < inst.condVal) {
				continue
			}
		case condGT:
			if !(acc > inst.condVal) {
				continue
			}
		}

		switch inst.op {
		case opAddAcc:
			acc += inst.x
		case opSubAcc:
			acc = inst.x - acc
		}
	}
	return acc
}

func main() {
	input, err := utils.ReadLines(utils.InputFile())
	if err != nil {
		log.Fatal("failed to read input file: ", err)
	}
	//fmt.Println("input: ", input)

	parsedInput, err := parseInput(input)
	if err != nil {
		log.Fatal("failed to parse input: ", err)
	}

	//fmt.Println("parsed input: ", parsedInput)

	fmt.Println("Part One: ", partOne(parsedInput))
}
