package main

func sumValues(m map[string]int) int {
	result := 0
	for _, r := range m {
		result += r

	}
	return result
}
