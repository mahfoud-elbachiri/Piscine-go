package main

import (
	"github.com/01-edu/z01"
)

type setPoint struct {
	x int
	y int
}

func main() {
	points := setPoint{}
	ptr := &points
	ptr.x = '4'
	ptr.y = '2'

	z01.PrintRune(rune(ptr.y))
}
