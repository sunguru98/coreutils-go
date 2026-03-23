package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func processSuffix(base, suffix string) string {
	trimmedSuffix := strings.TrimSuffix(base, suffix)
	if len(trimmedSuffix) != 0 {
		return trimmedSuffix
	}

	return base
}

func main() {
	all := flag.Bool("a", false, "Process multiple files")
	suffixAll := flag.Bool("s", false, "Strip suffix for multiple files")
	flag.Parse()

	cmdLineArgs := flag.Args()

	if !*all && !*suffixAll {
		filePath := cmdLineArgs[0]
		base := filepath.Base(filePath)
		if len(cmdLineArgs) == 2 && cmdLineArgs[1] != "" {
			fmt.Println(processSuffix(base, cmdLineArgs[1]))
		} else {
			fmt.Println(base)
		}

		os.Exit(0)
	}

	var suffix string
	if *suffixAll {
		suffix = cmdLineArgs[0]
		cmdLineArgs = cmdLineArgs[1:]
	}

	for _, fp := range cmdLineArgs {
		base := filepath.Base(fp)
		if *suffixAll {
			fmt.Println(processSuffix(base, suffix))
			continue
		}

		fmt.Println(base)
	}
}
