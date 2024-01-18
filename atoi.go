package piscine

func Atoi(s string) int {
	// start with Atoi

	pos := 0
	hold := 0
	sign := 1

	if s[0] == '-' || s[0] == '+' {
		pos += 1
	}

	if s[0] == '-' && s[1] == '+' {
		pos += 1
	}

	if (s[0] == '-') || (s[0] == '-') {
		sign *= -1
	}

	for i := pos; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			hold = hold*10 + int(s[i]-48)
		} else {
          return 0
        }
	}

	return hold * sign
}
