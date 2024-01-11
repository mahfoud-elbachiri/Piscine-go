package piscine

func PrintStr(s string) {

	for i := 0; i < len(s); i++ {
		z01.PrintRune(rune(s[i]))
	}
}
