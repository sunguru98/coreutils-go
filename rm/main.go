package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

func removeFile(forceMode bool, file string) error {
	err := os.Remove(file)
	if err != nil {
		if forceMode && os.IsNotExist(err) {
			return nil
		}
		return err
	}

	return nil
}

func main() {
	isErr := false
	forceMode := flag.Bool("f", false, "Force remove")
	recursive := flag.Bool("r", false, "Recursive deletion")
	verbose := flag.Bool("v", false, "Verbose mode")
	emptyDir := flag.Bool("d", false, "Empty directories")

	flag.Parse()

	files := flag.Args()

	if len(files) == 0 {
		if *forceMode {
			os.Exit(0)
		}

		fmt.Fprintf(os.Stderr, "rm: missing operand\n")
		os.Exit(1)
	}

	for _, file := range files {
		fInfo, err := os.Stat(file)
		if err != nil {
			if *forceMode && os.IsNotExist(err) {
				continue
			}

			pathError := err.(*os.PathError).Err
			fmt.Fprintf(os.Stderr, "rm: cannot remove '%s': %v\n", file, pathError)
			isErr = true
			continue
		}

		if fInfo.IsDir() {
			if *recursive {
				paths := make([]string, 0)
				err := filepath.WalkDir(file, func(path string, d fs.DirEntry, err error) error {
					if err != nil {
						return err
					}

					paths = append(paths, path)
					return nil
				})

				if err != nil {
					fmt.Fprintf(os.Stderr, "rm: cannot remove '%s': %v\n", file, err)
					isErr = true
					continue
				}

				slices.Reverse(paths)
				for _, path := range paths {
					err = removeFile(*forceMode, path)
					if err != nil {
						pathError := err.(*os.PathError).Err
						fmt.Fprintf(os.Stderr, "rm: cannot remove '%s': %v\n", file, pathError)
						isErr = true
						continue
					}
					if *verbose {
						fmt.Printf("removed '%s'\n", path)
					}
				}

				continue
			}

			if *emptyDir {
				err = removeFile(*forceMode, file)
				if err != nil {
					pathError := err.(*os.PathError).Err
					fmt.Fprintf(os.Stderr, "rm: cannot remove '%s': %v\n", file, pathError)
					isErr = true
					continue
				}

				if *verbose {
					fmt.Printf("removed '%s'\n", file)
				}
				continue
			}

			fmt.Fprintf(os.Stderr, "rm: cannot remove '%s': Is a directory\n", file)
			isErr = true
			continue
		}

		err = removeFile(*forceMode, file)
		if err != nil {
			pathError := err.(*os.PathError).Err
			fmt.Fprintf(os.Stderr, "rm: cannot remove '%s': %v\n", file, pathError)
			isErr = true
			continue
		}

		if *verbose {
			fmt.Printf("removed '%s'\n", file)
		}
	}

	if isErr {
		os.Exit(1)
	}
}
