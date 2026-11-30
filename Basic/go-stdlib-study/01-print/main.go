package main

import "fmt"

func main() {
	item := "Notebook"
	quantity := 3
	price := 1200

	fmt.Println(item)
	fmt.Printf("%d × %d = %d MMK\n", quantity, price, quantity*price)
}
