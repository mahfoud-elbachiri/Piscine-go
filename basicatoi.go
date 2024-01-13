package piscine

func BasicAtoi(s string) int {

	num := 0
	for _, v := range s {
		if v >= '0' && v <= '9' {
			num = (num * 10) + int(v-48)
		} else if v == 0 {

		}
	}
	return num
}
