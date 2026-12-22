# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

A single-package Go program (`package main`, module `main`, Go 1.26) that prints the Chinese 九九乘法表 (nine-nine multiplication table). There are no third-party dependencies. The module name is literally `main`; output and comments are in Chinese.

## Commands

```bash
go run .        # run the program
go build .      # compile
go vet ./...    # static checks
```

No test files exist yet; if added, run with `go test ./...` (single test: `go test -run TestName .`).

## Code structure

- [main.go](main.go): all code.
  - `cnDigits` — Chinese digit characters 零–九.
  - `cnNum(n)` — converts integers 1–99 to Chinese reading; omits the leading "一" for 10–19 (e.g. 15 → "十五").
  - `cnProduct(n)` — formats a product for the table: values < 10 get a leading "得" (e.g. "得四"), 10 is "一十", otherwise `cnNum`.
  - `main()` — prints a lower-triangular table (`j <= i`, rows `i = 1..9`) with tab-separated entries in the standard mnemonic order: smaller factor `j` first, then `i` (e.g. `八九七十二`).
