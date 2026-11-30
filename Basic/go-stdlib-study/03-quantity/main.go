package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	for _, raw := range []string{" 3 ", "3 pcs", "0"} {
		quantity, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			fmt.Printf("%q → enter a whole number\n", raw)
			continue
		}
		if quantity <= 0 {
			fmt.Printf("%q → quantity must be positive\n", raw)
			continue
		}
		fmt.Printf("%d × 1200 = %d MMK\n", quantity, quantity*1200)
	}
}
