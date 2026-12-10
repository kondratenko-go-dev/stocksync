package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("stocksync: packages demo")
	fmt.Println("Pi is", math.Pi)

	// Printf works like a template string with placeholders
	fmt.Printf("SKU %s has %d items\n", "RING-0001-16", 4)
	fmt.Printf("value: %v, type: %T\n", math.Sqrt(16), math.Sqrt(16))
}
