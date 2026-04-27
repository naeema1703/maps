package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: go run . input.txt")
		return
	}
	input := os.Args[1]

	file, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("error")
		return
	}
	output := string(file)
	fmt.Println(output)
}
