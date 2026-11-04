package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

const usageText = `ledger-seed - offline BIP39 checksum checker and word recovery

Usage:
  ledger-seed -wordlist words.txt -phrase "word1 word2 ..."
  ledger-seed -wordlist words.txt -phrase "word1 ... word12" -pos 3
  ledger-seed -wordlist words.txt -phrase "word1 ... word12" -pos -1

Flags:
  -wordlist  path to the BIP39 wordlist file, one word per line (required)
  -phrase    mnemonic phrase to check or repair (required)
  -pos       zero-based slot to repair; -1 searches for the unknown slot
  -quiet     print only the repaired phrase on success
`

func main() {
	wordlistPath := flag.String("wordlist", "", "path to the BIP39 wordlist file")
	phrase := flag.String("phrase", "", "mnemonic phrase to check or repair")
	position := flag.Int("pos", -2, "zero-based slot to repair; -1 finds the unknown slot")
	quiet := flag.Bool("quiet", false, "print only the repaired phrase")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, usageText)
	}
	flag.Parse()

	if *wordlistPath == "" || strings.TrimSpace(*phrase) == "" {
		flag.Usage()
		os.Exit(2)
	}

	wl, err := LoadWordlist(*wordlistPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ledger-seed: %v\n", err)
		os.Exit(1)
	}

	words := NormalizeMnemonic(*phrase)
	status := ValidatePhrase(words, wl)

	switch {
	case *position == -2:
		exitCode := reportStatus(status)
		os.Exit(exitCode)
	case *position == -1:
		slot := FindUnknownSlot(words, wl)
		if slot < 0 {
			fmt.Fprintln(os.Stderr, "ledger-seed: every word is in the wordlist; pass -pos <slot> to repair a mistyped word")
			os.Exit(1)
		}
		recover(words, wl, slot, *quiet)
	default:
		recover(words, wl, *position, *quiet)
	}
}

func reportStatus(status ChecksumStatus) int {
	fmt.Printf("words: %d\n", status.WordCount)
	if status.BadWord >= 0 {
		fmt.Printf("status: invalid\n")
		fmt.Printf("problem: %s\n", status.BadWordTxt)
		return 1
	}
	if status.EntropyLen == 0 {
		fmt.Printf("status: invalid\n")
		fmt.Printf("problem: %s\n", status.BadWordTxt)
		return 1
	}
	fmt.Printf("entropy bits: %d\n", status.EntropyLen)
	fmt.Printf("checksum: %s\n", status.Checksum)
	fmt.Printf("expected: %s\n", status.Expected)
	if status.Valid {
		fmt.Printf("status: valid\n")
		return 0
	}
	fmt.Printf("status: checksum mismatch\n")
	return 1
}

func recover(words []string, wl *Wordlist, slot int, quiet bool) {
	candidates, err := RecoverPhrase(words, wl, slot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ledger-seed: %v\n", err)
		os.Exit(1)
	}
	if len(candidates) == 0 {
		fmt.Fprintln(os.Stderr, "ledger-seed: no candidate passes the checksum for that slot")
		os.Exit(1)
	}
	if quiet {
		for _, c := range candidates {
			fmt.Println(c.Phrase)
		}
		return
	}
	fmt.Printf("slot: %d (word %d)\n", slot, slot+1)
	fmt.Printf("candidates: %d\n", len(candidates))
	for _, c := range candidates {
		fmt.Printf("- %s\n", c.Phrase)
	}
}
