package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	appendMode := flag.Bool("a", false, "Append mode")
	flag.Parse()
	files := flag.Args()
	isErr := false

	flags := os.O_RDWR | os.O_CREATE | os.O_TRUNC
	if *appendMode {
		flags = os.O_WRONLY | os.O_CREATE | os.O_APPEND
	}

	fds := make([]io.Writer, 0)
	fds = append(fds, os.Stdout)

	for _, file := range files {
		fd, err := os.OpenFile(file, flags, 0666)
		if err != nil {
			pathError := err.(*os.PathError).Err
			fmt.Fprintf(os.Stderr, "tee: %s: %v\n", file, pathError)
			isErr = true
			continue
		}
		fds = append(fds, fd)
	}

	writer := io.MultiWriter(fds...)
	_, err := io.Copy(writer, os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tee: failed to copy: %v\n", err)
		os.Exit(1)
	}

	for index, fd := range fds {
		if index == 0 {
			continue
		}

		fd.(*os.File).Close()
	}

	if isErr {
		os.Exit(1)
	}
}
