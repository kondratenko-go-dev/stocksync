package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// expectedFields is the number of comma-separated fields in a line
const expectedFields = 3

// parseLine parses a line like "RING-0001-16,4,main".
// It returns an error if the line is malformed.
func parseLine(line string) (string, int, string, error) {
	parts := strings.Split(strings.TrimSpace(line), ",")
	if len(parts) != expectedFields {
		return "", 0, "", fmt.Errorf("expected %d fields, got %d", expectedFields, len(parts))
	}

	sku := strings.TrimSpace(parts[0])
	if sku == "" {
		return "", 0, "", errors.New("sku is empty")
	}

	qtyText := strings.TrimSpace(parts[1])
	quantity, err := strconv.Atoi(qtyText)
	if err != nil {
		return "", 0, "", fmt.Errorf("invalid quantity %q: %w", qtyText, err)
	}
	if quantity < 0 {
		return "", 0, "", fmt.Errorf("quantity %d is negative", quantity)
	}

	location := strings.TrimSpace(parts[2])

	return sku, quantity, location, nil
}

// printResult parses one line and prints either the fields or the error
func printResult(line string) {
	sku, quantity, location, err := parseLine(line)
	if err != nil {
		fmt.Printf("FAIL %q -> %v\n", line, err)
		return
	}
	fmt.Printf("OK   %q -> sku=%s quantity=%d location=%s\n", line, sku, quantity, location)
}

func main() {
	// Valid lines
	printResult("RING-0001-16,4,main")
	printResult("  EARRING-0042,0,store-1  ")
	printResult("RING-0003-18, 12 ,main\r\n")

	// Broken lines
	printResult("RING-0004-16,4")
	printResult("RING-0005-16,4,main,extra")
	printResult(",4,main")
	printResult("RING-0006-16,four,main")
	printResult("RING-0007-16,-2,main")
	printResult("")
}
