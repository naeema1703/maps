package main

import "strings"

func PadArtRows(rows []string, width int) []string {
	res := make([]string, len(rows))
	for i, line := range rows {
		if width == 0 || len(line) >= width {
			res[i] = line
			continue
		}

		padart := strings.Repeat(" ", width-len(line))
		res[i] = line + padart
	}
	return res
}
