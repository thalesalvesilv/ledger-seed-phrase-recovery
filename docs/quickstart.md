# Quickstart

1. Save a BIP39 wordlist as `words.txt`, one word per line in canonical order.
2. Run a plain check with `ledger-seed -wordlist words.txt -phrase "your words here"`.
3. If one word is missing from the list, rerun with `-pos -1` to search that slot.
4. If a word is mistyped but still in the list, pass its zero-based slot with `-pos`.
5. Add `-quiet` to print only repaired phrases.

All processing stays on the local machine.
