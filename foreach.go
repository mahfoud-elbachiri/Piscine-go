package piscine

import "github.com/01-edu/z01"

func ForEach(f func(int), a []int) {
	for _, x := range a {
		f(x)
	}
}

func main() {
	a := []int{1, 2, 3, 4, 5, 6}
	ForEach(PrintNbr, a)
	z01.PrintRune('\n')
}
