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

