package piscine

func NRune(s string, n int) rune {
	p := []rune(s)

	if n-1 <= len(s) && n-1 >= 0 {
		return p[n-1]
	}
	return 0
}
