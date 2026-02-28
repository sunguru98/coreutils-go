package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	arguments := os.Args[1:]
	if len(arguments) == 0 {
		fmt.Println()
		return
	}

	if arguments[0] == "-n" {
		argumentString := strings.Join(arguments[1:], " ")
		fmt.Print(argumentString)
		return
	}

	argumentString := strings.Join(arguments, " ")
	fmt.Println(argumentString)
}
