package piscine

func Index(s string, toFind string) int {
	for y := 0; y <= len(s)-len(toFind); y++ {
		if s[y:y+len(toFind)] == toFind {
			return y
		}
	}

	return -1
}
