package main

func MergeBanner(base map[rune][]string, priority map[rune][]string) map[rune][]string {
	result := make(map[rune][]string, len(base)+len(priority))
	for key, value := range base {
		copied := make([]string, len(value))
		copy(copied, value)
		result[key] = copied
	}
	for key, value := range priority {
		copied := make([]string, len(value))
		copy(copied, value)
		result[key] = copied
	}
	return result
}
