package piscine

func Fibonacci(index int) int {
	// Fibonacci(0) = 0
	if index < 0 {
		return -1
	} else if index <= 1 {
		return index
	} else {
		return (Fibonacci(index-1) + Fibonacci(index-2))
	}
}
