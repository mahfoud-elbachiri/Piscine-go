package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}

	lenght := max - min

	s := make([]int, lenght)

	if min < max {
		for i := 0; i < lenght; i++ {
			s[i] = i + min
		}
	}

	// for i:= range s{
	//   s[i] = i+min
	// }

	return s
}
