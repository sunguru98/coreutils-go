package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

func printContents(fileContents *os.File, numberOfLines int) {
	scanner := bufio.NewScanner(fileContents)
	lineCounter := 0
	for scanner.Scan() {
		if lineCounter == numberOfLines {
			break
		}

		line := scanner.Text()
		fmt.Println(line)
		lineCounter++
	}
}

func main() {
	numberOfLines := flag.Int("n", 10, "Number of lines to display")
	flag.Parse()

	cmdLineArgs := flag.Args()
	if len(cmdLineArgs) == 0 {
		cmdLineArgs = []string{"-"}
	}

	isErr := false
	for fileIndex, fileName := range cmdLineArgs {
		if len(cmdLineArgs) > 1 {
			if fileIndex > 0 {
				fmt.Println()
			}

			if fileName == "-" {
				fmt.Println("==> standard input <==")
			} else {
				fmt.Printf("==> %s <==\n", fileName)
			}
		}

		if fileName == "-" {
			printContents(os.Stdin, *numberOfLines)
			continue
		}

		fileContents, err := os.Open(fileName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "head: cannot open %s: %v\n", fileName, err)
			isErr = true
			continue
		}

		printContents(fileContents, *numberOfLines)
		fileContents.Close()
	}

	if isErr {
		os.Exit(1)
	}

	os.Exit(0)
}
