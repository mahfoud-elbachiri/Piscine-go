package piscine

func Split(s, sep string) []string {
	ls := len(s)
	l := len(sep)
	var t string

	p := make([]string, 0)

	// Change sep with space

	for i := 0; i < ls-l; i++ {
		if s[i:i+l] == sep {
			s = s[:i] + " " + s[i+l:]
			ls = ls - l
		}
	}

	// Splite with space

	for i := 0; i < len(s); i++ {
		if s[i] != 32 {
			t += string(s[i])
		} else {
			p = append(p, t)
			t = ""

		}
	}

	if t != "" {
		p = append(p, t)
	}

	return p
}
