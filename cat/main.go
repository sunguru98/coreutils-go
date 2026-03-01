package main

import (
	"bufio"
	"fmt"
	"os"
)

func printContents(fd *os.File) {
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
	}
}

func main() {
	fileNames := os.Args[1:]
	isErr := false

	if len(fileNames) == 0 {
		fileNames = []string{"-"}
	}

	for _, fileName := range fileNames {
		if fileName == "-" {
			printContents(os.Stdin)
			continue
		}

		fd, err := os.Open(fileName)
		if err != nil {
			pathError := err.(*os.PathError).Err
			fmt.Fprintf(os.Stderr, "cat: %s: %v\n", fileName, pathError)
			isErr = true
			continue
		}

		fileInfo, err := fd.Stat()
		if err != nil {
			fmt.Fprintf(os.Stderr, "cat: %s: %v\n", fileName, err)
			isErr = true
			fd.Close()
			continue
		}

		if fileInfo.IsDir() {
			fmt.Fprintf(os.Stderr, "cat: %s: Is a directory\n", fileName)
			isErr = true
			fd.Close()
			continue
		}

		printContents(fd)
		fd.Close()
	}

	if isErr {
		os.Exit(1)
	}

	os.Exit(0)
}
