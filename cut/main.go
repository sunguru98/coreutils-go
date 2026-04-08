package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

type Range struct {
	from, to int
}

type Options struct {
	customDelim              string
	shouldSuppress, byteMode bool
}

func parseRanges(rangeStr string) []Range {
	ranges := make([]Range, 0)

	rangeStrSlice := strings.SplitSeq(rangeStr, ",")
	for r := range rangeStrSlice {
		if !strings.Contains(r, "-") && len(r) >= 1 {
			val, err := strconv.Atoi(r)
			if err != nil {
				continue
			}

			ranges = append(ranges, Range{from: val, to: val})
			continue
		}

		if strings.Contains(r, "-") {
			miniRange := strings.Split(r, "-")
			var rng Range

			if len(miniRange) == 2 {
				if miniRange[0] == "" {
					rng.from = 1
					val2, err := strconv.Atoi(miniRange[1])
					if err != nil {
						continue
					}

					rng.to = val2
				} else if miniRange[1] == "" {
					rng.to = math.MaxInt
					val1, err := strconv.Atoi(miniRange[0])
					if err != nil {
						continue
					}

					rng.from = val1
				} else {
					val1, err := strconv.Atoi(miniRange[0])
					if err != nil {
						continue
					}
					val2, err := strconv.Atoi(miniRange[1])
					if err != nil {
						continue
					}

					rng.from = val1
					rng.to = val2
				}
				ranges = append(ranges, rng)
			}
		}
	}

	return ranges
}

func processContents(reader io.Reader, ranges []Range, options Options) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()

		if options.byteMode {
			bytes := []byte(line)
			filteredPhrases := []byte{}

			for _, r := range ranges {
				for start := r.from; start <= r.to; start++ {
					idx := start - 1
					if idx >= len(bytes) {
						break
					}
					filteredPhrases = append(filteredPhrases, bytes[idx])
				}
			}

			filteredString := string(filteredPhrases)
			if filteredString != "" {
				fmt.Println(filteredString)
			}

			continue
		}

		phrases := strings.Split(line, options.customDelim)

		if len(phrases) == 0 {
			continue
		}

		if len(phrases) == 1 {
			if options.shouldSuppress {
				continue
			}

			fmt.Println(phrases[0])
			continue
		}

		filteredPhrases := []string{}
		for _, r := range ranges {
			for start := r.from; start <= r.to; start++ {
				idx := start - 1
				if idx >= len(phrases) {
					break
				}
				filteredPhrases = append(filteredPhrases, phrases[idx])
			}
		}

		fmt.Println(strings.Join(filteredPhrases, options.customDelim))
	}
}

func main() {
	selectField := flag.String("f", "", "Select fields")
	byteSelectField := flag.String("b", "", "Enable byte splitting")
	customDelim := flag.String("d", "\t", "Custom delimiter")
	shouldSupress := flag.Bool("s", false, "Suppress lines without delimitter")
	flag.Parse()

	if *selectField == "" && *byteSelectField == "" {
		fmt.Fprintf(os.Stderr, "cut: must select either -b or -f\n")
		os.Exit(1)
	}

	if *byteSelectField != "" && *selectField != "" {
		fmt.Fprintf(os.Stderr, "cut: cannot have both -b and -f\n")
		os.Exit(1)
	}

	if *byteSelectField != "" && (*customDelim != "" || *shouldSupress) {
		if *customDelim != "\t" || *shouldSupress {
			fmt.Fprintf(os.Stderr, "cut: cannot have either -d or -s when -b is active\n")
			os.Exit(1)
		}
	}

	files := flag.Args()
	if len(files) == 0 {
		files = []string{"-"}
	}

	finalField := ""
	if *selectField != "" {
		finalField = *selectField
	} else {
		finalField = *byteSelectField
	}

	isErr := false
	ranges := parseRanges(finalField)
	options := Options{
		customDelim:    *customDelim,
		shouldSuppress: *shouldSupress,
	}
	if *byteSelectField != "" {
		options.byteMode = true
	}

	for _, file := range files {
		if file == "-" {
			processContents(os.Stdin, ranges, options)
			continue
		}

		fd, err := os.Open(file)
		if err != nil {
			pathError := err.(*os.PathError).Err
			fmt.Fprintf(os.Stderr, "cut: failed to open '%s': %v\n", file, pathError)
			isErr = true
			continue
		}

		processContents(fd, ranges, options)

		fd.Close()
	}

	if isErr {
		os.Exit(1)
	}
}
