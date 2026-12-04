package main

import (
	"bufio"
	"fmt"
	"os"
)

type waypoint = int

const (
	wpRed waypoint = iota
	wpOrange
	wpYellow
	wpGreen
	wpBlue
	wpViolet
)

func main() {
	lines := readLines()
	ansOne := doPartOne(lines)
	ansTwo := doPartTwo(lines)
	fmt.Printf("Part One: %d\n", ansOne)
	fmt.Printf("Part Two: %d\n", ansTwo)
}

func doPartOne(lines []string) int {
	program := parseLines(lines)

	pos := 0
	for _, instruction := range program {
		currWp := posToWaypoint(pos)
		targetWp := instruction
		pos += wpDistance(currWp, targetWp)
	}

	return pos
}

func doPartTwo(lines []string) int {
	program := parseLines(lines)

	instFreq := map[waypoint]uint{}
	for _, inst := range program {
		instFreq[inst] += 1
	}

	pos := 0
	for i := 0; i < len(program); i++ {
		currWp := posToWaypoint(pos)
		bestInst := chooseBestInst(currWp, instFreq)
		instFreq[bestInst] -= 1
		targetWp := bestInst
		pos += wpDistance(currWp, targetWp)
	}

	return pos
}

func chooseBestInst(currWp waypoint, instFreq map[waypoint]uint) waypoint {
	bestInst := currWp
	for {
		freq := instFreq[bestInst]
		if freq > 0 {
			return bestInst
		}
		bestInst -= 1
		if bestInst < 0 {
			bestInst = wpViolet
		}
	}
}

func wpDistance(sourceWp, targetWp waypoint) int {
	x := targetWp - sourceWp
	if x == 0 {
		return 6
	} else if x > 0 {
		return x
	}
	return x + 6
}

func posToWaypoint(pos int) waypoint {
	return pos % 6
}

func parseLines(lines []string) []waypoint {
	programString := lines[0]

	program := []waypoint{}
	for _, c := range programString {
		program = append(program, instructionToWaypoint(c))
	}

	return program
}

func instructionToWaypoint(c rune) waypoint {
	switch c {
	case 'r':
		return wpRed
	case 'o':
		return wpOrange
	case 'y':
		return wpYellow
	case 'g':
		return wpGreen
	case 'b':
		return wpBlue
	case 'v':
		return wpViolet
	default:
		panic("unknown instruction")
	}
}

func readLines() []string {
	lines := []string{}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}
