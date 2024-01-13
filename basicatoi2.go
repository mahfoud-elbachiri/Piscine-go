package piscine

func BasicAtoi2(s string) int {
	num := 0
	for _, v := range s {
		if v >= '0' && v <= '9' {
			num = (num * 10) + int(v-48)
		} else {
			return 0
		}
	}
	return num
}
