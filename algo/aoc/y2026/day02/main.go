package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

var defaultColors = []byte("roygbv")

type RobotState struct {
	colors []byte
	p      int
}

func NewRobotState(colors []byte) RobotState {
	return RobotState{colors: colors, p: 0}
}

func (s *RobotState) Move(c byte) int {
	steps := 0
	for {
		steps += 1
		s.p += 1
		if s.p == len(s.colors) {
			s.p = 0
		}
		if s.colors[s.p] == c {
			return steps
		}
	}
}

func distance(program []byte, colors []byte) int {
	s := NewRobotState(colors)
	ans := 0
	for i := range len(program) {
		ans += s.Move(program[i])
	}
	return ans
}

func solvePart1(input string) string {
	ans := distance([]byte(input), defaultColors)
	return strconv.Itoa(ans)
}

func solvePart2(input string) string {
	s := []byte(input)
	count := make(map[byte]int)
	for _, c := range s {
		count[c] += 1
	}
	t := make([]byte, 0)
	color := defaultColors[0]
	for range count[color] {
		t = append(t, color)
	}
	for i := len(defaultColors) - 1; i > 0; i-- {
		color = defaultColors[i]
		for range count[color] {
			t = append(t, color)
		}
	}
	ans := distance(t, defaultColors)
	return strconv.Itoa(ans)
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
