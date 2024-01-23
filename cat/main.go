package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printtxt(str string) {
	for _, i := range str {
		z01.PrintRune(i)
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		for {
			data := make([]byte, 255)
			n, err := os.Stdin.Read(data)
			if err != nil {
				return
			}
			os.Stdout.Write(data[:n])
		}
	} else {
		for _, i := range args {
			file, err := os.Open(i)
			if err != nil {
				er := "ERROR: "
				printtxt(er)
				printtxt(string(err.Error()))
				z01.PrintRune('\n')
				os.Exit(1)
			}
			data := make([]byte, 1255)
			n, _ := file.Read(data)
			defer file.Close()
			os.Stdout.Write(data[:n])
		}
	}
}
