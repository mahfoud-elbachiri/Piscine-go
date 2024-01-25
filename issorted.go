package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) > 1 {
		for v := 0; v < len(a)-1; v++ {
			if (f(a[v], a[v+1]) == 1) || (f(a[v], a[v+1]) == 0) {
				return false
			}
		}
	}

	return true
}
