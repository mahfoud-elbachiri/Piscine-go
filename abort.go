package piscine

func Abort(a, b, c, d, e int) int {
	var hold []int

	hold = append(hold, a, b, c, d, e)

	for i := 0; i < len(hold); i++ {
		for j := i + 1; j < len(hold); j++ {
			if hold[j] > hold[i] {
				hold[j], hold[i] = hold[i], hold[j]
			}
		}
	}

	return hold[2]
}
