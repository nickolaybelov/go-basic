package main

import "fmt"

func main() {
	const USDtoEUR float32 = 0.8758
	const USDtoRUB float32 = 80.6477

	var EURtoRUB float32 = USDtoRUB / USDtoEUR

	fmt.Print("EUR to RUB is ", EURtoRUB, "\n")
}
