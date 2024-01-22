package main

import (
	"fmt"
)

type setPoint struct {
	x int
	y int
}

func main() {
	points := setPoint{}
	ptr := &points
	ptr.x = 42
	ptr.y = 21

	fmt.Printf("x = %d, y = %d\n", points.x, points.y)
}
