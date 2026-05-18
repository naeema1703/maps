package main

import "fmt"

func main() {
	lines := []string{"hello123", "hi", "12345678", "abcdefgh"}
	result := countEightChar(lines)
	fmt.Println(result)
}
