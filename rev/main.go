package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
)

func printContents(reader *os.File) {
	hasNewLine := true
	fileInfo, err := reader.Stat()
	if err == nil {
		if fileInfo.Size() > 0 {
			reader.Seek(-1, io.SeekEnd)
			buffer := make([]byte, 1)
			reader.Read(buffer)
			if buffer[0] != '\n' {
				hasNewLine = false
			}
			reader.Seek(0, io.SeekStart)
		}
	}

	scanner := bufio.NewScanner(reader)
	previousLine := ""
	isFirstLine := true

	for scanner.Scan() {
		if isFirstLine {
			fmt.Print(previousLine)
			isFirstLine = false
		} else {
			fmt.Println(previousLine)
		}

		runes := []rune(scanner.Text())
		slices.Reverse(runes)
		previousLine = string(runes)
	}

	if !isFirstLine {
		if hasNewLine {
			fmt.Println(previousLine)
		} else {
			fmt.Print(previousLine)
		}
	}
}

func main() {
	isErr := false
	cmdLineArgs := os.Args[1:]

	if len(cmdLineArgs) == 0 {
		cmdLineArgs = []string{"-"}
	}

	for _, cmdLineArg := range cmdLineArgs {
		if cmdLineArg == "-" {
			printContents(os.Stdin)
			continue
		}

		fd, err := os.Open(cmdLineArg)
		if err != nil {
			pathError := err.(*os.PathError).Err.Error()
			fmt.Fprintf(os.Stderr, "rev: cannot open %s: %v\n", cmdLineArg, pathError)
			isErr = true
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
