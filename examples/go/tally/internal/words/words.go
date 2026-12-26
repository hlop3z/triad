// Package words is the logic. It knows nothing about files, flags or printing.
package words

import (
	"bufio"
	"cmp"
	"io"
	"slices"
	"strings"
)

type Count struct {
	Word string
	N    int
}

// Top returns the most common words, most frequent first.
func Top(r io.Reader, limit int) ([]Count, error) {
	index := make(map[string]int)
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		index[strings.ToLower(scanner.Text())]++
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	counts := make([]Count, 0, len(index))
	for word, n := range index {
		counts = append(counts, Count{word, n})
	}
	slices.SortFunc(counts, func(a, b Count) int {
		return cmp.Or(cmp.Compare(b.N, a.N), cmp.Compare(a.Word, b.Word))
	})
	return counts[:min(max(limit, 0), len(counts))], nil
}
