package main

import (
	"bufio"
	"cmp"
	"fmt"
	"math"
	"os"
	"slices"
)

type pos struct {
	x float64
	y float64
}

type posPair struct {
	p1 pos
	p2 pos
}

type square struct {
	p1 pos
	p2 pos
	p3 pos
	p4 pos
}

func main() {
	lines := readLines()
	ansOne := doPartOne(lines)
	ansTwo := doPartTwo(lines)
	fmt.Printf("Part One: %d\n", ansOne)
	fmt.Printf("Part Two: %d\n", ansTwo)
}

func doPartOne(lines []string) int {
	treeList := parseLines(lines)
	candidates := computeCandidates(treeList)

	treeSet := map[pos]struct{}{}
	for _, tree := range treeList {
		treeSet[tree] = struct{}{}
	}

	squares := map[square]struct{}{}
	for _, candidate := range candidates {
		checkCandidatePartOne(candidate, treeSet, squares)
	}

	return len(squares)
}

func doPartTwo(lines []string) int {
	treeList := parseLines(lines)
	candidates := computeCandidates(treeList)

	treeSet := map[pos]struct{}{}
	for _, tree := range treeList {
		treeSet[tree] = struct{}{}
	}

	squares := map[square]struct{}{}
	for _, candidate := range candidates {
		checkCandidatePartTwo(candidate, treeSet, squares)
	}

	return len(squares)
}

func computeCandidates(trees []pos) []posPair {
	candidates := []posPair{}
	for i := 0; i < len(trees); i++ {
		for j := i + 1; j < len(trees); j++ {
			tree1 := trees[i]
			tree2 := trees[j]
			candidates = append(candidates, posPair{tree1, tree2})
		}
	}
	return candidates
}

func checkCandidatePartOne(c posPair, trees map[pos]struct{}, squares map[square]struct{}) {
	p1 := c.p1
	p2 := c.p2

	if p1.x != p2.x {
		return
	}

	dy := p1.y - p2.y

	p3 := pos{p1.x + dy, p1.y}
	p4 := pos{p2.x + dy, p2.y}

	if _, ok := trees[p3]; !ok {
		return
	}

	if _, ok := trees[p4]; !ok {
		return
	}

	s := makeSquare(p1, p2, p3, p4)
	squares[s] = struct{}{}
}

func checkCandidatePartTwo(c posPair, trees map[pos]struct{}, squares map[square]struct{}) {
	p1 := c.p1
	p2 := c.p2

	midPos := pos{(p1.x + p2.x) / 2, (p1.y + p2.y) / 2}

	dx := p1.x - p2.x
	dy := p1.y - p2.y

	aDx := math.Abs(dx) / 2
	aDy := math.Abs(dy) / 2

	// If the slope is not positive, then that means that the slope of
	// the perpendicular line is positive. This means that the point
	// "to the left" of the mid point is below the mid point.
	if !isSlopePositive(dx, dy) {
		aDx *= -1
	}

	p3 := pos{midPos.x - aDy, midPos.y + aDx}
	p4 := pos{midPos.x + aDy, midPos.y - aDx}

	if p1 == p3 || p1 == p4 || p2 == p3 || p2 == p4 {
		return
	}

	if _, ok := trees[p3]; !ok {
		return
	}

	if _, ok := trees[p4]; !ok {
		return
	}

	s := makeSquare(p1, p2, p3, p4)
	squares[s] = struct{}{}
}

func makeSquare(p1, p2, p3, p4 pos) square {
	positions := []pos{p1, p2, p3, p4}
	slices.SortFunc(positions, func(a, b pos) int {
		res := cmp.Compare(a.x, b.x)
		if res != 0 {
			return res
		}
		return cmp.Compare(a.y, b.y)
	})
	return square{positions[0], positions[1], positions[2], positions[3]}
}

func isSlopePositive(dx, dy float64) bool {
	if dx == 0 {
		return true
	}
	return (dy / dx) > 0
}

func parseLines(lines []string) []pos {
	trees := []pos{}
	for y, line := range lines {
		for x, c := range line {
			if c == '#' {
				trees = append(trees, pos{float64(x), float64(y)})
			}
		}
	}
	return trees
}

func readLines() []string {
	lines := []string{}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}
