package piscine

func IterativeFactorial(nb int) int {
	
		i := 1
		a := 1
		if nb == 0 {
				return 1
				}
		if nb < 0 || nb >= 65{
			return 0
		}   i
		for i = 1; i <= nb; i++{
				
				a = a * i
	}

	
	return a
}
