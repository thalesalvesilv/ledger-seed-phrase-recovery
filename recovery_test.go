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

// validSamplePhrase returns a 12 word phrase that satisfies the checksum for
// the sample list by brute forcing the final word.
func validSamplePhrase(t *testing.T, wl *Wordlist) []string {
	t.Helper()
	words := []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel", "india", "juliet", "kilo", ""}
	for i := 0; i < wl.Size(); i++ {
		words[11] = wl.WordAt(i)
		if ValidatePhrase(words, wl).Valid {
			return words
		}
	}
	t.Fatalf("no checksum-valid phrase found for the sample wordlist")
	return nil
}

func TestValidatePhraseChecksum(t *testing.T) {
	wl := sampleWordlist()
	valid := validSamplePhrase(t, wl)

	status := ValidatePhrase(valid, wl)
	if !status.Valid {
		t.Fatalf("expected valid phrase, got checksum %s expected %s", status.Checksum, status.Expected)
	}
	if status.EntropyLen != 128 {
		t.Fatalf("expected 128 entropy bits, got %d", status.EntropyLen)
	}

	broken := make([]string, len(valid))
	copy(broken, valid)
	broken[11] = wl.WordAt((wl.IndexOf(valid[11]) + 1) % wl.Size())
	if ValidatePhrase(broken, wl).Valid {
		t.Fatalf("expected tampered phrase to fail the checksum")
	}

	unknown := make([]string, len(valid))
	copy(unknown, valid)
	unknown[4] = "notaword"
	bad := ValidatePhrase(unknown, wl)
	if bad.Valid || bad.BadWord != 4 {
		t.Fatalf("expected bad word at slot 4, got valid=%v slot=%d", bad.Valid, bad.BadWord)
	}
}

func TestRecoverPhraseFindsMissingWord(t *testing.T) {
	wl := sampleWordlist()
	valid := validSamplePhrase(t, wl)

	broken := make([]string, len(valid))
	copy(broken, valid)
	broken[11] = ""

	slot := FindUnknownSlot(broken, wl)
	if slot != 11 {
		t.Fatalf("expected unknown slot 11, got %d", slot)
	}

	candidates, err := RecoverPhrase(broken, wl, slot)
	if err != nil {
		t.Fatalf("recover failed: %v", err)
	}
	if len(candidates) == 0 {
		t.Fatalf("expected at least one candidate")
	}

	want := FormatMnemonic(valid)
	matched := false
	for _, c := range candidates {
		if c.Phrase == want {
			matched = true
		}
		if !ValidatePhrase(strings.Fields(c.Phrase), wl).Valid {
			t.Fatalf("candidate %q does not validate", c.Phrase)
		}
	}
	if !matched {
		t.Fatalf("expected candidate %q among %d results", want, len(candidates))
	}
}
