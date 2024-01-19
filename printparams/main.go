package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	ar := os.Args
	i := 1

	for _, v := range ar[i:] {

		for j := range v {
			z01.PrintRune(rune(v[j]))
		}
		z01.PrintRune('\n')
	}
}
