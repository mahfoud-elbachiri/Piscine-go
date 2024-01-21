package piscine

func SplitWhiteSpaces(s string) []string {
	var m string
	var p []string

	for i := 0; i < len(s); i++ {
		if !(s[i] == 32 || s[i] >= 7 && s[i] <= 13) {
			m += string(s[i])
		} else if s[i] == 32 || s[i] >= 7 && s[i] <= 13 {
			if m != "" {
				p = append(p, m)
				m = ""
			}
		}
	}
	if m != "" {
		p = append(p, m)
		m = ""
	}

	return p
}
