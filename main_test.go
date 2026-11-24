package main

import "testing"

func TestAlienOrder(t *testing.T) {
	cases := []struct {
		words []string
		want  string
	}{
		{[]string{"wrt", "wrf", "er", "ett", "rftt"}, "wertf"},
		{[]string{"z", "x"}, "zx"},     // z sorts first, so z precedes x
		{[]string{"z", "x", "z"}, ""},  // cycle z<x and x<z
		{[]string{"abc", "ab"}, ""},    // word before its own prefix
		{[]string{"ab", "abc"}, "abc"}, // prefix order fine; letters tie-broken
		{[]string{"a"}, "a"},
		{[]string{"ac", "ab", "zc", "zb"}, "acbz"}, // c<b, a<z; smallest-first tie-break
	}
	for _, c := range cases {
		if got := AlienOrder(c.words); got != c.want {
			t.Errorf("AlienOrder(%v) = %q, want %q", c.words, got, c.want)
		}
	}
}

func TestOrderIsConsistent(t *testing.T) {
	// Whatever order comes back must sort the input words.
	words := []string{"wrt", "wrf", "er", "ett", "rftt"}
	order := AlienOrder(words)
	rank := map[byte]int{}
	for i := 0; i < len(order); i++ {
		rank[order[i]] = i
	}
	less := func(a, b string) bool {
		for i := 0; i < len(a) && i < len(b); i++ {
			if a[i] != b[i] {
				return rank[a[i]] < rank[b[i]]
			}
		}
		return len(a) <= len(b)
	}
	for i := 1; i < len(words); i++ {
		if !less(words[i-1], words[i]) {
			t.Errorf("order %q does not sort %q before %q", order, words[i-1], words[i])
		}
	}
}
