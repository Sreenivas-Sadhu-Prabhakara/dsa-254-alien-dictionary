package main

import (
	"fmt"
	"sort"
)

// AlienOrder reconstructs an alphabet from a lexically sorted word list:
// the first differing character between adjacent words is one precedence
// edge; topological sort assembles the alphabet. Returns "" when the input
// is contradictory (a cycle, or a word preceding its own prefix).
// Ties are broken alphabetically so the answer is deterministic.
func AlienOrder(words []string) string {
	adj := map[byte]map[byte]bool{}
	indegree := map[byte]int{}
	for _, w := range words {
		for i := 0; i < len(w); i++ {
			if adj[w[i]] == nil {
				adj[w[i]] = map[byte]bool{}
				indegree[w[i]] = 0
			}
		}
	}
	for i := 1; i < len(words); i++ {
		a, b := words[i-1], words[i]
		minLen := len(a)
		if len(b) < minLen {
			minLen = len(b)
		}
		j := 0
		for j < minLen && a[j] == b[j] {
			j++
		}
		if j == minLen {
			if len(a) > len(b) {
				return "" // "abc" before "ab": impossible in any alphabet
			}
			continue
		}
		if !adj[a[j]][b[j]] {
			adj[a[j]][b[j]] = true
			indegree[b[j]]++
		}
	}

	ready := []byte{}
	for ch, deg := range indegree {
		if deg == 0 {
			ready = append(ready, ch)
		}
	}
	out := []byte{}
	for len(ready) > 0 {
		sort.Slice(ready, func(i, j int) bool { return ready[i] < ready[j] })
		ch := ready[0]
		ready = ready[1:]
		out = append(out, ch)
		for next := range adj[ch] {
			indegree[next]--
			if indegree[next] == 0 {
				ready = append(ready, next)
			}
		}
	}
	if len(out) != len(indegree) {
		return "" // cycle: contradictory orderings
	}
	return string(out)
}

func main() {
	fmt.Println(AlienOrder([]string{"wrt", "wrf", "er", "ett", "rftt"}))
	fmt.Println(AlienOrder([]string{"z", "x", "z"}))
}
