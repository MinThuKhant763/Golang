package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Item struct {
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	UnitPrice int    `json:"unit_price"`
}

func main() {
	data := []byte(`{"name":"Tea","quantity":3,"unit_price":800}`)
	var item Item
	if err := json.Unmarshal(data, &item); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s: %d MMK\n", item.Name, item.Quantity*item.UnitPrice)
}
