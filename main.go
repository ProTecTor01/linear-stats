package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Usage: linear-stats <data-file>")
		return 2
	}

	file, err := os.Open(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "linear-stats: open %q: %v\n", args[0], err)
		return 1
	}
	defer file.Close()

	values, err := readValues(file)
	if err != nil {
		fmt.Fprintf(stderr, "linear-stats: %v\n", err)
		return 1
	}

	slope, intercept, correlation, err := statistics(values)
	if err != nil {
		fmt.Fprintf(stderr, "linear-stats: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "Linear Regression Line: y = %.6fx + %.6f\n", slope, intercept)
	fmt.Fprintf(stdout, "Pearson Correlation Coefficient: %.10f\n", correlation)
	return 0
}

func readValues(r io.Reader) ([]float64, error) {
	scanner := bufio.NewScanner(r)
	// Keep the scanner safe for ordinary inputs while allowing unusually long
	// numeric lines and making the limit explicit.
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	var values []float64
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			return nil, fmt.Errorf("line %d is empty", line)
		}

		value, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("line %d: %q is not a valid number", line, text)
		}
		values = append(values, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read data: %w", err)
	}

	return values, nil
}
