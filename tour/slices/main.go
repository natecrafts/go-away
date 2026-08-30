package main

import "golang.org/x/tour/pic"

func Pic(dx, dy int) [][]uint8 {
	res := make([][]uint8, dy)
	for y := range dy {
		res[y] = make([]uint8, dx)
		for x := range dx {
			res[y][x] = uint8((x + y) / 2)
		}
	}
	return res
}

func main() {
	pic.Show(Pic)
}
