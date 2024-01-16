package piscine

func AlphaCount(s string) int {
	i := 0
	for _, v := range s {
		if (v > 64 && v < 91) || (v > 96 && v < 123) {
			i++
		}
	}
	return i
}
