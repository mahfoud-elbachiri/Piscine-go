package piscine

func Index(s string, toFind string) int {
	i := 0
	j := 0

	for y := 0; y < len(s); y++ {

		if s[i] == toFind[j] {
			return i
		}
		i++
	}

	return -1
}
