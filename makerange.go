package piscine

func MakeRange(min, max int) []int {
	lenght := max - min

	s := make([]int, lenght)

	for i := 0; i < lenght; i++ {
		s[i] = i + min
	}

	// for i:= range s{
	//   s[i] = i+min
	// }

	return s
}
