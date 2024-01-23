package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n < 0 {

		n = -n
		z01.PrintRune('-')

	}
	if n == -9223372036854775808 {
		PrintNbr(9)
		n = 223372036854775808
	}

	if n > 9 {
		PrintNbr(n / 10)
		PrintNbr(n % 10)

	} else {
		z01.PrintRune(rune(n + 48))
	}
}
