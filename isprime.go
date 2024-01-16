package main

import "fmt"

func IsPrime(nb int) bool {
	x := 2

	if nb <= 1 {
		return false
	}

	for x = 2; x <= nb/2; x++ {

		if nb%x == 0 || nb == 1 {
		}
		return true
	}

	return false
}

func main() {
	l := IsPrime(1)
	fmt.Println(l)
}
