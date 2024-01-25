package piscine

func Map(f func(int) bool, a []int) []bool {
	var p []bool

	for _, x := range a {
		p = append(p, f(x))
	}

	return p
}
