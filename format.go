package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Wordlist is an ordered BIP39 word list loaded from an external file.
type Wordlist struct {
	Words []string
	Index map[string]int
}

// LoadWordlist reads one word per line from path, ignoring blank lines and
// surrounding whitespace. The order of the file defines the word indices.
func LoadWordlist(path string) (*Wordlist, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open wordlist: %w", err)
	}
	defer f.Close()

	wl := &Wordlist{Index: make(map[string]int)}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		word := strings.TrimSpace(scanner.Text())
		if word == "" {
			continue
		}
		wl.Index[word] = len(wl.Words)
		wl.Words = append(wl.Words, word)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read wordlist: %w", err)
	}
	if len(wl.Words) == 0 {
		return nil, fmt.Errorf("wordlist %q is empty", path)
	}
	return wl, nil
}

// Size reports how many words the list contains.
func (w *Wordlist) Size() int {
	return len(w.Words)
}

// IndexOf returns the zero-based position of word, or -1 when absent.
func (w *Wordlist) IndexOf(word string) int {
	if idx, ok := w.Index[word]; ok {
		return idx
	}
	return -1
}

// WordAt returns the word stored at index, or an empty string when out of range.
func (w *Wordlist) WordAt(index int) string {
	if index < 0 || index >= len(w.Words) {
		return ""
	}
	return w.Words[index]
}

// NormalizeMnemonic lowercases the input and collapses whitespace into single
// spaces so pasted phrases with stray newlines or tabs still parse.
func NormalizeMnemonic(input string) []string {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(input)))
	return fields
}

// FormatMnemonic renders words as a single space separated phrase.
func FormatMnemonic(words []string) string {
	return strings.Join(words, " ")
}
