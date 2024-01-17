package piscine

func IsAlpha(s string) bool {
	for _, v := range s {
		if (v < 48) || (v > 57 && v < 65) || (v > 91 && v < 97) || (v > 122) {
			return false
		}
	}
	return true
}
