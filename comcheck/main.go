package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	arr := []string{"01", "galaxy", "galaxy 01"}

	for _, str := range args {
		for _, item := range arr {
			if str == item {
				fmt.Println("Alert!!!")
				break
			}
		}
	}
}
