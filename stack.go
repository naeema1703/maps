package main

func StackTwo(top []string, bottom []string) []string {
	result := make([]string, len(top)+len(bottom))
	if len(result) == 0 {
		return []string{}
	}

	result = append(top, bottom...)
	return result
}
