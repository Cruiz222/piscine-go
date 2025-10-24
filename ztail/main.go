package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "Usage: go run . -c <number> <file1> [file2...]")
		os.Exit(1)
	}

	
	if os.Args[1] != "-c" {
		fmt.Fprintln(os.Stderr, "Error: first argument must be -c")
		os.Exit(1)
	}

	
	byteCount, err := strconv.Atoi(os.Args[2])
	if err != nil || byteCount < 0 {
		fmt.Fprintln(os.Stderr, "Error: byte count must be a positive integer")
		os.Exit(1)
	}

	
	files := os.Args[3:]
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "Error: at least one file must be provided")
		os.Exit(1)
	}

	
	exitStatus := 0
	for i, filename := range files {
		
		if i > 0 {
			fmt.Println()
		}

		
		if len(files) > 1 {
			fmt.Printf("==> %s <==\n", filename)
		}

		
		content, err := os.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open %s: no such file or directory\n", filename)
			exitStatus = 1
			continue
		}

		
		if byteCount > len(content) {
			byteCount = len(content)
		}

		
		fmt.Print(string(content[len(content)-byteCount:]))
	}

	os.Exit(exitStatus)
}
