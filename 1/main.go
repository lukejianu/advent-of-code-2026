package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
)

type idFrequency struct {
	id        int
	frequency uint
}

func main() {
	lines := readLines()
	ansOne := doPartOne(lines)
	ansTwo := doPartTwo(lines)
	fmt.Printf("Part One: %d\n", ansOne)
	fmt.Printf("Part Two: %d\n", ansTwo)
}

func doPartOne(lines []string) int {
	ids := parseLines(lines)

	idFrequencyMap := map[int]uint{}

	for _, id := range ids {
		idFrequencyMap[id] += 1
	}

	idFrequencyList := []idFrequency{}
	for id, freq := range idFrequencyMap {
		idFrequencyList = append(idFrequencyList, idFrequency{id, freq})
	}

	slices.SortFunc(idFrequencyList, func(a, b idFrequency) int {
		return cmp.Compare(a.frequency, b.frequency)
	})

	n := len(idFrequencyList)
	threeMostFrequent := idFrequencyList[n-3 : n]

	res := 1
	for _, idFreq := range threeMostFrequent {
		res *= idFreq.id
	}

	return res
}

func doPartTwo(lines []string) int {
	ids := parseLines(lines)

	idFrequencyMap := map[int]uint{}

	for _, id := range ids {
		idFrequencyMap[id] += 1
	}

	idFrequencyList := []idFrequency{}
	for id, freq := range idFrequencyMap {
		idFrequencyList = append(idFrequencyList, idFrequency{id, freq})
	}

	slices.SortFunc(idFrequencyList, func(a, b idFrequency) int {
		return cmp.Compare(a.frequency, b.frequency)
	})

	threeLeastFrequent := idFrequencyList[0:3]

	res := 1
	for _, idFreq := range threeLeastFrequent {
		res *= idFreq.id
	}

	return res
}

func parseLines(lines []string) []int {
	ids := []int{}
	for _, line := range lines {
		ids = append(ids, stringToInt(line))
	}
	return ids
}

func readLines() []string {
	lines := []string{}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func stringToInt(s string) int {
	i, err := strconv.Atoi(s)
	must(err)
	return i
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
