package main

import (
	"errors"
	"fmt"
)

// Error messages start with a lowercase letter and have no trailing period
func checkQuantity(quantity int) error {
	if quantity < 0 {
		return errors.New("quantity must not be negative")
	}
	return nil
}

// The common Go pattern: (result, error)
func perStore(total, stores int) (int, error) {
	if stores <= 0 {
		return 0, fmt.Errorf("invalid number of stores: %d", stores)
	}
	return total / stores, nil
}

func restock(current, target int) (int, error) {
	if err := checkQuantity(current); err != nil {
		// Add context and wrap the original error with %w
		return 0, fmt.Errorf("restock: %w", err)
	}
	if target < current {
		return 0, fmt.Errorf("target %d is less than current %d", target, current)
	}
	return target - current, nil
}

func main() {
	n, err := perStore(10, 2)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("per store:", n)
	}

	n, err = perStore(10, 0)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("per store:", n)
	}

	amount, err := restock(3, 10)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("restock amount:", amount)
	}

	amount, err = restock(-3, 10)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("restock amount:", amount)
	}

	amount, err = restock(5, 2)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("restock amount:", amount)
	}
}
