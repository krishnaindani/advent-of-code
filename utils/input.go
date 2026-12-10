package utils

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	DataFile   = "data.txt"
	SampleFile = "sampleData.txt"
)

// InputFile registers and parses the -sample flag, then returns the sample
// file when it is set, otherwise the main data file. Call it once from main.
func InputFile() string {
	sample := flag.Bool("sample", false, "use sampleData.txt instead of data.txt")
	flag.Parse()
	if *sample {
		return SampleFile
	}
	return DataFile
}

// ReadLines reads the file at path and returns its lines.
func ReadLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func ReadMatrix(path string) ([][]string, error) {

	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}

	matrix := make([][]string, len(lines))
	for i, line := range lines {
		matrix[i] = strings.Split(line, "")
	}

	return matrix, nil
}

// ReadInts reads the file at path where each line is a single integer.
func ReadInts(path string) ([]int, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}

	ints := make([]int, 0, len(lines))
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("parse %q: %w", line, err)
		}
		ints = append(ints, n)
	}
	return ints, nil
}

func ReadString(path string) (string, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return "", err
	}

	return strings.Join(lines, "\n"), nil
}

func ReadStringsSplit(path string) ([]string, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(lines[0], ""), nil
}

func ReadMatrixByte(path string) ([][]byte, error) {

	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}

	matrix := make([][]byte, len(lines))
	for i, line := range lines {
		matrix[i] = []byte(line)
	}

	return matrix, nil
}
