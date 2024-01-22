package piscine

func TrimAtoi(s string) int {
	// start with Atoi

	pos := 0
	hold := 0
	sign := 0

	if s == "" {
		return 0
	}
	for i := range s {
		if (s[i] == '-') && !((s[i-1]) == '1') {
			sign++
		}
	}

	/*if (s[0] == '-') || (s[0] == '+') {
		pos += 1
	}*/

	for i := pos; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			if sign%2 == 0 {
				hold = hold*10 + int(s[i]-48)
			} else {
				hold = hold*10 - int(s[i]-48)
			}
		}
	}

	return hold
}
