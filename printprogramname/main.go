package main

import (
	//"fmt"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arg := os.Args
	i := 0

	for _, v := range arg[i][2:] {
		//  if i > 1 {
		z01.PrintRune(rune(v))
		//  }
	}
	z01.PrintRune('\n')
}
