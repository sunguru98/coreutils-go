package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

type Options struct {
	parent  bool
	verbose bool
	mode    os.FileMode
}

func createDir(folderName string, options *Options) error {
	if options.parent {
		err := os.MkdirAll(folderName, options.mode)
		if err != nil {
			return err
		}

		if options.verbose {
			fmt.Printf("mkdir: created directory '%s'\n", folderName)
		}
	} else {
		err := os.Mkdir(folderName, options.mode)
		if err != nil {
			return err
		}

		if options.verbose {
			fmt.Printf("mkdir: created directory '%s'\n", folderName)
		}
	}

	return nil
}

func main() {
	parent := flag.Bool("p", false, "Create parent folders")
	verbose := flag.Bool("v", false, "Include verbose logs")
	mode := flag.String("m", "0755", "Permissions for folder creation")
	flag.Parse()

	parsedMode, err := strconv.ParseUint(*mode, 8, 32)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mode: failed to parse mode: %v\n", err)
		os.Exit(1)
	}

	options := Options{
		parent:  *parent,
		verbose: *verbose,
		mode:    os.FileMode(parsedMode),
	}

	isErr := false
	folderNames := flag.Args()
	if len(folderNames) == 0 {
		fmt.Fprintf(os.Stderr, "mkdir: missing operand\n")
		os.Exit(1)
	}

	for _, folderName := range folderNames {
		err := createDir(folderName, &options)
		if err != nil {
			err := err.(*os.PathError).Err
			fmt.Fprintf(os.Stderr, "mkdir: cannot create directory '%s': %v\n", folderName, err)
			isErr = true
			continue
		}
	}

	if isErr {
		os.Exit(1)
	}

	os.Exit(0)
}
