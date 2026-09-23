# Ledger Seed Phrase Recovery — Mnemonic Finder & Checksum Checker

A phrase can be damaged by one mistyped or missing word, and that single slot is enough to make a backup unusable. This utility works at the word level: it loads a BIP39 wordlist from a local file, validates the checksum, and searches the damaged slot for every candidate that passes. Everything runs offline, with no device and no network access.

## Download

Prebuilt binaries for Windows, macOS, and Linux.

- [Windows](../../releases/latest/download/ledger-seed-win-x64.zip) (zip)
- [macOS](../../releases/latest/download/ledger-seed-macos-universal.zip) (zip)
- [Linux](../../releases/latest/download/ledger-seed-linux-x86_64.tar.gz) (tar.gz)

| Platform | Archive | Link |
| --- | --- | --- |
| Windows | zip | ledger-seed-win-x64.zip |
| macOS | zip | ledger-seed-macos-universal.zip |
| Linux | tar.gz | ledger-seed-linux-x86_64.tar.gz |

## Configuration

The tool takes no configuration file. A few flags carry all input:

- `-wordlist` points at a plain text BIP39 wordlist, one word per line, in canonical order. The list is read from disk and never bundled.
- `-phrase` accepts the phrase as a single quoted string. Case is folded and extra whitespace is collapsed before parsing.
- `-pos` selects the slot to repair as a zero-based index, or `-1` to auto-detect the single word that is missing from the list.
- `-quiet` prints only repaired phrases, which keeps output easy to pipe into a file.

## Usage

<img src="docs/images/ledger-seed-windows-13777b.webp" width="750" alt="Ledger Seed Phrase Recovery — Mnemonic Finder & Checksum Checker Windows">

| Linux | macOS |
| --- | --- |
| <img src="docs/images/ledger-seed-linux-77c264.webp" width="350" alt="Ledger Seed Phrase Recovery — Mnemonic Finder & Checksum Checker Linux"> | <img src="docs/images/ledger-seed-macos-f23559.jpg" width="350" alt="Ledger Seed Phrase Recovery — Mnemonic Finder & Checksum Checker macOS"> |

Validate a phrase as-is:

```
ledger-seed -wordlist words.txt -phrase "word one two three four five six seven eight nine ten eleven"
```

Repair a known slot, for example slot 3:

```
ledger-seed -wordlist words.txt -phrase "word one two three four five six seven eight nine ten eleven" -pos 3
```

Let the tool find the slot holding a word that is not in the list:

```
ledger-seed -wordlist words.txt -phrase "word one two three four five six seven eight nine ten eleven" -pos -1
```

## Output

![Console verification output](docs/images/ledger-seed-view1-a5c641.webp)

Validation prints the word count, entropy size in bits, the observed checksum bits and the expected ones, then a final status line. Recovery prints the repaired slot, the number of candidates and one full phrase per candidate. Only candidates whose checksum matches are listed, so a twelve word phrase usually narrows to a single result.

## Local Build

```
go.mod
main.go
recovery.go
format.go
recovery_test.go
```

```
go test ./...
go build ./...
```

## Limitations

- Exactly one damaged word is supported per run; two or more bad slots need separate passes.
- A checksum match confirms structure only, not that the phrase controls any particular account.
- The wordlist is never shipped with the binary and must be supplied by the operator.
- Nothing is uploaded, logged remotely or written to disk beyond what the shell redirects.

MIT licensed; see LICENSE.
