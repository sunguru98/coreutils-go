package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	physical := flag.Bool("P", true, "Physical Mode")
	logical := flag.Bool("L", false, "Logical Mode")
	flag.Parse()

	pwdVar := os.Getenv("PWD")
	if *logical && len(pwdVar) != 0 {
		fmt.Println(pwdVar)
		os.Exit(0)
	}

	if *physical {
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "pwd: cannot fetch working directory: %v\n", err)
			os.Exit(1)
		}

		physicalPath, err := filepath.EvalSymlinks(wd)
		if err != nil {
			fmt.Fprintf(os.Stderr, "pwd: Failed to fetch symlink: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(physicalPath)
		os.Exit(0)
	}
}
