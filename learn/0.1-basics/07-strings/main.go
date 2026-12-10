package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	// TrimSpace removes spaces, tabs and newlines at both ends
	raw := " RING-0001-16,4,main \n"
	line := strings.TrimSpace(raw)
	fmt.Printf("%q\n", line)

	// Split returns a slice of strings (slices are covered in step 0.2)
	parts := strings.Split(line, ",")
	fmt.Println("fields:", len(parts))
	fmt.Println("sku:", parts[0])
	fmt.Println("quantity text:", parts[1])
	fmt.Println("location:", parts[2])

	// Atoi converts a string to int and returns an error if it fails
	qty, err := strconv.Atoi(parts[1])
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("quantity + 1 =", qty+1)
	}

	// A failed conversion
	_, err = strconv.Atoi("four")
	if err != nil {
		fmt.Println("error:", err)
	}

	// Itoa does the opposite: int to string
	label := "qty-" + strconv.Itoa(qty)
	fmt.Println(label)

	// Split on a line with a missing field
	broken := strings.Split("RING-0002-17,5", ",")
	fmt.Println("broken fields:", len(broken))

	// A few other useful helpers
	fmt.Println(strings.ToUpper("main"))
	fmt.Println(strings.Contains(line, "RING"))
	fmt.Println(strings.HasPrefix(line, "RING-"))
}
