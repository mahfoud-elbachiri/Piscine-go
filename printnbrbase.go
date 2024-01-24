package piscine

import (
	"github.com/01-edu/z01"
)

func PrintNbrBase(nbr int, base string) {
	// Check The Uniqueness
	check := false
	for i := 0; i < len(base)-1; i++ {
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				check = true
				break

			}
		}
	}

	c := 0
	lb := len(base)

	if !check && lb >= 2 {

		if nbr < 0 {
			nbr *= -1
			z01.PrintRune('-')
		}
		// Int to Hold The result
		if lb > 1 {
			c = int(base[nbr%lb])
		}
		// Recursion
		if nbr/lb != 0 && lb > 1 {
			PrintNbrBase(nbr/lb, base)
		}
		// Print the rune form down to up in the recursion
		z01.PrintRune(rune(c))
	} else {
		z01.PrintRune('N')
		z01.PrintRune('V')
	}
}
