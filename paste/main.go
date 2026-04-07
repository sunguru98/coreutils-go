package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func joinWithDelimiter(lines, dc []string) string {
	dcIdx := 0
	storedLine := ""

	for index, line := range lines {
		d := dc[dcIdx]
		if index == len(lines)-1 {
			d = ""
		} else {
			dcIdx = (dcIdx + 1) % len(dc)
		}

		storedLine = storedLine + line + d
	}

	return storedLine
}

func processSerial(scanners []*bufio.Scanner, dc []string) {
	for _, scanner := range scanners {
		lines := make([]string, 0)

		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}

		fmt.Println(joinWithDelimiter(lines, dc))
	}
}

func processParallel(scanners []*bufio.Scanner, dc []string) {
	isContainingText := false
	for {
		lines := make([]string, 0)
		for _, scanner := range scanners {
			var text string
			if scanner.Scan() {
				isContainingText = true
				text = scanner.Text()
			}

			lines = append(lines, text)
		}

		if !isContainingText {
			break
		}

		fmt.Println(joinWithDelimiter(lines, dc))
		isContainingText = false
	}
}

func main() {
	delimitter := flag.String("d", "\t", "Custom delimitter")
	serialMode := flag.Bool("s", false, "Process Serial Mode")
	flag.Parse()

	dc := strings.Split(*delimitter, "")
	fileNames := flag.Args()
	if len(fileNames) == 0 {
		fileNames = []string{"-"}
	}

	isErr := false
	fileDescriptors := make([]*os.File, 0)

	for _, fileName := range fileNames {
		if fileName == "-" {
			fileDescriptors = append(fileDescriptors, os.Stdin)
			continue
		}

		fd, err := os.Open(fileName)
		if err != nil {
			pathError := err.(*os.PathError).Err
			fmt.Fprintf(os.Stderr, "paste: cannot open file '%s': %v\n", fileName, pathError)
			isErr = true
			continue
		}

		fileDescriptors = append(fileDescriptors, fd)
	}

	scanners := make([]*bufio.Scanner, 0)
	for _, fd := range fileDescriptors {
		scanners = append(scanners, bufio.NewScanner(fd))
	}

	if *serialMode {
		processSerial(scanners, dc)
	} else {
		processParallel(scanners, dc)
	}

	for _, fd := range fileDescriptors {
		if fd == os.Stdin {
			continue
		}

		fd.Close()
	}

	if isErr {
		os.Exit(1)
	}
}
