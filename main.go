package main

import "fmt"

func main() {
	result := map[string]int{"apple": 3, "banana": 5, "orange": 2}
	output := sumValues(result)
	fmt.Println(output)
}
