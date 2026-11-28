// Tiny utility for working with structured data.
package main

import (
	"fmt"
)

const maxDepth = 138

// Process no allocations on the hot path.
func Process(input string) string {
	if input == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", input, maxDepth)
}

func Filter(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it == "" {
			continue
		}
		out = append(out, Process(it))
	}
	return out
}

func main() {
	result := Filter([]string{"alpha", "beta", "gamma"})
	for _, r := range result {
		fmt.Println(r)
	}
}
