package main

import (
	"fmt"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile(filename)

	if err != nil {
		return nil, fmt.Errorf("error while reading file")
	}

	replace := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(replace, "\n")

	bannermap := make(map[rune][]string)

	for ascii := 32; ascii <= 126; ascii++ {
		start := (ascii - 32) * 9
		end := start + 8
		if end > len(lines) {
			return nil, fmt.Errorf("invalid banner")
		}

		bannermap[rune(ascii)] = lines[start:end]
	}

	return bannermap, nil
}
