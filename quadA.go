package main

import (
		"github.com/01-edu/z01"
		
)
func QuadA(x,y int) {
		i := 0
		j := 0
	for j = 0; j < y; j++{
			for i = 0; i < x; i++{
					switch {
						case((i == 0 || i == x-1) && (j == 0 || j == y-1)):
							z01.PrintRune('o')
						case(i == 0 || i == x - 1):
							z01.PrintRune('|')
						case (j == 0 || j == y-1):
							z01.PrintRune('-')
						default: 
							z01.PrintRune(' ')
			}}
			z01.PrintRune('\n')
		
	}

}


func main(){
		QuadA(5,3)
}
