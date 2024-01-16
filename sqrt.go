package piscine

func Sqrt(nb int) int {
	v := 1
	if nb < 0 {
		return 0
	}

	for v*v < nb {
		v++
	}

	if v*v == nb {
		return v
	} else {
		return 0
	}
}
