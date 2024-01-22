package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("File name missing")
	} else if len(args) > 1 {
		fmt.Println("Too many arguments")
	} else {
		file, _ := os.Open(args[0])

		arr := make([]byte, 30)
		file.Read(arr)
		fmt.Println(string(arr))
		file.Close()
	}
}
