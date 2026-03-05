package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"unicode"
)

func processLines(fd *os.File, nLines int) {
	scanner := bufio.NewScanner(fd)
	lines := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	if len(lines) < nLines {
		nLines = len(lines)
	}

	for _, line := range lines[len(lines)-nLines:] {
		fmt.Println(line)
	}
}

func main() {
	isErr := false

	numberOfLines := flag.Int("n", 10, "Number of lines to display")
	flag.Parse()

	cmdLineArgs := flag.Args()
	if len(cmdLineArgs) == 0 {
		cmdLineArgs = []string{"-"}
	}

	for index, fileName := range cmdLineArgs {
		if len(cmdLineArgs) > 1 {
			if index > 0 {
				fmt.Println()
			}

			if fileName == "-" {
				fmt.Println("==> standard input <==")
			} else {
				fmt.Printf("==> %s <==\n", fileName)
			}
		}

		nLines := *numberOfLines
		if fileName == "-" {
			processLines(os.Stdin, nLines)
			continue
		}

		fd, err := os.Open(fileName)
		if err != nil {
			pathError := err.(*os.PathError).Err
			pathErrorRunes := []rune(pathError.Error())
			pathErrorRunes[0] = unicode.ToUpper(pathErrorRunes[0])
			pathError = errors.New(string(pathErrorRunes))

			fmt.Fprintf(os.Stderr, "tail: cannot open '%s' for reading: %v\n", fileName, pathError)
			isErr = true
			continue
		}

		fileInfo, err := fd.Stat()
		if err != nil {
			fd.Close()
			continue
		}

		if fileInfo.IsDir() {
			fmt.Fprintf(os.Stderr, "tail: error reading '%s': Is a directory\n", fileName)
			isErr = true

			fd.Close()
			continue
		}

		processLines(fd, nLines)
		fd.Close()
	}

	if isErr {
		os.Exit(1)
	}

	os.Exit(0)
}
