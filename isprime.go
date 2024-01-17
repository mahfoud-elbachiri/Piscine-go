package piscine

func IsPrime(nb int) bool {
	x := 2

	if nb <= 1 || (nb%2 == 0 && nb != 2) {
		return false
	}

	for x = 3; x <= nb/2; x++ {
		if nb%x == 0 {
			return false
		}
	}

	return true
}
