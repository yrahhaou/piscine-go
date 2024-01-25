package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	arr := []string{"01", "galaxy", "galaxy 01"}
	inArgs := false
	for _, str := range args {
		for _, item := range arr {
			if str == item {
				inArgs = true
				break
			}
		}
		if inArgs {
			fmt.Println("Alert!!!")
			break
		}
	}
}
