package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	bytes := 0
	haserror := false
	for i, arg := range args {
		if i == 1 {
			for _, n := range arg {
				bytes = int(n - '0')
			}
		} else if i > 1 {
			file, err := os.Open(arg)
			if err != nil {
				os.Stdout.Write([]byte(err.Error()))
				haserror = true
				if i == len(args)-1 {
					fmt.Printf("\n")
				}
			}
			data := make([]byte, 500)
			n, _ := file.Read(data)
			if i > 2 && i < len(args)-1 {
				fmt.Printf("\n")
			}
			if err == nil {
				if i > 1 && i < len(args) {
					os.Stdout.Write([]byte("==> " + arg + " <==\n"))
				}
				os.Stdout.Write(data[n-bytes : n])
			}
			file.Close()
		}
	}
	if haserror {
		os.Exit(1)
	}
}
