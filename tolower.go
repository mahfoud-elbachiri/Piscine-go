package piscine

func ToLower(s string) string {
	p := []rune(s)

	for i := range s {
		if p[i] >= 65 && p[i] <= 90 {
			p[i] = p[i] + 32
		}
	}
	return string(p)
}
