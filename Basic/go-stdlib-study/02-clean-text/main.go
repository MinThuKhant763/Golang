package main

import (
	"fmt"
	"strings"
)

func main() {
	raw := "  Mandalay   Coffee Shop  "
	words := strings.Fields(raw)
	name := strings.Join(words, "-")
	fmt.Printf("Before: %q\nAfter:  %q\n", raw, name)
}
