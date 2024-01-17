package piscine

func FindNextPrime(nb int) int {
	x := 2

	if nb <= 1 || (nb%2 == 0 && nb != 2) {
		return FindNextPrime(nb + 1)
	}

	for x = 3; x*x <= nb; x++ {
		if nb%x == 0 {
			return FindNextPrime(nb + 1)
		}
	}

	return nb
}
