package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	ar := os.Args
	i := 1

	for i := 1; i < len(ar); i++ {
		for j := i + 1; j < len(ar); j++ {
			if ar[i] > ar[j] {
				ar[i], ar[j] = ar[j], ar[i]
			}
		}
	}

	for _, v := range ar[i:] {

		for y := range v {
			z01.PrintRune(rune(v[y]))
		}
		z01.PrintRune('\n')
	}
}
