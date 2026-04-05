package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Options struct {
	shouldReverse, caseInsensitive, numericSort, unique *bool
}

func compareNum(l, r string) int {
	lNum, err := strconv.Atoi(l)
	if err != nil {
		lNum = 0
	}
	rNum, err := strconv.Atoi(r)
	if err != nil {
		rNum = 0
	}

	if lNum == rNum {
		return 0
	} else if lNum < rNum {
		return -1
	}

	return 1
}

func compare(l, r string, options Options) bool {
	var c int

	l = strings.TrimSpace(l)
	r = strings.TrimSpace(r)

	if *options.numericSort {
		c = compareNum(l, r)
	} else {
		if *options.caseInsensitive {
			l, r = strings.ToLower(l), strings.ToLower(r)
		}
		c = strings.Compare(l, r)
	}

	if *options.shouldReverse {
		// Descending order
		return c >= 0
	}

	// Ascending order
	return c <= 0
}

func merge(left, right []string, options Options) []string {
	// Start indices as 0
	leftIndex, rightIndex := 0, 0

	merged := []string{}

	// Loop till either arrays is empty
	for leftIndex < len(left) && rightIndex < len(right) {
		leftElement := left[leftIndex]
		rightElement := right[rightIndex]

		// If a < b || a == b
		if compare(leftElement, rightElement, options) {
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
func mSort(totalContents []string, options Options) []string {
	totalContentsLen := len(totalContents)
	// Base case (return singleton element or empty)
	if totalContentsLen == 0 || totalContentsLen == 1 {
		return totalContents
	}

	// Split into half
	splitPointer := totalContentsLen / 2
	left := mSort(totalContents[:splitPointer], options)
	right := mSort(totalContents[splitPointer:], options)

	// Return merged left and right
	return merge(left, right, options)
}

func isEqual(l, r string, options Options) bool {
	// Trim whitespace
	l = strings.TrimSpace(l)
	r = strings.TrimSpace(r)

	// If inputs are numbers, check numerically
	if *options.numericSort {
		return compareNum(l, r) == 0
	}

	// If -f is passed, consider strings as case-insensitive
	if *options.caseInsensitive {
		return strings.EqualFold(l, r)
	}

	// Else regular comparison
	return l == r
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
	caseInsensitive := flag.Bool("f", false, "Case insensitive sorting")
	numericSort := flag.Bool("n", false, "Enable numeric sorting")
	unique := flag.Bool("u", false, "Print unique strings")

	flag.Parse()

	options := Options{
		shouldReverse:   shouldReverse,
		caseInsensitive: caseInsensitive,
		numericSort:     numericSort,
		unique:          unique,
	}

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

	sortedTotalContents := mSort(totalContents, options)
	prevContent := ""
	for _, content := range sortedTotalContents {
		if *unique && isEqual(prevContent, content, options) {
			continue
		}

		fmt.Println(content)
		prevContent = content
	}

	if isErr {
		os.Exit(2)
	}
}
