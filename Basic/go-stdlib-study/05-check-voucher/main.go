package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
)

type Item struct {
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	UnitPrice int    `json:"unit_price"`
}

type Voucher struct {
	Items        []Item `json:"items"`
	PrintedTotal int    `json:"printed_total"`
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./05-check-voucher <voucher.json>")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var voucher Voucher
	if err := json.Unmarshal(data, &voucher); err != nil {
		log.Fatal(err)
	}

	total := 0
	for _, item := range voucher.Items {
		lineTotal := item.Quantity * item.UnitPrice
		fmt.Printf("%s: %d MMK\n", item.Name, lineTotal)
		total += lineTotal
	}
	fmt.Printf("Calculated: %d MMK\nPrinted: %d MMK\n", total, voucher.PrintedTotal)
	if total == voucher.PrintedTotal {
		fmt.Println("MATCH")
	} else {
		fmt.Println("MISMATCH")
		diff := total - voucher.PrintedTotal
		result := uint(math.Abs(float64(diff)))
		fmt.Println("Difference:", result)
	}
}
