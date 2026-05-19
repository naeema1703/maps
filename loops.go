package main

import "fmt"

func charCount(s string) map[rune]int {
	result := make(map[rune]int)
	for _, char := range s {
		result[char] += 1
	}
	return result
}
func main() {
	res := charCount("hello")
	for char, count := range res {
		fmt.Printf("%c: %d\n", char, count)
	}
}
