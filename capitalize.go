package piscine



func Capitalize(s string) string {
	p := []rune(s)
	for i := range s {
		if p[i] >= 'A' && p[i] <= 'Z' {
			p[i] += 32
		}
	}

	for i := range s {
		if (p[0] >= 'a' && p[0] <= 'z') || (p[i] >= 'a' && p[i] <= 'z') && ((p[i-1] == 32) || (p[i-1] >= 7 && p[i-1] <= 13) || (p[i-1] < 48)) || (p[i-1] >= 91 && p[i-1] <= 96) || (p[i-1] >= 123 && p[i-1] <= 127) || (p[i-1] >= 58 && p[i-1] <= 64){
			p[i] -= 32
		}
	}



	return string(p)


}




