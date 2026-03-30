package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strings"
)

func execCommand(command string, options, words []string, shouldTrace bool) {
	if shouldTrace {
		output := strings.Join(append(options, words...), " ")
		fmt.Fprintf(os.Stderr, "%s %s\n", command, output)
	}

	cmd := exec.Command(command, append(options, words...)...)
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout

	err := cmd.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "xargs: failed to run command: %v\n", err)
		os.Exit(1)
	}
}

func main() {
	batchN := flag.Int("n", 0, "Number of args per execution")
	toNullByteDelimit := flag.Bool("0", false, "Null byte demlimitter")
	shouldTrace := flag.Bool("t", false, "Enable trace mode")

	flag.Parse()

	cmdLineArgs := flag.Args()
	command := "echo"
	options := []string{}

	if len(cmdLineArgs) > 0 {
		command = cmdLineArgs[0]
		options = cmdLineArgs[1:]
	}

	words := []string{}
	if *toNullByteDelimit {
		bytes, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to read stdin: %v\n", err)
		}
		words = strings.Split(string(bytes), string(
			'\x00'))
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Split(bufio.ScanWords)
		for scanner.Scan() {
			words = append(words, scanner.Text())
		}
	}

	if *batchN == 0 {
		execCommand(command, options, words, *shouldTrace)
		os.Exit(0)
	}

	batches := int(math.Ceil(float64(len(words)) / float64(*batchN)))
	for counter := range batches {
		start := counter * *batchN
		end := min(len(words), (counter*(*batchN))+*batchN)
		wordsSubset := words[start:end]

		execCommand(command, options, wordsSubset, *shouldTrace)
	}

}
