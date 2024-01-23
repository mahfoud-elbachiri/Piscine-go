package piscine

func Join(strs []string, sep string) string {
	s := ""
	l := len(strs)
	for i := range strs {

		s += strs[i]

		if strs[i] != strs[l-1] {
			s += sep
		}
	}
	return s
}
