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

// entropyBitsForWords returns the entropy size in bits for a phrase length.
func entropyBitsForWords(n int) (int, error) {
	for _, size := range ValidMnemonicLengths {
		if size == n {
			return n * 11 * 32 / 33, nil
		}
	}
	return 0, fmt.Errorf("unsupported word count %d (want 12, 15, 18, 21 or 24)", n)
}

// checksumBitsForWords returns the number of checksum bits appended to entropy.
func checksumBitsForWords(n int) int {
	return n * 11 / 33
}

// indicesToBits expands word indices into a bit string of 11 bits each.
func indicesToBits(indices []int) string {
	var b strings.Builder
	b.Grow(len(indices) * 11)
	for _, idx := range indices {
		for shift := 10; shift >= 0; shift-- {
			if idx&(1<<uint(shift)) != 0 {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	return b.String()
}

// bitsToBytes packs a bit string (length divisible by 8) into bytes.
func bitsToBytes(bits string) []byte {
	out := make([]byte, len(bits)/8)
	for i := 0; i < len(out); i++ {
		var v byte
		for j := 0; j < 8; j++ {
			v <<= 1
			if bits[i*8+j] == '1' {
				v |= 1
			}
		}
		out[i] = v
	}
	return out
}

// bytesToBits renders bytes as a bit string, most significant bit first.
func bytesToBits(data []byte) string {
	var b strings.Builder
	b.Grow(len(data) * 8)
	for _, by := range data {
		for shift := 7; shift >= 0; shift-- {
			if by&(1<<uint(shift)) != 0 {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	return b.String()
}

// expectedChecksumBits derives the checksum bits for a set of word indices.
func expectedChecksumBits(indices []int) (string, error) {
	entropyBits, err := entropyBitsForWords(len(indices))
	if err != nil {
		return "", err
	}
	all := indicesToBits(indices)
	entropy := bitsToBytes(all[:entropyBits])
	digest := sha256.Sum256(entropy)
	hashBits := bytesToBits(digest[:])
	return hashBits[:checksumBitsForWords(len(indices))], nil
}

// ValidatePhrase checks a phrase against the wordlist and BIP39 checksum.
func ValidatePhrase(words []string, wl *Wordlist) ChecksumStatus {
	status := ChecksumStatus{WordCount: len(words), BadWord: -1}
	if _, err := entropyBitsForWords(len(words)); err != nil {
		status.BadWordTxt = err.Error()
		return status
	}
	indices := make([]int, len(words))
	for i, word := range words {
		idx := wl.IndexOf(word)
		if idx < 0 {
			status.BadWord = i
			status.BadWordTxt = fmt.Sprintf("word %d %q is not in the wordlist", i+1, word)
			return status
		}
		indices[i] = idx
	}
	entropyBits, _ := entropyBitsForWords(len(words))
	status.EntropyLen = entropyBits
	all := indicesToBits(indices)
	status.Checksum = all[entropyBits:]
	expected, err := expectedChecksumBits(indices)
	if err != nil {
		status.BadWordTxt = err.Error()
		return status
	}
	status.Expected = expected
	status.Valid = status.Checksum == expected
	return status
}

// RecoverPhrase searches a phrase with exactly one unknown or mistyped word.
// A position of -1 means the slot is unknown and every wordlist entry is tried.
// When position is a valid index, the current word at that slot is replaced by
// every wordlist entry. Only candidates passing the checksum are returned.
func RecoverPhrase(words []string, wl *Wordlist, position int) ([]Candidate, error) {
	if _, err := entropyBitsForWords(len(words)); err != nil {
		return nil, err
	}
	if position < -1 || position >= len(words) {
		return nil, fmt.Errorf("position %d out of range for %d words", position, len(words))
	}

	work := make([]string, len(words))
	copy(work, words)
	indices := make([]int, len(words))
	for i, word := range work {
		if i == position {
			continue
		}
		idx := wl.IndexOf(word)
		if idx < 0 {
			return nil, fmt.Errorf("word %d %q is not in the wordlist; pass its position with -pos", i+1, word)
		}
		indices[i] = idx
	}

	var found []Candidate
	for candidateIdx := 0; candidateIdx < wl.Size(); candidateIdx++ {
		indices[position] = candidateIdx
		expected, err := expectedChecksumBits(indices)
		if err != nil {
			return nil, err
		}
		entropyBits, _ := entropyBitsForWords(len(indices))
		all := indicesToBits(indices)
		if all[entropyBits:] != expected {
			continue
		}
		work[position] = wl.WordAt(candidateIdx)
		found = append(found, Candidate{
			Position: position,
			Word:     work[position],
			Phrase:   FormatMnemonic(work),
		})
	}
	return found, nil
}

// FindUnknownSlot locates the single slot whose word is missing or invalid.
func FindUnknownSlot(words []string, wl *Wordlist) int {
	for i, word := range words {
		if wl.IndexOf(word) < 0 {
			return i
		}
	}
	return -1
}
