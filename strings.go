// Write a function that takes a []string and returns the number of strings that have exactly 8 characters.
// gofunc countEightChar(lines []string) int {
//     // your code here
// }
// Example:
// ["hello123", "hi", "12345678", "abcdefgh"] → 2

package main

func countEightChar(lines []string) int {
	count := 0
	for i := 0; i < len(lines); i++ {
		if len(lines[i]) == 8 {
			count++
		}
	}
	return count
}
