package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func modifyText(byteArray []byte) []byte {
	byteArrayLen := len(byteArray)
	requiredToModify := false

	if byteArrayLen != 3 {
		fmt.Fprintf(os.Stderr, "tr: invalid operand %s\n", string(byteArray))
		os.Exit(1)
	}

	for index, b := range byteArray {
		if b == '-' && index == 1 {
			requiredToModify = true
			break
		}
	}

	if !requiredToModify {
		return byteArray
	}

	if byteArray[byteArrayLen-1] < byteArray[0] {
		return byteArray
	}

	if byteArray[byteArrayLen-1]-byteArray[0] == 0 {
		return []byte{byteArray[0]}
	}

	newByteArray := []byte{}
	newByteArray = append(newByteArray, byteArray[0])
	requiredLength := (byteArray[byteArrayLen-1] - byteArray[0]) - 1

	for index := byte(1); index <= requiredLength; index++ {
		newByteArray = append(newByteArray, byteArray[0]+index)
	}

	newByteArray = append(newByteArray, byteArray[byteArrayLen-1])
	return newByteArray
}

func buildMapping(cmdLineArgs []string, flag bool) map[byte]byte {
	mapping := make(map[byte]byte)

	keys := []byte(cmdLineArgs[0])
	keys = modifyText(keys)

	if flag {
		for _, key := range keys {
			mapping[key] = byte(0)
		}
		return mapping
	}

	values := []byte(cmdLineArgs[1])
	values = modifyText(values)

	for index, key := range keys[:len(values)] {
		mapping[key] = values[index]
	}

	return mapping
}

func processContents(isErr *bool, shouldDelete, shouldReplace, shouldSqueeze bool, mapping map[byte]byte) {
	buffer := make([]byte, 100)
	previousByte := byte(0)

	for {
		n, err := os.Stdin.Read(buffer)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			*isErr = true
			fmt.Fprintf(os.Stderr, "tr: error reading: %v\n", err)
			continue
		}

		subBuffer := buffer[:n]

		for _, b := range subBuffer {
			replaceByte, exists := mapping[b]
			if exists {
				if shouldReplace {
					os.Stdout.Write([]byte{replaceByte})
					continue
				}

				if shouldDelete {
					continue
				}

				if shouldSqueeze {
					if previousByte == b {
						continue
					}
					os.Stdout.Write([]byte{b})
					previousByte = b
					continue
				}
			}

			os.Stdout.Write([]byte{b})
		}
	}
}

func main() {
	isErr := false
	shouldDelete := flag.Bool("d", false, "Should delete")
	shouldSqueeze := flag.Bool("s", false, "Should squeeze")
	flag.Parse()

	shouldReplace := (!*shouldSqueeze && !*shouldDelete)

	cmdLineArgs := flag.Args()
	if len(cmdLineArgs) == 0 {
		fmt.Fprintf(os.Stderr, "tr: missing operand\n")
		os.Exit(1)
	}

	if shouldReplace && len(cmdLineArgs) == 1 {
		fmt.Fprintf(os.Stderr, "tr: missing operand after %s\n", cmdLineArgs[0])
		os.Exit(1)
	}

	mapping := buildMapping(cmdLineArgs, *shouldDelete || *shouldSqueeze)
	processContents(&isErr, *shouldDelete, shouldReplace, *shouldSqueeze, mapping)

	if isErr {
		os.Exit(1)
	}

	os.Exit(0)
}
