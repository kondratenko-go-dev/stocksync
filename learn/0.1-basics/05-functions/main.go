package main

import "fmt"

// Parameters have the type after the name; the return type comes last
func add(a, b int) int {
	return a + b
}

// Consecutive parameters of the same type can share one type
func restockAmount(current, target int) int {
	if current >= target {
		return 0
	}
	return target - current
}

// Multiple return values
func splitStock(total, stores int) (int, int) {
	perStore := total / stores
	left := total % stores
	return perStore, left
}

// Named results start with zero values and are returned by a bare return
func stockStatus(quantity int) (label string, ok bool) {
	if quantity < 0 {
		return // label = "", ok = false
	}
	label = "in stock"
	if quantity == 0 {
		label = "out of stock"
	}
	ok = true
	return
}

func main() {
	fmt.Println("add:", add(2, 3))
	fmt.Println("restock:", restockAmount(3, 10))

	perStore, left := splitStock(10, 3)
	fmt.Println("per store:", perStore, "left:", left)

	// Use _ to ignore a value you do not need
	onlyPerStore, _ := splitStock(20, 6)
	fmt.Println("only per store:", onlyPerStore)

	label, ok := stockStatus(0)
	fmt.Println(label, ok)

	label, ok = stockStatus(-5)
	fmt.Printf("%q %v\n", label, ok)
}
