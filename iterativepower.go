package piscine

func IterativePower(nb int, power int) int {
	i := 0
	x := 1
	if power < 0 {
		return 0
	}
	for i = 1; i <= power; i++ {
		x = x * nb
	}
	return x
}
