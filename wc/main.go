package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"unicode"
)

func processWordCount(reader io.Reader) (int, int, int, error) {
	lines := 0
	words := 0
	inWord := false

	data, err := io.ReadAll(reader)
	if err != nil {
		return 0, 0, 0, err
	}

	for _, inputByte := range data {
		if inputByte == '\n' {
			lines++
		}

		if unicode.IsSpace(rune(inputByte)) {
			inWord = false
		} else {
			if !inWord {
				words++
			}
			inWord = true
		}
	}

	return lines, words, len(data), nil
}

func printContents(l, w, c bool, lines, words, bytes int, fileName string) {

	if l {
		fmt.Printf("%d\t", lines)
	}

	if w {
		fmt.Printf("%d\t", words)
	}

	if c {
		fmt.Printf("%d\t", bytes)
	}

	if fileName != "" {
		fmt.Printf("%s\n", fileName)
	} else if fileName == "total" {
		fmt.Printf("total\n")
	} else {
		fmt.Println()
	}
}

func main() {
	linesOnly := flag.Bool("l", false, "Print line count")
	wordsOnly := flag.Bool("w", false, "Print word count")
	bytesOnly := flag.Bool("c", false, "Print byte count")
	flag.Parse()

	if !*linesOnly && !*wordsOnly && !*bytesOnly {
		*linesOnly, *wordsOnly, *bytesOnly = true, true, true
	}

	cmdLineArgs := flag.Args()
	if len(cmdLineArgs) == 0 {
		cmdLineArgs = []string{"-"}
	}

	totalLines := 0
	totalWords := 0
	totalBytes := 0
	isErr := false

	for _, cmdLineArg := range cmdLineArgs {
		if cmdLineArg == "-" {
			lines, words, bytes, err := processWordCount(os.Stdin)
			if err != nil {
				fmt.Fprintf(os.Stderr, "wc: %v\n", err)
				isErr = true
				continue
			}

			totalLines += lines
			totalWords += words
			totalBytes += bytes

			printContents(*linesOnly, *wordsOnly, *bytesOnly, lines, words, bytes, "")
			continue
		}

		fd, err := os.Open(cmdLineArg)
		if err != nil {
			pathError := err.(*os.PathError).Err.Error()
			pathError = string(unicode.ToUpper(rune(pathError[0]))) + pathError[1:]
			fmt.Fprintf(os.Stderr, "wc: cannot open %s for reading: %s\n", cmdLineArg, pathError)

			isErr = true
			continue
		}

		lines, words, bytes, err := processWordCount(fd)
		if err != nil {
			printContents(*linesOnly, *wordsOnly, *bytesOnly, lines, words, bytes, cmdLineArg)
			fmt.Fprintf(os.Stderr, "wc: %v\n", err)
			fd.Close()
			isErr = true
			continue
		}

		totalLines += lines
		totalWords += words
		totalBytes += bytes

		printContents(*linesOnly, *wordsOnly, *bytesOnly, lines, words, bytes, cmdLineArg)
		fd.Close()
	}

	if len(cmdLineArgs) > 1 {
		printContents(*linesOnly, *wordsOnly, *bytesOnly, totalLines, totalWords, totalBytes, "total")
	}

	if isErr {
		os.Exit(1)
	}

	os.Exit(0)
}
