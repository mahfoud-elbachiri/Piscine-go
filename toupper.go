package piscine

func ToUpper(s string) string {
	p := []rune(s)

	for i := range s {
		if p[i] >= 97 && p[i] <= 122 {
			p[i] = p[i] - 32
		}
	}
	return string(p)
}
