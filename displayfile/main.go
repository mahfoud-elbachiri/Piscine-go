package piscine

import (
	"fmt"
	"os"
)

func main() {
	arg := os.Args[1:]

	if len(arg) == 0 {
		fmt.Println("File name missing")
		return
	}
	if len(arg) > 2 {
		fmt.Println("Too many arguments")
		return

	}

	file, err := os.Open("quest8.txt")
	if err != nil {
		fmt.Printf("err%v", err.Error())
		return
	}

	arr := make([]byte, 14)

	file.Read(arr)
	fmt.Println(string(arr))
	file.Close()
}
