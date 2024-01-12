package piscine

func StrRev(s string) string {
	z := []byte(s)
	i := 0
	j := len(z) - 1

	for i = 0; i < j; i, j = i+1, j-1 {

		z[i], z[j] = z[j], z[i]

	}

	return string(z)
}
