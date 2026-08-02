package main

import (
	"strings"
	"testing"
)

// sampleWordlist builds a deterministic 32 word list for tests. It is not a
// real BIP39 wordlist; it only exercises index handling and checksum logic.
func sampleWordlist() *Wordlist {
	words := []string{
		"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel",
		"india", "juliet", "kilo", "lima", "mike", "november", "oscar", "papa",
		"quebec", "romeo", "sierra", "tango", "uniform", "victor", "whiskey", "xray",
		"yankee", "zulu", "amber", "birch", "cedar", "dune", "ember", "flint",
	}
	wl := &Wordlist{Words: words, Index: make(map[string]int, len(words))}
	for i, w := range words {
		wl.Index[w] = i
	}
	return wl
}
