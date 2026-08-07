package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// ValidMnemonicLengths lists the accepted BIP39 phrase sizes in words.
var ValidMnemonicLengths = []int{12, 15, 18, 21, 24}

// Candidate is a single repaired phrase that passes the checksum check.
// Position is the zero-based word slot that was repaired.
type Candidate struct {
	Position int
	Word     string
	Phrase   string
}

// ChecksumStatus describes the result of validating a phrase.
type ChecksumStatus struct {
	Valid      bool
	WordCount  int
	EntropyLen int
	BadWord    int
	BadWordTxt string
	Checksum   string
	Expected   string
}

