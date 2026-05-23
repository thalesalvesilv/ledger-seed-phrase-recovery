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
