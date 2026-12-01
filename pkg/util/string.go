package util

import (
	"slices"
	"strings"
)

func Lines(text string) []string {
	return strings.Split(text, "\n")
}

func Matrix(text string, colSeparator string) [][]string {
	var matrix [][]string
	rows := Lines(text)

	for i := range rows {
		cols := strings.Split(rows[i], colSeparator)
		matrix = append(matrix, make([]string, len(cols)))

		for j := range cols {
			matrix[i][j] = cols[j]
		}
	}

	return matrix
}

func ChunkString(value string, size int) []string {
	chunks := []string{}
	runeChunks := slices.Chunk([]rune(value), size)

	for chunk := range runeChunks {
		chunks = append(chunks, string(chunk))
	}

	return chunks
}
