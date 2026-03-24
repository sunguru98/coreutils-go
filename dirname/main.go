package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Fprintf(os.Stderr, "dirname: missing operand\n")
		os.Exit(1)
	}

	filePaths := os.Args[1:]
	for _, filePath := range filePaths {
		filePath = strings.TrimRight(filePath, "/")
		if filePath == "" {
			fmt.Println("/")
			continue
		}
		fmt.Println(filepath.Dir(filePath))
	}

}
