package piscine

func TrimAtoi(s string) int {
	// start with Atoi

	hold := 0
	sign := 0
	count := 0

	if s == "" {
		return 0
	}

	/*for i := range s {
		if (s[i] == '-') && (count == 0) {
			sign++
		}
	}*/

	for i := 0; i < len(s); i++ {
		if (s[i] == '-') && (count == 0) {
			sign++
		}
		if s[i] >= '0' && s[i] <= '9' {

			if sign%2 == 0 {
				hold = hold*10 + int(s[i]-48)
			} else {
				hold = hold*10 - int(s[i]-48)
			}
			count++
		}
	}

	return hold
}
