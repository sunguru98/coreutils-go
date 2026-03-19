package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

func processContents(r io.Reader, caseIns, count bool) {
	previousLine := ""
	firstInstance := ""
	counter := 1

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		text := scanner.Text()
		currentLine := text
		if caseIns {
			currentLine = strings.ToLower(currentLine)
		}

		if !count {
			if currentLine != previousLine {
				fmt.Println(text)
			}
		} else {
			if firstInstance == "" {
				firstInstance = text
			}

			if currentLine == previousLine {
				counter++
			} else if previousLine != "" {
				fmt.Printf("%7d %s\n", counter, firstInstance)
				counter = 1
				firstInstance = ""
			}
		}

		previousLine = currentLine
	}

	if count {
		fmt.Printf("%7d %s\n", counter, previousLine)
	}
}

func main() {
	caseInsenstive := flag.Bool("i", false, "Case insensitive comparison")
	requireCount := flag.Bool("c", false, "Require count")
	flag.Parse()

	isErr := false
	cmdLineArgs := flag.Args()

	if len(cmdLineArgs) == 0 {
		cmdLineArgs = []string{"-"}
	}

	for _, arg := range cmdLineArgs {

		if arg == "-" {
			processContents(os.Stdin, *caseInsenstive, *requireCount)
			continue
		}

		fd, err := os.Open(arg)
		if err != nil {
			pathError := err.(*os.PathError).Err.Error()
			pathError = string(unicode.ToUpper(rune(pathError[0]))) + pathError[1:]
			isErr = true
			fmt.Fprintf(os.Stderr, "uniq: cannot open file %s: %s", arg, pathError)
			continue
		}

		processContents(fd, *caseInsenstive, *requireCount)
		fd.Close()
	}

	if isErr {
		os.Exit(1)
	}

	os.Exit(0)
}
