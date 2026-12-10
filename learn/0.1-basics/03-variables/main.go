package main

import "fmt"

// Constants are fixed at compile time and cannot be changed
const maxQuantity = 1000000
const defaultLocation = "main"

func main() {
	// Full form: var name type = value
	var sku string = "RING-0001-16"

	// Type is inferred from the value
	var location = defaultLocation

	// Short declaration: works only inside functions
	quantity := 4
	price := 129.99
	inStock := quantity > 0

	fmt.Println(sku, location, quantity, price, inStock)
	fmt.Printf("%T %T %T %T\n", sku, quantity, price, inStock)

	// Zero values: variables declared without a value
	var emptySku string
	var zeroQty int
	var zeroPrice float64
	var flag bool
	fmt.Printf("%q %d %v %v\n", emptySku, zeroQty, zeroPrice, flag)

	// Reassignment uses = (not :=)
	quantity = 10

	// Explicit type conversion
	total := float64(quantity) * price
	fmt.Printf("total: %.2f\n", total)

	rounded := int(total)
	fmt.Println("rounded down:", rounded)

	fmt.Println("max allowed:", maxQuantity)
}
