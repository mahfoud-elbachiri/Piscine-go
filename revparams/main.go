package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	ar := os.Args
	i := 1
	j := len(ar) - 1

	for i = 1; i < j; i, j = i+1, j-1 {
		ar[i], ar[j] = ar[j], ar[i]
	}

	x := 1

	for _, v := range ar[x:] {

		for y := range v {
			z01.PrintRune(rune(v[y]))
		}
		z01.PrintRune('\n')
	}
}
