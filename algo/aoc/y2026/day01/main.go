package main

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

type CountEntry struct {
	val   int
	count int
}

func parse(input string) []int {
	lines := strings.Split(input, "\n")
	a := make([]int, 0, len(lines))
	for _, line := range lines {
		num, _ := strconv.Atoi(line)
		a = append(a, num)
	}
	return a
}

func getCountList(a []int) []CountEntry {
	countMap := make(map[int]int)
	for _, x := range a {
		countMap[x] += 1
	}
	counts := make([]CountEntry, 0, len(countMap))
	for k, v := range countMap {
		counts = append(counts, CountEntry{k, v})
	}
	return counts
}

func solve(input string, countCmp func(a, b CountEntry) int) string {
	a := parse(input)
	counts := getCountList(a)
	slices.SortFunc(counts, countCmp)
	ans := counts[0].val * counts[1].val * counts[2].val
	return strconv.Itoa(ans)
}

func solvePart1(input string) string {
	cmp := func(a, b CountEntry) int {
		return -cmp.Compare(a.count, b.count)
	}
	return solve(input, cmp)
}

func solvePart2(input string) string {
	cmp := func(a, b CountEntry) int {
		return cmp.Compare(a.count, b.count)
	}
	return solve(input, cmp)
}

func main() {
	bytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
		os.Exit(1)
	}
	input := strings.TrimSpace(string(bytes))
	fmt.Println(solvePart1(input))
	fmt.Println(solvePart2(input))
}
