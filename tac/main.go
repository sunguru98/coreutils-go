package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"unicode"
)

func printContents(reader *os.File) {
	// Defaulting to true as os.stdin always ends with '\n'
	isNewLine := true
	stat, err := reader.Stat()
	if err == nil {
		// Check if file is not empty
		if stat.Size() > 0 {
			// Fetch last byte and check if it's '\n'
			reader.Seek(-1, io.SeekEnd)
			buffer := make([]byte, 1)
			reader.Read(buffer)
			if buffer[0] != '\n' {
				isNewLine = false
			}
			// Move cursor back to file start
			reader.Seek(0, io.SeekStart)
		}
	}

	lines := []string{}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	slices.Reverse(lines)
	for index, line := range lines {
		if index == len(lines)-1 && !isNewLine {
			fmt.Print(line)
			continue
		}

		fmt.Println(line)
	}
}

func main() {
	isErr := false
	cmdArgs := os.Args[1:]
	if len(cmdArgs) == 0 {
		cmdArgs = []string{"-"}
	}

	for _, cmdArg := range cmdArgs {
		if cmdArg == "-" {
			printContents(os.Stdin)
			continue
		}

		fd, err := os.Open(cmdArg)
		if err != nil {
			pathError := err.(*os.PathError).Err.Error()
			pathError = string(unicode.ToUpper(rune(pathError[0]))) + pathError[1:]

			fmt.Fprintf(os.Stderr, "tac: %s: %v\n", cmdArg, pathError)
			isErr = true
			continue
		}

		fileInfo, err := fd.Stat()
		if err != nil {
			fmt.Fprintf(os.Stderr, "tac: %s: %v\n", cmdArg, err)
			fd.Close()
			isErr = true
			continue
		}

		if fileInfo.IsDir() {
			fmt.Fprintf(os.Stderr, "tac: %s: Is a directory\n", cmdArg)
			fd.Close()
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
