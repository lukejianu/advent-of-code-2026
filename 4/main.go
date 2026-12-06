package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

type barcodeBit int

const (
	bbRed barcodeBit = iota
	bbOrange
	bbYellow
	bbGreen
	bbBlue
	bbViolet
	bbUnk
)

type barcode = []barcodeBit

func main() {
	lines := readLines()
	ansOne := doPartOne(lines)
	ansTwo := doPartTwo(lines)
	fmt.Printf("Part One: %d\n", ansOne)
	fmt.Printf("Part Two: %d\n", ansTwo)
}

func doPartOne(lines []string) int {
	barcodes := parseLinesPartOne(lines)
	totalInstructions := 0
	for _, barcode := range barcodes {
		totalInstructions += computeMinimum(barcode)
	}
	return totalInstructions
}

func doPartTwo(lines []string) int {
	code := parseLinesPartTwo(lines)

	instructions := []barcodeBit{}
	for _, b := range code {
		instructions = append(instructions, b)
		if tryExecute(code, instructions) {
			break
		}
	}
	return len(instructions)
}

func computeMinimum(code barcode) int {
	instructions := []barcodeBit{}
	for _, b := range code {
		instructions = append(instructions, b)
		if tryExecute(code, instructions) {
			break
		}
	}
	return len(instructions)
}

func tryExecute(code barcode, instructions []barcodeBit) bool {
	instructions = slices.Clone(instructions)
	i := 0
	for _, b := range code {
		instr := instructions[i]
		if instr != b && b != bbUnk && instr != bbUnk {
			return false
		}
		if instr != b && instr == bbUnk {
			instructions[i] = b
		}
		i += 1
		if i == len(instructions) {
			i = 0
		}
	}
	return true
}

func parseLinesPartOne(lines []string) []barcode {
	barcodes := []barcode{}
	for _, line := range lines {
		b := barcode{}
		for _, c := range line {
			bit := parseBit(c)
			b = append(b, bit)
		}
		barcodes = append(barcodes, b)
	}
	return barcodes
}

func parseLinesPartTwo(lines []string) barcode {
	line := strings.Join(lines, "")
	b := barcode{}
	for _, c := range line {
		bit := parseBit(c)
		b = append(b, bit)
	}
	return b
}

func parseBit(c rune) barcodeBit {
	switch c {
	case 'r':
		return bbRed
	case 'o':
		return bbOrange
	case 'y':
		return bbYellow
	case 'g':
		return bbGreen
	case 'b':
		return bbBlue
	case 'v':
		return bbViolet
	case '?':
		return bbUnk
	}
	panic("bad bit")
}

func readLines() []string {
	lines := []string{}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}
