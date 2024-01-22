package main

import "fmt"

func TrimAtoi(s string) int {
	// start with Atoi

	hold := 0
	sign := 0
	count := 0

	if s == "" {
		return 0
	}
	for i := range s {
		if 
		
		if (s[i] == '-') && (count == 0) {
			sign++
		}
	}



	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9'  {
			
			if sign%2 == 0 {
				hold = hold*10 + int(s[i]-48)
			} else {
				hold = hold*10 - int(s[i]-48)
			}
			count++
		}
		
	}

	return hold
}

func main() {
	fmt.Println(TrimAtoi("12345"))
	fmt.Println(TrimAtoi("str123ing45"))
	fmt.Println(TrimAtoi("012 345"))
	fmt.Println(TrimAtoi("Hello World!"))
	fmt.Println(TrimAtoi("sd+x1fa2W3s4"))
	fmt.Println(TrimAtoi("sd-x1fa2W3s4"))
	fmt.Println(TrimAtoi("sdx1-fa2W3s4"))
	fmt.Println(TrimAtoi("sdx1+fa2W3s4"))
}
