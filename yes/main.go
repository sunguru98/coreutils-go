package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	cmdLineArgs := os.Args[1:]
	if len(cmdLineArgs) == 0 {
		cmdLineArgs = []string{"y"}
	}

	line := strings.Join(cmdLineArgs, " ")
	for {
		fmt.Println(line)
	}
}
