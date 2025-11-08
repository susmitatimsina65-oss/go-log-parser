package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func filterLines(path, keyword string) []string {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return nil
	}
	defer f.Close()

	var matches []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, keyword) {
			matches = append(matches, line)
		}
	}
	return matches
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: go-log-parser <file> <keyword>")
		os.Exit(1)
	}
	for _, line := range filterLines(os.Args[1], os.Args[2]) {
		fmt.Println(line)
	}
}

func countOccurrences(path, keyword string) int {
	return len(filterLines(path, keyword))
}
