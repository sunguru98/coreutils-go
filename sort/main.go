package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func compare(l, r string, shouldReverse bool) bool {
	c := strings.Compare(l, r)
	if shouldReverse {
		// Descending order
		return c >= 0
	}

	// Ascending order
	return c <= 0
}

func merge(left, right []string, shouldReverse bool) []string {
	// Start indices as 0
	leftIndex, rightIndex := 0, 0

	merged := []string{}

	// Loop till either arrays is empty
	for leftIndex < len(left) && rightIndex < len(right) {
		leftElement := left[leftIndex]
		rightElement := right[rightIndex]

		// If a < b || a == b
		if compare(leftElement, rightElement, shouldReverse) {
			merged = append(merged, leftElement)
			leftIndex++
			continue
		}

		merged = append(merged, rightElement)
		rightIndex++
	}

	// Refilling other array's elements once either is empty
	if leftIndex >= len(left) {
		merged = append(merged, right[rightIndex:]...)
	} else {
		merged = append(merged, left[leftIndex:]...)
	}

	return merged
}

// MERGE SORT
func mSort(totalContents []string, shouldReverse bool) []string {
	totalContentsLen := len(totalContents)
	// Base case (return singleton element or empty)
	if totalContentsLen == 0 || totalContentsLen == 1 {
		return totalContents
	}

	// Split into half
	splitPointer := totalContentsLen / 2
	left := mSort(totalContents[:splitPointer], shouldReverse)
	right := mSort(totalContents[splitPointer:], shouldReverse)

	// Return merged left and right
	return merge(left, right, shouldReverse)
}

func processContents(reader io.Reader) []string {
	contents := make([]string, 0)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		contents = append(contents, line)
	}

	return contents
}

func main() {
	isErr := false
	totalContents := []string{}
	shouldReverse := flag.Bool("r", false, "Sort in reverse order")
	flag.Parse()

	cmdLineArgs := flag.Args()
	if len(cmdLineArgs) == 0 {
		cmdLineArgs = []string{"-"}
	}

	for _, arg := range cmdLineArgs {
		if arg == "-" {
			contents := processContents(os.Stdin)
			totalContents = append(totalContents, contents...)
			continue
		}

		fd, err := os.Open(arg)
		if err != nil {
			pathError := err.(*os.PathError).Err
			fmt.Fprintf(os.Stderr, "sort: failed to open %s: %v\n", arg, pathError)
			isErr = true
			continue
		}

		totalContents = append(totalContents, processContents(fd)...)
		fd.Close()
	}

	sortedTotalContents := mSort(totalContents, *shouldReverse)
	for _, content := range sortedTotalContents {
		fmt.Println(content)
	}

	if isErr {
		os.Exit(2)
	}
}
