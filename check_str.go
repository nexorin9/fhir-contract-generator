package main

import "fmt"

func main() {
	input := "apostrophe's"
	fmt.Println("String:", input)
	fmt.Println("Length:", len(input))
	for i, r := range []rune(input) {
		fmt.Printf("  [%d] %c (rune=%d)\n", i, r, r)
	}
}