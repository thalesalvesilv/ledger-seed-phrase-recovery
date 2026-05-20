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
