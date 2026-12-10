package main

import "fmt"

func main() {
	quantity := 3

	// Basic if / else if / else
	if quantity == 0 {
		fmt.Println("out of stock")
	} else if quantity < 5 {
		fmt.Println("low stock")
	} else {
		fmt.Println("in stock")
	}

	// if with a short statement: remaining exists only inside this if/else
	if remaining := 10 - quantity; remaining > 5 {
		fmt.Println("need to restock:", remaining)
	}

	// Classic for, like in JS
	for i := 0; i < 3; i++ {
		fmt.Println("classic loop, i =", i)
	}

	// for as while
	stock := 5
	for stock > 0 {
		stock -= 2
	}

	fmt.Println("stock after loop:", stock)

	// Infinite loop with continue and break
	attempt := 0
	for {
		attempt++
		if attempt == 2 {
			continue
		}
		fmt.Println("attempt:", attempt)
		if attempt >= 4 {
			break
		}
	}

	// range over an integer (Go 1.22+)
	for i := range 3 {
		fmt.Println("range loop, i =", i)
	}

	// switch: no break needed, cases do not fall through
	location := "main"
	switch location {
	case "main":
		fmt.Println("main warehouse")
	case "store-1", "store-2":
		fmt.Println("retail store")
	default:
		fmt.Println("unknown location")
	}

	// switch without a condition: a cleaner if-else chain
	switch {
	case quantity < 0:
		fmt.Println("invalid quantity")
	case quantity == 0:
		fmt.Println("zero")
	default:
		fmt.Println("positive")
	}
}
