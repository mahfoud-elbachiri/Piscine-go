package piscine

func RockAndRoll(n int) string {
	a := "error: number is negative\n"
	b := "rock\n"
	c := "roll\n"
	d := "rock and roll\n"
	x := "error: non divisible\n"

	if n < 0 {
		return a
	}

	if n%2 == 0 && n%3 == 0 {
		return d
	} else if n%2 == 0 {
		return b
	} else if n%3 == 0 {
		return c
	} else {
		return x
	}
}
